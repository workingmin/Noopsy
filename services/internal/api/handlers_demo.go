package api

import (
	"crypto/subtle"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/workingmin/noopsy/services/internal/platform/authn"
	"github.com/workingmin/noopsy/services/internal/platform/authz"
	"github.com/workingmin/noopsy/services/internal/platform/httpx"
)

const demoClassOrgID = "33333333-3333-4333-8333-333333333332"

// demoPersona is a fixed, non-enumerable identity for the pre-acceptance demo.
// Sessions are short-lived and every issuance is audited.
type demoPersona struct {
	ID        string
	Terminal  string
	Role      string
	Name      string
	TenantID  string
	OrgIDs    []string
	Scope     string
	StudentID string
}

var demoPersonas = map[string]demoPersona{
	"s3-psy": {
		ID:       "44444444-4444-4444-8444-444444444441",
		Terminal: "s3",
		Role:     "psy_teacher",
		Name:     "王老师",
		TenantID: "22222222-2222-4222-8222-222222222222",
		Scope:    "school",
	},
	"s3-head": {
		ID:       "44444444-4444-4444-8444-444444444445",
		Terminal: "s3",
		Role:     "head_teacher",
		Name:     "李老师",
		TenantID: "22222222-2222-4222-8222-222222222222",
		OrgIDs:   []string{demoClassOrgID},
		Scope:    "class",
	},
	"s4a-leader": {
		ID:       "44444444-4444-4444-8444-444444444444",
		Terminal: "s4a",
		Role:     "school_leader",
		Name:     "赵校长",
		TenantID: "22222222-2222-4222-8222-222222222222",
		Scope:    "school",
	},
}

type demoSessionRequest struct {
	Persona string `json:"persona"`
}

func (d Deps) demoSession(w http.ResponseWriter, r *http.Request) {
	if !d.Config.DemoMode || d.Config.Env == "prod" {
		notFound(w, r)
		return
	}
	if !demoKeyMatches(r.Header.Get("X-Demo-Key"), d.Config.DemoKey) {
		httpx.WriteError(w, r, http.StatusForbidden, "DEMO_FORBIDDEN", "演示密钥无效")
		return
	}

	var req demoSessionRequest
	if !httpx.DecodeJSON(w, r, &req, d.Config.MaxBodyBytes) {
		return
	}
	personaID := strings.TrimSpace(req.Persona)
	persona, ok := demoPersonas[personaID]
	if !ok {
		httpx.WriteValidation(w, r, []httpx.FieldError{{Field: "persona", Code: "invalid", Message: "未知演示身份"}})
		return
	}
	terminal, ok := authn.TerminalByCode(persona.Terminal)
	if !ok {
		httpx.WriteError(w, r, http.StatusInternalServerError, "INTERNAL", "演示身份配置错误")
		return
	}
	role, ok := authz.Lookup(persona.Role)
	if !ok {
		httpx.WriteError(w, r, http.StatusInternalServerError, "INTERNAL", "演示角色配置错误")
		return
	}

	ttl := 2 * time.Hour
	if d.Config.SessionTTL > 0 && d.Config.SessionTTL < ttl {
		ttl = d.Config.SessionTTL
	}
	claims := authn.Claims{
		Subject:   persona.ID,
		StudentID: persona.StudentID,
		Audience:  terminal.Code,
		TenantID:  persona.TenantID,
		OrgIDs:    persona.OrgIDs,
		Role:      role.Code,
		Scope:     persona.Scope,
		AMR:       []string{"demo"},
		ExpiresAt: time.Now().Add(ttl).Unix(),
		Name:      persona.Name,
	}
	token, issued, err := d.Signer.Issue(claims)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, "INTERNAL", "签发演示会话失败")
		return
	}
	d.Auth.SetSessionCookie(w, terminal.Code, token, issued.Expires())
	d.auditDemoSession(r, persona)

	httpx.Write(w, r, http.StatusCreated, map[string]any{
		"persona":       personaID,
		"session_token": token,
		"expires_at":    issued.Expires().In(cst).Format(time.RFC3339),
		"terminal":      terminal.Code,
		"role":          role.Code,
		"scope":         persona.Scope,
		"display_name":  persona.Name,
		"tenant_id":     persona.TenantID,
	})
}

func demoKeyMatches(provided, expected string) bool {
	if expected == "" || len(provided) != len(expected) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) == 1
}

func (d Deps) auditDemoSession(r *http.Request, persona demoPersona) {
	if d.Store == nil {
		return
	}
	ctx := r.Context()
	err := d.Store.WithTenant(ctx, persona.TenantID, persona.Scope, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO app.audit_log
			  (tenant_id, actor_id, actor_role, terminal, action, resource_type, trace_id, ua)
			VALUES ($1, $2, $3, $4, 'auth.demo_session', 'demo_persona', $5, $6)`,
			persona.TenantID, persona.ID, persona.Role, persona.Terminal,
			httpx.TraceID(ctx), r.UserAgent())
		return err
	})
	if err != nil {
		d.Log.Warn("demo_session_audit_failed", "persona", persona.Role, "error", err)
	}
}
