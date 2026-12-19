package ai

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/workingmin/noopsy/services/internal/platform/apperr"
	"github.com/workingmin/noopsy/services/internal/storage"
)

const approvalValidity = 24 * time.Hour

// ClipPlayback is a short-lived, audited playback capability for one clip.
type ClipPlayback struct {
	ClipID          string    `json:"clip_id"`
	VideoSessionID  string    `json:"video_session_id"`
	Status          string    `json:"status"`
	Purpose         string    `json:"purpose"`
	ContentType     string    `json:"content_type"`
	DurationSeconds int       `json:"duration_seconds"`
	ByteSize        *int64    `json:"byte_size,omitempty"`
	SHA256          string    `json:"sha256,omitempty"`
	RetentionUntil  time.Time `json:"retention_until"`
	PlaybackURL     string    `json:"playback_url"`
	ExpiresAt       time.Time `json:"expires_at"`
	ApprovalID      string    `json:"approval_id"`
}

// ClipPlaybackForStaff signs an approved clip within class or school scope.
func (s *Service) ClipPlaybackForStaff(ctx context.Context, caller ReadCaller, clipID, approvalID string, getter storage.Getter, ttl time.Duration) (ClipPlayback, error) {
	if err := requireStaffRead(caller); err != nil {
		return ClipPlayback{}, err
	}
	scopeSQL := ""
	var scopeArgs []any
	if caller.Scope == "class" {
		scopeSQL = " AND st.org_unit_id = ANY($3::uuid[])"
		scopeArgs = []any{caller.OrgIDs}
	}
	return s.clipPlayback(ctx, caller, clipID, approvalID, getter, ttl, scopeSQL, scopeArgs)
}

// ClipPlaybackForCounselor signs an approved clip for an assigned case.
func (s *Service) ClipPlaybackForCounselor(ctx context.Context, caller ReadCaller, clipID, approvalID string, getter storage.Getter, ttl time.Duration) (ClipPlayback, error) {
	if err := requireReadCaller(caller); err != nil {
		return ClipPlayback{}, err
	}
	if caller.Scope != "self" && caller.Scope != "org" {
		return ClipPlayback{}, apperr.Forbidden("片段播放仅支持本人或机构范围")
	}
	if caller.Scope == "self" && strings.TrimSpace(caller.UserID) == "" {
		return ClipPlayback{}, apperr.Forbidden("缺少咨询师用户上下文")
	}
	if caller.Scope == "org" && len(caller.OrgIDs) == 0 {
		return ClipPlayback{}, apperr.Forbidden("机构范围缺少组织上下文")
	}
	scopeSQL := `
		AND EXISTS (
			SELECT 1
			FROM app.service_order so
			JOIN app.counselor c ON c.id = so.counselor_id
			WHERE so.tenant_id = vs.tenant_id
			  AND so.student_id = vs.student_id
			  AND so.status IN ('in_service', 'follow_up', 'closed')
			  AND (c.user_id::text = $3 OR c.org_id = ANY($4::uuid[]))
		)`
	return s.clipPlayback(ctx, caller, clipID, approvalID, getter, ttl, scopeSQL,
		[]any{strings.TrimSpace(caller.UserID), caller.OrgIDs})
}

