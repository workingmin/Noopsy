// Package consent exposes student and guardian consent records.
package consent

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/workingmin/noopsy/services/internal/platform/apperr"
	"github.com/workingmin/noopsy/services/internal/platform/store"
)

// Record is one consent row returned to clients.
type Record struct {
	ID            string          `json:"id"`
	ConsentType   string          `json:"consent_type"`
	Status        string          `json:"status"`
	PolicyVersion string          `json:"policy_version"`
	Scope         json.RawMessage `json:"scope"`
	GrantedAt     *time.Time      `json:"granted_at"`
	ExpiresAt     *time.Time      `json:"expires_at"`
	Active        bool            `json:"active"`
}

// Service is the consent application service.
type Service struct {
	store *store.Store
}

// New builds a consent service.
func New(st *store.Store) *Service { return &Service{store: st} }

// List returns a student's consent records, optionally filtered by type and
// active status.
func (s *Service) List(ctx context.Context, tenantID, studentID, consentType string, activeOnly bool) ([]Record, error) {
	if tenantID == "" || studentID == "" {
		return nil, apperr.Forbidden("缺少学生会话上下文")
	}
	out := make([]Record, 0, 4)
	err := s.store.WithTenant(ctx, tenantID, "self", func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT id::text, consent_type::text, status::text, policy_version, scope,
			       granted_at, expires_at,
			       (status = 'signed' AND (expires_at IS NULL OR expires_at > now())) AS active
			FROM app.student_consent
			WHERE tenant_id = $1 AND student_id = $2
			  AND ($3 = '' OR consent_type = $3::app.consent_type)
			  AND (NOT $4 OR (status = 'signed' AND (expires_at IS NULL OR expires_at > now())))
			ORDER BY consent_type, granted_at DESC NULLS LAST`, tenantID, studentID, consentType, activeOnly)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var record Record
			if err := rows.Scan(
				&record.ID, &record.ConsentType, &record.Status, &record.PolicyVersion,
				&record.Scope, &record.GrantedAt, &record.ExpiresAt, &record.Active,
			); err != nil {
				return err
			}
			out = append(out, record)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

var validConsentTypes = map[string]struct{}{
	"assessment":      {},
	"ai_dialog":       {},
	"counseling":      {},
	"data_export":     {},
	"video_capture":   {},
	"video_recording": {},
}

// ValidType reports whether consentType is known to the schema domain.
func ValidType(consentType string) bool {
	_, ok := validConsentTypes[consentType]
	return ok
}
