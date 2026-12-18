package api

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/workingmin/noopsy/services/internal/alert"
	"github.com/workingmin/noopsy/services/internal/platform/authn"
	"github.com/workingmin/noopsy/services/internal/platform/httpx"
	"github.com/workingmin/noopsy/services/internal/reporting"
)

func staffCaller(r *http.Request, session authn.Session) alert.Caller {
	tenantID := strings.TrimSpace(session.Claims.TenantID)
	return alert.Caller{
		UserID:       session.Claims.Subject,
		Role:         session.Claims.Role,
		Terminal:     session.Terminal.Code,
		TenantID:     tenantID,
		SchoolID:     tenantID,
		Scope:        session.Claims.Scope,
		OrgIDs:       session.Claims.OrgIDs,
		TraceID:      httpx.TraceID(r.Context()),
		AccessReason: strings.TrimSpace(r.Header.Get("X-Access-Reason")),
	}
}

func listLimit(w http.ResponseWriter, r *http.Request) (int, bool) {
	raw := r.URL.Query().Get("limit")
	if raw == "" {
		return 20, true
	}
	parsed, err := strconv.Atoi(raw)
	if err != nil || parsed < 1 || parsed > 100 {
		httpx.WriteValidation(w, r, []httpx.FieldError{{Field: "limit", Code: "range", Message: "limit 需为 1-100"}})
		return 0, false
	}
	return parsed, true
}

func (d Deps) staffAlertList(w http.ResponseWriter, r *http.Request) {
	if !d.requireStore(w, r) {
		return
	}
	limit, ok := listLimit(w, r)
	if !ok {
		return
	}
	cursor := r.URL.Query().Get("cursor")
	if len(cursor) > 512 {
		httpx.WriteValidation(w, r, []httpx.FieldError{{Field: "cursor", Code: "invalid", Message: "cursor 无效"}})
		return
	}
	session, _ := authn.SessionFrom(r.Context())
	page, err := alert.New(d.Store).List(r.Context(), staffCaller(r, session),
		r.URL.Query().Get("status"), r.URL.Query().Get("level"), cursor, limit)
	if err != nil {
		d.writeError(w, r, err)
		return
	}
	httpx.Write(w, r, http.StatusOK, map[string]any{
		"items": page.Items,
		"page": map[string]any{
			"limit":       page.Limit,
			"next_cursor": page.NextCursor,
			"has_more":    page.HasMore,
			"total":       len(page.Items),
		},
	})
}

func (d Deps) staffAlertDetail(w http.ResponseWriter, r *http.Request) {
	if !d.requireStore(w, r) {
		return
	}
	session, _ := authn.SessionFrom(r.Context())
	detail, err := alert.New(d.Store).Get(r.Context(), staffCaller(r, session), r.PathValue("id"))
	if err != nil {
		d.writeError(w, r, err)
		return
	}
	setETag(w, detail.Version)
	httpx.Write(w, r, http.StatusOK, detail)
}

func (d Deps) staffAlertReview(w http.ResponseWriter, r *http.Request) {
	if !d.requireStore(w, r) {
		return
	}
	ifMatch, ok := parseIfMatch(w, r)
	if !ok {
		return
	}
	if !requireIdempotencyKey(w, r) {
		return
	}
	var in alert.ReviewInput
	if !httpx.DecodeJSON(w, r, &in, d.Config.MaxBodyBytes) {
		return
	}
	session, _ := authn.SessionFrom(r.Context())
	result, err := alert.New(d.Store).Review(r.Context(), staffCaller(r, session), r.PathValue("id"), ifMatch, in)
	if err != nil {
		d.writeError(w, r, err)
		return
	}
	setETag(w, result.Version)
	httpx.Write(w, r, http.StatusOK, result)
}

func (d Deps) staffCaseList(w http.ResponseWriter, r *http.Request) {
	if !d.requireStore(w, r) {
		return
	}
	limit, ok := listLimit(w, r)
	if !ok {
		return
	}
	cursor := r.URL.Query().Get("cursor")
	if len(cursor) > 512 {
		httpx.WriteValidation(w, r, []httpx.FieldError{{Field: "cursor", Code: "invalid", Message: "cursor 无效"}})
		return
	}
	session, _ := authn.SessionFrom(r.Context())
	page, err := alert.New(d.Store).ListCases(r.Context(), staffCaller(r, session),
		r.URL.Query().Get("status"), cursor, limit)
	if err != nil {
		d.writeError(w, r, err)
		return
	}
	httpx.Write(w, r, http.StatusOK, map[string]any{
		"items": page.Items,
		"page": map[string]any{
			"limit":       page.Limit,
			"next_cursor": page.NextCursor,
			"has_more":    page.HasMore,
			"total":       len(page.Items),
		},
	})
}

func (d Deps) staffCaseDetail(w http.ResponseWriter, r *http.Request) {
	if !d.requireStore(w, r) {
		return
	}
	session, _ := authn.SessionFrom(r.Context())
	detail, err := alert.New(d.Store).GetCase(r.Context(), staffCaller(r, session), r.PathValue("id"))
	if err != nil {
		d.writeError(w, r, err)
		return
	}
	setETag(w, detail.Version)
	httpx.Write(w, r, http.StatusOK, detail)
}

func (d Deps) staffCaseTransition(w http.ResponseWriter, r *http.Request) {
	if !d.requireStore(w, r) {
		return
	}
	ifMatch, ok := parseIfMatch(w, r)
	if !ok {
		return
	}
	if !requireIdempotencyKey(w, r) {
		return
	}
	var in alert.TransitionInput
	if !httpx.DecodeJSON(w, r, &in, d.Config.MaxBodyBytes) {
		return
	}
	session, _ := authn.SessionFrom(r.Context())
	result, err := alert.New(d.Store).Transition(r.Context(), staffCaller(r, session), r.PathValue("id"), ifMatch, in)
	if err != nil {
		d.writeError(w, r, err)
		return
	}
	setETag(w, result.Version)
	httpx.Write(w, r, http.StatusOK, result)
}

func (d Deps) staffDashboardSchool(w http.ResponseWriter, r *http.Request) {
	if !d.requireStore(w, r) {
		return
	}
	session, _ := authn.SessionFrom(r.Context())
	scope := session.Claims.Scope
	if scope != "school" && scope != "class" {
		httpx.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "校级看板仅支持学校或班级范围")
		return
	}
	tenantID := strings.TrimSpace(session.Claims.TenantID)
	dashboard, err := reporting.New(d.Store).School(r.Context(), reporting.Caller{
		TenantID: tenantID, SchoolID: tenantID, Scope: scope, OrgIDs: session.Claims.OrgIDs,
	})
	if err != nil {
		d.writeError(w, r, err)
		return
	}
	httpx.Write(w, r, http.StatusOK, dashboard)
}