func (s *Service) clipPlayback(ctx context.Context, caller ReadCaller, clipID, approvalID string, getter storage.Getter, ttl time.Duration, scopeSQL string, scopeArgs []any) (ClipPlayback, error) {
	if getter == nil {
		return ClipPlayback{}, apperr.New(503, "STORAGE_UNAVAILABLE", "对象存储未配置播放能力")
	}
	if strings.TrimSpace(clipID) == "" || len(strings.TrimSpace(clipID)) != 36 {
		return ClipPlayback{}, apperr.NotFound("片段不存在")
	}
	approvalID = strings.TrimSpace(approvalID)
	if approvalID == "" {
		return ClipPlayback{}, apperr.Validation([]map[string]string{
			{"field": "X-Approval-Id", "code": "required", "message": "片段播放必须提供审批 ID"},
		})
	}
	if len(approvalID) != 36 {
		return ClipPlayback{}, apperr.Validation([]map[string]string{
			{"field": "X-Approval-Id", "code": "invalid", "message": "审批 ID 格式不正确"},
		})
	}

	var out ClipPlayback
	args := append([]any{caller.TenantID, clipID}, scopeArgs...)
	err := s.store.WithTenant(ctx, caller.TenantID, caller.Scope, func(tx pgx.Tx) error {
		if err := requireVideoEnabled(ctx, tx, caller.TenantID); err != nil {
			return err
		}
		var objectKey, sessionStatus string
		var withinRetention bool
		err := tx.QueryRow(ctx, `
			SELECT c.id::text, c.video_session_id::text, c.status::text, c.purpose, c.content_type,
			       c.duration_seconds, c.byte_size, coalesce(encode(c.sha256, 'hex'), ''),
			       c.retention_until, c.object_key, vs.status::text, c.retention_until > now()
			FROM app.session_clip c
			JOIN app.video_session vs ON vs.id = c.video_session_id
			JOIN app.student st ON st.id = vs.student_id
			WHERE c.id = $2 AND c.tenant_id = $1`+scopeSQL, args...).Scan(
			&out.ClipID, &out.VideoSessionID, &out.Status, &out.Purpose, &out.ContentType,
			&out.DurationSeconds, &out.ByteSize, &out.SHA256, &out.RetentionUntil,
			&objectKey, &sessionStatus, &withinRetention,
		)
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.NotFound("片段不存在或不在授权范围")
		}
		if err != nil {
			return err
		}
		if sessionStatus == "active" {
			return apperr.New(409, "VIDEO_SESSION_ACTIVE", "视频会话尚未结束，禁止播放片段")
		}
		switch out.Status {
		case "deleted":
			return apperr.NotFound("片段不存在")
		case "blocked":
			return apperr.New(409, "VIDEO_CLIP_BLOCKED", "片段未通过安全扫描，禁止播放")
		case "pending", "uploaded":
			return apperr.New(409, "VIDEO_CLIP_NOT_READY", "片段尚未完成安全扫描")
		case "scanned":
		default:
			return apperr.New(409, "VIDEO_CLIP_STATE_CONFLICT", "片段状态不允许播放")
		}
		if !withinRetention {
			return apperr.New(409, "VIDEO_CLIP_EXPIRED", "片段已超过留存期限")
		}

		var approvalStatus string
		var decidedAt *time.Time
		err = tx.QueryRow(ctx, `
			SELECT status::text, decided_at
			FROM app.approval_request
			WHERE id = $2 AND tenant_id = $1
			  AND type = 'video_clip' AND subject_type = 'session_clip' AND subject_id = $3`,
			caller.TenantID, approvalID, clipID).Scan(&approvalStatus, &decidedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.New(403, "APPROVAL_INVALID", "审批单不存在或未覆盖该片段")
		}
		if err != nil {
			return err
		}
		if approvalStatus != "approved" {
			return apperr.New(403, "APPROVAL_NOT_APPROVED", "审批尚未通过")
		}
		if decidedAt == nil || time.Since(*decidedAt) > approvalValidity {
			return apperr.New(403, "APPROVAL_EXPIRED", "审批已过期，请重新申请")
		}

		presigned, err := getter.PresignGet(ctx, objectKey, ttl)
		if err != nil {
			return apperr.New(503, "STORAGE_UNAVAILABLE", "播放地址签发失败")
		}
		out.PlaybackURL = presigned.URL
		out.ExpiresAt = presigned.ExpiresAt
		out.ApprovalID = approvalID

		if err := writeVideoAudit(ctx, tx, caller, "video.clip.playback", "session_clip", clipID); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO app.audit_log
			  (tenant_id, actor_id, actor_role, terminal, action, resource_type, resource_id, trace_id, access_reason)
			VALUES ($1, $2, $3, $4, 'approval.used', 'approval_request', $5, $6, $7)`,
			caller.TenantID, nullableUUID(caller.UserID), caller.Role, terminal(caller),
			nullableUUID(approvalID), strings.TrimSpace(caller.TraceID), strings.TrimSpace(caller.AccessReason))
		return err
	})
	return out, err
}

func terminal(caller ReadCaller) string {
	if caller.Terminal == "" {
		return "s3"
	}
	return caller.Terminal
}
