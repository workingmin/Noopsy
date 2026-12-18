package api

import (
	"net/http"

	"github.com/workingmin/noopsy/services/internal/platform/authn"
	"github.com/workingmin/noopsy/services/internal/platform/authz"
	"github.com/workingmin/noopsy/services/internal/platform/httpx"
)

var enumSets = map[string][]string{
	"data_scope":      {"self", "class", "school", "district", "org", "tenant", "platform"},
	"risk_level":      {"green", "yellow", "orange", "red"},
	"alert_level":     {"yellow", "orange", "red"},
	"alert_source":    {"assessment", "dialog", "teacher_report", "help_request", "absence", "letter"},
	"alert_status":    {"pending_review", "excluded", "confirmed", "escalated", "closed"},
	"case_status":     {"self_help", "retest", "referred_org", "referred_medical", "serving", "follow_up", "closed"},
	"order_status":    {"pending_dispatch", "dispatched", "pending_first_visit", "in_service", "no_show", "closed", "follow_up", "archived", "referred_medical", "cancelled"},
	"order_priority":  {"normal", "high", "urgent"},
	"consent_type":    {"assessment", "ai_dialog", "counseling", "data_export"},
	"consent_status":  {"pending", "signed", "revoked", "expired"},
	"task_status":     {"draft", "scheduled", "in_progress", "closed", "cancelled"},
	"session_status":  {"in_progress", "submitted", "scoring", "scored", "abandoned"},
	"content_status":  {"draft", "reviewing", "approved", "published", "offline"},
	"release_status":  {"frozen", "published", "deprecated"},
	"export_status":   {"queued", "running", "succeeded", "failed", "expired"},
	"help_status":     {"submitted", "acknowledged", "handling", "closed"},
	"outbox_status":   {"pending", "published", "failed"},
	"ai_capability":   {"dialog.companion", "risk.detect.fast", "risk.detect.judge", "case.summarize", "report.explain", "parent.guide", "content.moderate", "assessment.interpret"},
	"service_mode":    {"in_person", "video", "phone", "text"},
	"approval_type":   {"export", "break_glass", "qualification"},
	"referral_target": {"org", "medical"},
}

func (d Deps) metaEnums(w http.ResponseWriter, r *http.Request) {
	terminals := make([]map[string]string, 0, 7)
	for _, t := range authn.Terminals() {
		terminals = append(terminals, map[string]string{"code": t.Code, "name": t.Name, "cookie": t.Cookie, "prefix": t.Prefix})
	}
	roles := authz.All()
	httpx.Write(w, r, http.StatusOK, map[string]any{
		"enums":     enumSets,
		"terminals": terminals,
		"roles":     roles,
	})
}

func (d Deps) permissions(w http.ResponseWriter, r *http.Request) {
	session, _ := authn.SessionFrom(r.Context())
	role, _ := authz.Lookup(session.Claims.Role)
	scope := session.Claims.Scope
	if scope == "" {
		scope = role.Scope
	}
	httpx.Write(w, r, http.StatusOK, map[string]any{
		"role":        role.Code,
		"scope":       scope,
		"permissions": role.Permissions,
	})
}
