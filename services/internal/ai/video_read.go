package ai

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/workingmin/noopsy/services/internal/platform/apperr"
)

const (
	maxReviewSignals = 500
	readReasonLimit  = 200
)

// ListStudentSessions returns a student's video sessions for authorized staff.
func (s *Service) ListStudentSessions(ctx context.Context, caller ReadCaller, studentID string, limit int, cursor *time.Time) (StaffSessionPage, error) {
	if err := requireStaffRead(caller); err != nil {
		return StaffSessionPage{}, err
	}
	if strings.TrimSpace(studentID) == "" {
		return StaffSessionPage{}, apperr.Validation([]map[string]string{{"field": "studentId", "code": "required", "message": "学生 ID 不能为空"}})
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}

	page := StaffSessionPage{Items: make([]StaffSession, 0, limit)}
	err := s.store.WithTenant(ctx, caller.TenantID, caller.Scope, func(tx pgx.Tx) error {
		if err := requireVideoEnabled(ctx, tx, caller.TenantID); err != nil {
			return err
		}
		if err := ensureStudentInScope(ctx, tx, caller, studentID); err != nil {
			return err
		}

		rows, err := tx.Query(ctx, `
			SELECT vs.id::text, vs.status::text, vs.render_mode, vs.capture_mode::text,
			       vs.started_at, vs.ended_at,
			       CASE WHEN vs.ended_at IS NULL THEN NULL ELSE extract(epoch FROM vs.ended_at - vs.started_at)::int END,
			       vs.analysis_status,
			       (SELECT count(*) FROM app.multimodal_signal ms WHERE ms.video_session_id = vs.id),
			       vs.quality
			FROM app.video_session vs
			WHERE vs.tenant_id = $1 AND vs.student_id = $2
			  AND ($3::timestamptz IS NULL OR vs.started_at < $3)
			ORDER BY vs.started_at DESC
			LIMIT $4`, caller.TenantID, studentID, cursor, limit+1)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var item StaffSession
			var quality []byte
			if err := rows.Scan(
				&item.ID, &item.Status, &item.RenderMode, &item.CaptureMode,
				&item.StartedAt, &item.EndedAt, &item.DurationSeconds, &item.AnalysisStatus,
				&item.SignalCount, &quality,
			); err != nil {
				return err
			}
			item.Quality = rawJSON(quality)
			page.Items = append(page.Items, item)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if len(page.Items) > limit {
			page.Items = page.Items[:limit]
			page.NextCursor = page.Items[len(page.Items)-1].StartedAt.Format(time.RFC3339Nano)
		}
		return writeVideoAudit(ctx, tx, caller, "video.sessions.read", "student", studentID)
	})
	return page, err
}

// ReviewVideoSignalsForStaff returns an audited signal review within class/school scope.
func (s *Service) ReviewVideoSignalsForStaff(ctx context.Context, caller ReadCaller, sessionID string) (SignalReview, error) {
	if err := requireStaffRead(caller); err != nil {
		return SignalReview{}, err
	}
	scopeSQL := ""
	args := []any(nil)
	if caller.Scope == "class" {
		scopeSQL = " AND st.org_unit_id = ANY($3::uuid[])"
		args = []any{caller.OrgIDs}
	}
	return s.reviewSignals(ctx, caller, sessionID, scopeSQL, args)
}

