package ai

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/workingmin/noopsy/services/internal/platform/apperr"
	"github.com/workingmin/noopsy/services/internal/storage"
)

const (
	maxClipsPerSession = 10
	clipRetention      = 7 * 24 * time.Hour
	maxClipBytes       = 256 << 20
)

var clipPurposes = map[string]bool{
	"risk_review":    true,
	"quality_review": true,
	"student_review": true,
}

var clipContentTypes = map[string]string{
	"video/mp4":       ".mp4",
	"video/quicktime": ".mov",
}

// CreateClip issues a short-lived upload URL under a separate recording consent.
func (s *Service) CreateClip(ctx context.Context, tenantID, studentID, sessionID string, in ClipInput, signer storage.Signer, uploadTTL time.Duration) (ClipIssued, error) {
	if tenantID == "" || studentID == "" {
		return ClipIssued{}, apperr.Forbidden("缺少学生会话上下文")
	}
	if signer == nil {
		return ClipIssued{}, apperr.New(503, "STORAGE_UNAVAILABLE", "对象存储未配置")
	}
	if err := validateClipInput(in); err != nil {
		return ClipIssued{}, err
	}

	var out ClipIssued
	err := s.store.WithTenant(ctx, tenantID, "self", func(tx pgx.Tx) error {
		if err := requireVideoEnabled(ctx, tx, tenantID); err != nil {
			return err
		}
		var status string
		err := tx.QueryRow(ctx, `
			SELECT status::text FROM app.video_session
			WHERE id = $2 AND tenant_id = $1 AND student_id = $3`, tenantID, sessionID, studentID).Scan(&status)
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.NotFound("视频会话不存在")
		}
		if err != nil {
			return err
		}
		if status != "ended" {
			return apperr.New(409, "VIDEO_SESSION_NOT_ENDED", "仅已结束会话可申请片段上传")
		}
		if err := requireConsent(ctx, tx, tenantID, studentID, in.ConsentID, "video_recording"); err != nil {
			return err
		}

		var existing int
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FROM app.session_clip
			WHERE tenant_id = $1 AND video_session_id = $2 AND status <> 'deleted'`, tenantID, sessionID).Scan(&existing); err != nil {
			return err
		}
		if existing >= maxClipsPerSession {
			return apperr.New(409, "VIDEO_CLIP_LIMIT", "该会话片段数量已达上限")
		}

		objectKey, err := clipObjectKey(tenantID, sessionID, clipContentTypes[in.ContentType])
		if err != nil {
			return err
		}
		presigned, err := signer.PresignPut(ctx, objectKey, in.ContentType, uploadTTL)
		if err != nil {
			return apperr.New(503, "STORAGE_UNAVAILABLE", "对象存储签名失败")
		}

		retentionUntil := time.Now().Add(clipRetention)
		var storedRetention, createdAt time.Time
		err = tx.QueryRow(ctx, `
			INSERT INTO app.session_clip
				(tenant_id, video_session_id, consent_id, purpose, object_key, duration_seconds,
				 content_type, status, retention_until, upload_expires_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, 'pending', $8, $9)
			RETURNING id::text, status::text, retention_until, created_at`,
			tenantID, sessionID, in.ConsentID, in.Purpose, objectKey, in.DurationSeconds,
			in.ContentType, retentionUntil, presigned.ExpiresAt).Scan(
			&out.ClipID, &out.Status, &storedRetention, &createdAt)
		if err != nil {
			return err
		}
		out.VideoSessionID = sessionID
		out.Purpose = in.Purpose
		out.ObjectKey = objectKey
		out.UploadURL = presigned.URL
		out.UploadHeaders = presigned.Headers
		out.UploadExpiresAt = presigned.ExpiresAt
		out.RetentionUntil = storedRetention
		return nil
	})
	return out, err
}

// CompleteClip registers a finished upload and emits video.clip.uploaded.
// The object itself is verified by the storage callback and scan pipeline.
func (s *Service) CompleteClip(ctx context.Context, tenantID, studentID, sessionID, clipID string, in ClipCompletionInput) (ClipCompleted, error) {
	if tenantID == "" || studentID == "" {
		return ClipCompleted{}, apperr.Forbidden("缺少学生会话上下文")
	}
	if err := validateClipCompletion(in); err != nil {
		return ClipCompleted{}, err
	}
	digest := strings.ToLower(strings.TrimSpace(in.SHA256))

	var out ClipCompleted
	err := s.store.WithTenant(ctx, tenantID, "self", func(tx pgx.Tx) error {
		var status string
		var expiresAt, uploadedAt, retentionUntil *time.Time
		var existingSize *int64
		var existingSHA []byte
		var purpose string
		err := tx.QueryRow(ctx, `
			SELECT c.status::text, c.upload_expires_at, c.byte_size, c.sha256,
			       c.uploaded_at, c.retention_until, c.purpose
			FROM app.session_clip c
			JOIN app.video_session s ON s.id = c.video_session_id
			WHERE c.id = $2 AND c.tenant_id = $1 AND c.video_session_id = $3 AND s.student_id = $4`,
			tenantID, clipID, sessionID, studentID).Scan(
			&status, &expiresAt, &existingSize, &existingSHA, &uploadedAt, &retentionUntil, &purpose)
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.NotFound("片段不存在")
		}
		if err != nil {
			return err
		}
		out = ClipCompleted{
			ClipID: clipID, VideoSessionID: sessionID, Status: status,
			SHA256: hex.EncodeToString(existingSHA), RetentionUntil: derefTime(retentionUntil),
		}
		if existingSize != nil {
			out.ByteSize = *existingSize
		}
		if uploadedAt != nil {
			out.UploadedAt = *uploadedAt
		}

		switch status {
		case "deleted":
			return apperr.NotFound("片段不存在")
		case "uploaded", "scanned":
			if existingSize != nil && *existingSize == in.ByteSize && hex.EncodeToString(existingSHA) == digest {
				return nil
			}
			return apperr.New(409, "VIDEO_CLIP_STATE_CONFLICT", "片段已完成上传且元数据不一致")
		case "pending":
		default:
			return apperr.New(409, "VIDEO_CLIP_STATE_CONFLICT", "片段状态不允许登记上传")
		}

		now := time.Now()
		if expiresAt != nil && now.After(*expiresAt) {
			return apperr.New(409, "VIDEO_CLIP_UPLOAD_EXPIRED", "上传地址已过期，请重新申请片段")
		}

		var storedUploadedAt time.Time
		tag, err := tx.Exec(ctx, `
			UPDATE app.session_clip
			SET status = 'uploaded', byte_size = $3, sha256 = decode($4, 'hex'), uploaded_at = $5
			WHERE tenant_id = $1 AND id = $2 AND status = 'pending'`,
			tenantID, clipID, in.ByteSize, digest, now)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return apperr.New(409, "VIDEO_CLIP_STATE_CONFLICT", "片段状态已变更，请刷新后重试")
		}
		if err := tx.QueryRow(ctx, `
			SELECT uploaded_at FROM app.session_clip WHERE tenant_id = $1 AND id = $2`,
			tenantID, clipID).Scan(&storedUploadedAt); err != nil {
			return err
		}

		payload, err := json.Marshal(map[string]any{
			"clip_id":          clipID,
			"video_session_id": sessionID,
			"purpose":          purpose,
			"retention_until":  out.RetentionUntil.UTC().Format(time.RFC3339),
		})
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO app.outbox_event (tenant_id, event_type, aggregate_type, aggregate_id, payload)
			VALUES ($1, 'video.clip.uploaded', 'session_clip', $2, $3)`,
			tenantID, clipID, payload); err != nil {
			return err
		}

		out.Status = "uploaded"
		out.ByteSize = in.ByteSize
		out.SHA256 = digest
		out.UploadedAt = storedUploadedAt
		return nil
	})
	return out, err
}

