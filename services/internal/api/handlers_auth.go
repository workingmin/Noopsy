package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/workingmin/noopsy/services/internal/platform/authn"
	"github.com/workingmin/noopsy/services/internal/platform/authz"
	"github.com/workingmin/noopsy/services/internal/platform/httpx"
)

type devSessionRequest struct {
	Terminal   string   `json:"terminal"`
	Role       string   `json:"role"`
	Subject    string   `json:"subject"`
	StudentID  string   `json:"student_id"`
	Name       string   `json:"name"`
	TenantID   string   `json:"tenant_id"`
	OrgIDs     []string `json:"org_ids"`
	Scope      string   `json:"scope"`
	TTLSeconds int      `json:"ttl_seconds"`
}

func (d Deps) devSession(w http.ResponseWriter, r *http.Request) {
	if !d.Config.DevSessions || d.Config.Env == "prod" {
		notFound(w, r)
		return
	}
	var req devSessionRequest
	if !httpx.DecodeJSON(w, r, &req, d.Config.MaxBodyBytes) {
		return
	}
	terminal, ok := authn.TerminalByCode(strings.TrimSpace(req.Terminal))
	if !ok {
		httpx.WriteValidation(w, r, []httpx.FieldError{{Field: "terminal", Code: "invalid", Message: "未知终端"}})
		return
	}
	role, ok := authz.Lookup(strings.TrimSpace(req.Role))
	if !ok {
		httpx.WriteValidation(w, r, []httpx.FieldError{{Field: "role", Code: "invalid", Message: "未知角色"}})
		return
	}
	scope := strings.TrimSpace(req.Scope)
	if scope == "" {
		scope = role.Scope
	}
	if !contains(enumSets["data_scope"], scope) {
		httpx.WriteValidation(w, r, []httpx.FieldError{{Field: "scope", Code: "invalid", Message: "未知数据范围"}})
		return
	}

	subject := strings.TrimSpace(req.Subject)
	if subject == "" {
		subject = "dev-" + role.Code
	}
	ttl := time.Duration(req.TTLSeconds) * time.Second
	if ttl <= 0 {
		ttl = d.Config.SessionTTL
	}
	if ttl > 24*time.Hour {
		ttl = 24 * time.Hour
	}

	claims := authn.Claims{
		Subject:   subject,
		StudentID: strings.TrimSpace(req.StudentID),
		Audience:  terminal.Code,
		TenantID:  strings.TrimSpace(req.TenantID),
		OrgIDs:    req.OrgIDs,
		Role:      role.Code,
		Scope:     scope,
		AMR:       []string{"dev"},
		ExpiresAt: time.Now().Add(ttl).Unix(),
		Name:      strings.TrimSpace(req.Name),
	}
	token, issued, err := d.Signer.Issue(claims)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, "INTERNAL", "签发会话失败")
		return
	}
	d.Auth.SetSessionCookie(w, terminal.Code, token, issued.Expires())
	httpx.Write(w, r, http.StatusCreated, map[string]any{
		"session_token": token,
		"expires_at":    issued.Expires().In(cst).Format(time.RFC3339),
		"terminal":      terminal.Code,
		"role":          role.Code,
		"scope":         scope,
	})
}

func (d Deps) sessionInfo(w http.ResponseWriter, r *http.Request) {
	session, _ := authn.SessionFrom(r.Context())
	role, _ := authz.Lookup(session.Claims.Role)
	scope := session.Claims.Scope
	if scope == "" {
		scope = role.Scope
	}
	httpx.Write(w, r, http.StatusOK, map[string]any{
		"terminal":      session.Terminal.Code,
		"terminal_name": session.Terminal.Name,
		"source":        session.Source,
		"subject":       session.Claims.Subject,
		"display_name":  session.Claims.Name,
		"tenant_id":     session.Claims.TenantID,
		"org_ids":       stringsOrEmpty(session.Claims.OrgIDs),
		"role":          role.Code,
		"role_name":     role.Name,
		"scope":         scope,
		"amr":           stringsOrEmpty(session.Claims.AMR),
		"issued_at":     time.Unix(session.Claims.IssuedAt, 0).In(cst).Format(time.RFC3339),
		"expires_at":    session.Claims.Expires().In(cst).Format(time.RFC3339),
		"permissions":   role.Permissions,
	})
}

func (d Deps) logout(w http.ResponseWriter, r *http.Request) {
	d.Auth.ClearSessionCookies(w)
	httpx.Write(w, r, http.StatusOK, nil)
}

func (d Deps) studentMe(w http.ResponseWriter, r *http.Request) {
	session, _ := authn.SessionFrom(r.Context())
	name := session.Claims.Name
	if name == "" {
		name = "同学"
	}
	httpx.Write(w, r, http.StatusOK, map[string]any{
		"id":           session.Claims.Subject,
		"display_name": name,
		"class_name":   nil,
		"role":         session.Claims.Role,
		"scope":        session.Claims.Scope,
		"tenant_id":    session.Claims.TenantID,
		"org_ids":      stringsOrEmpty(session.Claims.OrgIDs),
		"expires_at":   session.Claims.Expires().In(cst).Format(time.RFC3339),
		"source":       "session",
	})
}

func stringsOrEmpty(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}

func contains(list []string, target string) bool {
	for _, item := range list {
		if item == target {
			return true
		}
	}
	return false
}