// ReviewVideoSignalsForCounselor returns an audited review for an assigned case.
func (s *Service) ReviewVideoSignalsForCounselor(ctx context.Context, caller ReadCaller, sessionID string) (SignalReview, error) {
	if err := requireReadCaller(caller); err != nil {
		return SignalReview{}, err
	}
	if caller.Scope != "self" && caller.Scope != "org" {
		return SignalReview{}, apperr.Forbidden("咨询师信号读取仅支持本人或机构范围")
	}
	if caller.Scope == "self" && strings.TrimSpace(caller.UserID) == "" {
		return SignalReview{}, apperr.Forbidden("缺少咨询师用户上下文")
	}
	if caller.Scope == "org" && len(caller.OrgIDs) == 0 {
		return SignalReview{}, apperr.Forbidden("机构范围缺少组织上下文")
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
	return s.reviewSignals(ctx, caller, sessionID, scopeSQL, []any{strings.TrimSpace(caller.UserID), caller.OrgIDs})
}

func (s *Service) reviewSignals(ctx context.Context, caller ReadCaller, sessionID, scopeSQL string, scopeArgs []any) (SignalReview, error) {
	if strings.TrimSpace(sessionID) == "" {
		return SignalReview{}, apperr.NotFound("视频会话不存在")
	}
	var out SignalReview
	args := append([]any{caller.TenantID, sessionID}, scopeArgs...)
	err := s.store.WithTenant(ctx, caller.TenantID, caller.Scope, func(tx pgx.Tx) error {
		if err := requireVideoEnabled(ctx, tx, caller.TenantID); err != nil {
			return err
		}
		var quality []byte
		err := tx.QueryRow(ctx, `
			SELECT vs.id::text, vs.student_id::text, st.name_masked, ou.name,
			       vs.status::text, vs.render_mode, vs.capture_mode::text, vs.analysis_status,
			       vs.started_at, vs.ended_at, vs.quality
			FROM app.video_session vs
			JOIN app.student st ON st.id = vs.student_id
			JOIN app.org_unit ou ON ou.id = st.org_unit_id
			WHERE vs.id = $2 AND vs.tenant_id = $1`+scopeSQL, args...).Scan(
			&out.VideoSessionID, &out.StudentID, &out.StudentName, &out.ClassName,
			&out.Status, &out.RenderMode, &out.CaptureMode, &out.AnalysisStatus,
			&out.StartedAt, &out.EndedAt, &quality,
		)
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.NotFound("视频会话不存在或不在授权范围")
		}
		if err != nil {
			return err
		}
		if out.Status == "active" {
			return apperr.New(409, "VIDEO_SESSION_ACTIVE", "视频会话尚未结束，禁止读取信号")
		}
		out.Quality = rawJSON(quality)

		aggregate, err := loadSummaryAggregate(ctx, tx, caller.TenantID, sessionID)
		if err != nil {
			return err
		}
		out.ChannelCounts = aggregate.Counts
		out.FeatureAverages = aggregate.Averages
		out.QualityAvg = aggregate.QualityAvg
		out.Observations = buildObservations(aggregate.Total, aggregate.Counts, aggregate.Averages, aggregate.QualityAvg)
		out.Disclaimer = "视频信号仅用于辅助观察，不构成诊断、人格判断或危机结论。"
		out.GeneratedAt = time.Now()
		finish := time.Now()
		if out.EndedAt != nil {
			finish = *out.EndedAt
		}
		out.DurationSeconds = secondsBetween(out.StartedAt, finish)
		out.Clips, err = loadClips(ctx, tx, caller.TenantID, sessionID)
		if err != nil {
			return err
		}

		rows, err := tx.Query(ctx, `
			SELECT channel::text, feature_code, window_start, window_end,
			       value_num::float8, confidence::float8, quality::float8,
			       coalesce(model_name, ''), coalesce(model_version, ''), on_device
			FROM app.multimodal_signal
			WHERE tenant_id = $1 AND video_session_id = $2
			ORDER BY window_start ASC, channel, feature_code
			LIMIT $3`, caller.TenantID, sessionID, maxReviewSignals+1)
		if err != nil {
			return err
		}
		defer rows.Close()
		out.Signals = make([]SignalRow, 0, 64)
		for rows.Next() {
			var signal SignalRow
			if err := rows.Scan(
				&signal.Channel, &signal.Feature, &signal.WindowStart, &signal.WindowEnd,
				&signal.Value, &signal.Confidence, &signal.Quality,
				&signal.ModelName, &signal.ModelVersion, &signal.OnDevice,
			); err != nil {
				return err
			}
			out.Signals = append(out.Signals, signal)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if len(out.Signals) > maxReviewSignals {
			out.Signals = out.Signals[:maxReviewSignals]
			out.SignalsTruncated = true
		}
		return writeVideoAudit(ctx, tx, caller, "video.signals.read", "video_session", sessionID)
	})
	return out, err
}

func ensureStudentInScope(ctx context.Context, tx pgx.Tx, caller ReadCaller, studentID string) error {
	query := `
		SELECT st.id::text
		FROM app.student st
		WHERE st.id = $2 AND st.tenant_id = $1`
	args := []any{caller.TenantID, studentID}
	if caller.Scope == "class" {
		args = append(args, caller.OrgIDs)
		query += " AND st.org_unit_id = ANY($3::uuid[])"
	}
	var id string
	err := tx.QueryRow(ctx, query, args...).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return apperr.NotFound("学生不存在或不在授权范围")
	}
	return err
}

func requireStaffRead(caller ReadCaller) error {
	if err := requireReadCaller(caller); err != nil {
		return err
	}
	if caller.Scope != "class" && caller.Scope != "school" {
		return apperr.Forbidden("视频读取仅支持班级或学校范围")
	}
	if caller.Scope == "class" && len(caller.OrgIDs) == 0 {
		return apperr.Forbidden("班级范围缺少组织上下文")
	}
	return nil
}

func requireReadCaller(caller ReadCaller) error {
	if strings.TrimSpace(caller.TenantID) == "" {
		return apperr.Forbidden("缺少租户上下文")
	}
	reason := strings.TrimSpace(caller.AccessReason)
	if reason == "" {
		return apperr.Validation([]map[string]string{{"field": "X-Access-Reason", "code": "required", "message": "视频读取必须填写访问原因"}})
	}
	if len(reason) > readReasonLimit {
		return apperr.Validation([]map[string]string{{"field": "X-Access-Reason", "code": "too_long", "message": "访问原因不能超过 200 字符"}})
	}
	return nil
}

func writeVideoAudit(ctx context.Context, tx pgx.Tx, caller ReadCaller, action, resourceType, resourceID string) error {
	terminal := caller.Terminal
	if terminal == "" {
		terminal = "s3"
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO app.audit_log
		  (tenant_id, actor_id, actor_role, terminal, action, resource_type, resource_id, trace_id, access_reason)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		caller.TenantID, nullableUUID(caller.UserID), caller.Role, terminal,
		action, resourceType, nullableUUID(resourceID), strings.TrimSpace(caller.TraceID), strings.TrimSpace(caller.AccessReason))
	return err
}

func nullableUUID(value string) any {
	value = strings.TrimSpace(value)
	if len(value) != 36 {
		return nil
	}
	for i, char := range value {
		switch i {
		case 8, 13, 18, 23:
			if char != '-' {
				return nil
			}
		default:
			if !(char >= '0' && char <= '9') && !(char >= 'a' && char <= 'f') && !(char >= 'A' && char <= 'F') {
				return nil
			}
		}
	}
	return value
}