func loadClips(ctx context.Context, tx pgx.Tx, tenantID, sessionID string) ([]ClipSummary, error) {
	rows, err := tx.Query(ctx, `
		SELECT id::text, purpose, status::text, duration_seconds,
		       byte_size, coalesce(encode(sha256, 'hex'), ''),
		       retention_until, uploaded_at, scanned_at, created_at
		FROM app.session_clip
		WHERE tenant_id = $1 AND video_session_id = $2 AND status <> 'deleted'
		ORDER BY created_at DESC`, tenantID, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]ClipSummary, 0, 4)
	for rows.Next() {
		var clip ClipSummary
		if err := rows.Scan(&clip.ID, &clip.Purpose, &clip.Status, &clip.DurationSeconds,
			&clip.ByteSize, &clip.SHA256, &clip.RetentionUntil, &clip.UploadedAt, &clip.ScannedAt, &clip.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, clip)
	}
	return out, rows.Err()
}

func validateClipCompletion(in ClipCompletionInput) error {
	fields := make([]map[string]string, 0, 2)
	if in.ByteSize <= 0 || in.ByteSize > maxClipBytes {
		fields = append(fields, map[string]string{"field": "byte_size", "code": "range", "message": "字节数需在 1 到 256 MiB 之间"})
	}
	digest := strings.ToLower(strings.TrimSpace(in.SHA256))
	if decoded, err := hex.DecodeString(digest); err != nil || len(decoded) != 32 {
		fields = append(fields, map[string]string{"field": "sha256", "code": "invalid", "message": "sha256 需为 64 位十六进制"})
	}
	if len(fields) > 0 {
		return apperr.Validation(fields)
	}
	return nil
}

func derefTime(value *time.Time) time.Time {
	if value == nil {
		return time.Time{}
	}
	return *value
}

func validateClipInput(in ClipInput) error {
	fields := make([]map[string]string, 0, 4)
	if strings.TrimSpace(in.ConsentID) == "" {
		fields = append(fields, map[string]string{"field": "consent_id", "code": "required", "message": "缺少片段录制授权"})
	}
	if !clipPurposes[in.Purpose] {
		fields = append(fields, map[string]string{"field": "purpose", "code": "unsupported", "message": "用途仅支持 risk_review、quality_review、student_review"})
	}
	if in.DurationSeconds < 5 || in.DurationSeconds > 60 {
		fields = append(fields, map[string]string{"field": "duration_seconds", "code": "range", "message": "片段时长需在 5–60 秒之间"})
	}
	if _, ok := clipContentTypes[in.ContentType]; !ok {
		fields = append(fields, map[string]string{"field": "content_type", "code": "unsupported", "message": "仅支持 video/mp4 或 video/quicktime"})
	}
	if len(fields) > 0 {
		return apperr.Validation(fields)
	}
	return nil
}

func clipObjectKey(tenantID, sessionID, ext string) (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	return "video/" + tenantID + "/" + sessionID + "/" + hex.EncodeToString(raw[:]) + ext, nil
}
