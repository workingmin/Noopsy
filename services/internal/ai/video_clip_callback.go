package ai

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/workingmin/noopsy/services/internal/platform/apperr"
)

var scanTargets = map[string]string{
	"clean":    "scanned",
	"infected": "blocked",
}

// StorageClipEvent is one signed object-storage callback for a clip.
type StorageClipEvent struct {
	Event      string
	ClipID     string
	ObjectKey  string
	ByteSize   int64
	SHA256     string
	ScanResult string
}

// StorageClipResult reports the clip status after a callback.
type StorageClipResult struct {
	ClipID string `json:"clip_id"`
	Event  string `json:"event"`
	Status string `json:"status"`
}

// ApplyStorageEvent advances clip state from a verified storage callback.
func (s *Service) ApplyStorageEvent(ctx context.Context, tenantID string, ev StorageClipEvent) (StorageClipResult, error) {
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return StorageClipResult{}, apperr.Validation([]map[string]string{
			{"field": "tenant_id", "code": "required", "message": "缺少租户 ID"},
		})
	}
	if strings.TrimSpace(ev.ClipID) == "" {
		return StorageClipResult{}, apperr.Validation([]map[string]string{
			{"field": "clip_id", "code": "required", "message": "缺少片段 ID"},
		})
	}
	switch strings.TrimSpace(ev.Event) {
	case "upload.completed":
		return s.applyClipUploaded(ctx, tenantID, ev)
	case "scan.completed":
		return s.applyClipScanned(ctx, tenantID, ev)
	default:
		return StorageClipResult{}, apperr.Validation([]map[string]string{
			{"field": "event", "code": "unsupported", "message": "事件仅支持 upload.completed 或 scan.completed"},
		})
	}
}

func (s *Service) applyClipUploaded(ctx context.Context, tenantID string, ev StorageClipEvent) (StorageClipResult, error) {
	if err := validateClipCompletion(ClipCompletionInput{ByteSize: ev.ByteSize, SHA256: ev.SHA256}); err != nil {
		return StorageClipResult{}, err
	}
	digest := strings.ToLower(strings.TrimSpace(ev.SHA256))
	out := StorageClipResult{ClipID: ev.ClipID, Event: ev.Event}
	err := s.store.WithTenant(ctx, tenantID, "tenant", func(tx pgx.Tx) error {
		var sessionID, purpose, objectKey, status string
		var size *int64
		var existingSHA []byte
		var retentionUntil time.Time
		err := tx.QueryRow(ctx, `
			SELECT video_session_id::text, purpose, object_key, status::text,
			       byte_size, sha256, retention_until
			FROM app.session_clip
			WHERE tenant_id = $1 AND id = $2`, tenantID, ev.ClipID).Scan(
			&sessionID, &purpose, &objectKey, &status, &size, &existingSHA, &retentionUntil)
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.NotFound("片段不存在")
		}
		if err != nil {
			return err
		}
		out.Status = status
		if objectKey != strings.TrimSpace(ev.ObjectKey) {
			return apperr.New(409, "VIDEO_CLIP_OBJECT_MISMATCH", "回调对象与片段记录不一致")
		}

		switch status {
		case "deleted":
			return apperr.NotFound("片段不存在")
		case "uploaded", "scanned", "blocked":
			if size != nil && *size == ev.ByteSize && hex.EncodeToString(existingSHA) == digest {
				return nil
			}
			return apperr.New(409, "VIDEO_CLIP_STATE_CONFLICT", "片段已登记且完整性摘要不一致")
		case "pending":
		default:
			return apperr.New(409, "VIDEO_CLIP_STATE_CONFLICT", "片段状态不允许登记上传")
		}

		now := time.Now()
		tag, err := tx.Exec(ctx, `
			UPDATE app.session_clip
			SET status = 'uploaded', byte_size = $3, sha256 = decode($4, 'hex'), uploaded_at = $5
			WHERE tenant_id = $1 AND id = $2 AND status = 'pending'`,
			tenantID, ev.ClipID, ev.ByteSize, digest, now)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return apperr.New(409, "VIDEO_CLIP_STATE_CONFLICT", "片段状态已变更，请重试")
		}
		if err := emitClipUploaded(ctx, tx, tenantID, ev.ClipID, sessionID, purpose, retentionUntil); err != nil {
			return err
		}
		out.Status = "uploaded"
		return nil
	})
	return out, err
}

func (s *Service) applyClipScanned(ctx context.Context, tenantID string, ev StorageClipEvent) (StorageClipResult, error) {
	target, ok := scanTargets[strings.TrimSpace(ev.ScanResult)]
	if !ok {
		return StorageClipResult{}, apperr.Validation([]map[string]string{
			{"field": "scan_result", "code": "unsupported", "message": "扫描结果仅支持 clean 或 infected"},
		})
	}
	out := StorageClipResult{ClipID: ev.ClipID, Event: ev.Event}
	err := s.store.WithTenant(ctx, tenantID, "tenant", func(tx pgx.Tx) error {
		var sessionID, status string
		var scannedAt *time.Time
		err := tx.QueryRow(ctx, `
			SELECT video_session_id::text, status::text, scanned_at
			FROM app.session_clip
			WHERE tenant_id = $1 AND id = $2`, tenantID, ev.ClipID).Scan(&sessionID, &status, &scannedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.NotFound("片段不存在")
		}
		if err != nil {
			return err
		}
		out.Status = status

		switch status {
		case "deleted":
			return apperr.NotFound("片段不存在")
		case "pending":
			return apperr.New(409, "VIDEO_CLIP_NOT_UPLOADED", "片段尚未登记上传")
		case "scanned":
			if target == "scanned" {
				return nil
			}
		case "blocked":
			if target == "blocked" {
				return nil
			}
			return apperr.New(409, "VIDEO_CLIP_STATE_CONFLICT", "片段已被隔离，不能回退为通过")
		case "uploaded":
		default:
			return apperr.New(409, "VIDEO_CLIP_STATE_CONFLICT", "片段状态不允许记录扫描结果")
		}

		now := time.Now()
		tag, err := tx.Exec(ctx, `
			UPDATE app.session_clip SET status = $3, scanned_at = $4
			WHERE tenant_id = $1 AND id = $2 AND status IN ('uploaded', 'scanned')`,
			tenantID, ev.ClipID, target, now)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return apperr.New(409, "VIDEO_CLIP_STATE_CONFLICT", "片段状态已变更，请重试")
		}

		payload, err := json.Marshal(map[string]any{
			"clip_id":          ev.ClipID,
			"video_session_id": sessionID,
			"result":           strings.TrimSpace(ev.ScanResult),
			"scanned_at":       now.UTC().Format(time.RFC3339),
		})
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO app.outbox_event (tenant_id, event_type, aggregate_type, aggregate_id, payload)
			VALUES ($1, 'video.clip.scanned', 'session_clip', $2, $3)`,
			tenantID, ev.ClipID, payload); err != nil {
			return err
		}
		action := "video.clip.scan_passed"
		if target == "blocked" {
			action = "video.clip.scan_blocked"
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO app.audit_log (tenant_id, actor_role, terminal, action, resource_type, resource_id)
			VALUES ($1, 'system', 'callback', $2, 'session_clip', $3)`,
			tenantID, action, ev.ClipID); err != nil {
			return err
		}
		out.Status = target
		return nil
	})
	return out, err
}

func emitClipUploaded(ctx context.Context, tx pgx.Tx, tenantID, clipID, sessionID, purpose string, retentionUntil time.Time) error {
	payload, err := json.Marshal(map[string]any{
		"clip_id":          clipID,
		"video_session_id": sessionID,
		"purpose":          purpose,
		"retention_until":  retentionUntil.UTC().Format(time.RFC3339),
	})
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO app.outbox_event (tenant_id, event_type, aggregate_type, aggregate_id, payload)
		VALUES ($1, 'video.clip.uploaded', 'session_clip', $2, $3)`,
		tenantID, clipID, payload)
	return err
}
