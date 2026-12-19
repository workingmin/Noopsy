package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/workingmin/noopsy/services/internal/ai"
	"github.com/workingmin/noopsy/services/internal/platform/authn"
	"github.com/workingmin/noopsy/services/internal/platform/httpx"
)

func videoReadCaller(r *http.Request) ai.ReadCaller {
	session, _ := authn.SessionFrom(r.Context())
	return ai.ReadCaller{
		UserID:       strings.TrimSpace(session.Claims.Subject),
		Role:         session.Claims.Role,
		Terminal:     session.Terminal.Code,
		TenantID:     strings.TrimSpace(session.Claims.TenantID),
		Scope:        session.Claims.Scope,
		OrgIDs:       session.Claims.OrgIDs,
		TraceID:      httpx.TraceID(r.Context()),
		AccessReason: strings.TrimSpace(r.Header.Get("X-Access-Reason")),
	}
}

func (d Deps) staffStudentVideoSessions(w http.ResponseWriter, r *http.Request) {
	if !d.requireStore(w, r) {
		return
	}
	studentID := strings.TrimSpace(r.PathValue("studentId"))
	if !looksLikeUUID(studentID) {
		httpx.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "学生不存在")
		return
	}
	limit, ok := listLimit(w, r)
	if !ok {
		return
	}
	var cursor *time.Time
	if raw := strings.TrimSpace(r.URL.Query().Get("cursor")); raw != "" {
		parsed, err := time.Parse(time.RFC3339Nano, raw)
		if err != nil {
			httpx.WriteValidation(w, r, []httpx.FieldError{{Field: "cursor", Code: "invalid", Message: "cursor 需为 RFC3339 时间"}})
			return
		}
		cursor = &parsed
	}

	page, err := ai.New(d.Store).ListStudentSessions(r.Context(), videoReadCaller(r), studentID, limit, cursor)
	if err != nil {
		d.writeError(w, r, err)
		return
	}
	httpx.Write(w, r, http.StatusOK, page)
}

func (d Deps) staffVideoSignals(w http.ResponseWriter, r *http.Request) {
	if !d.requireStore(w, r) {
		return
	}
	sessionID, ok := videoSessionID(w, r)
	if !ok {
		return
	}
	review, err := ai.New(d.Store).ReviewVideoSignalsForStaff(r.Context(), videoReadCaller(r), sessionID)
	if err != nil {
		d.writeError(w, r, err)
		return
	}
	httpx.Write(w, r, http.StatusOK, review)
}

func (d Deps) counselorVideoSignals(w http.ResponseWriter, r *http.Request) {
	if !d.requireStore(w, r) {
		return
	}
	sessionID, ok := videoSessionID(w, r)
	if !ok {
		return
	}
	review, err := ai.New(d.Store).ReviewVideoSignalsForCounselor(r.Context(), videoReadCaller(r), sessionID)
	if err != nil {
		d.writeError(w, r, err)
		return
	}
	httpx.Write(w, r, http.StatusOK, review)
}

func (d Deps) staffVideoClipPlayback(w http.ResponseWriter, r *http.Request) {
	if !d.requireStore(w, r) {
		return
	}
	clipID, ok := videoClipID(w, r)
	if !ok {
		return
	}
	playback, err := ai.New(d.Store).ClipPlaybackForStaff(r.Context(), videoReadCaller(r), clipID,
		r.Header.Get("X-Approval-Id"), d.Playback, d.Config.ObjectURLTTL)
	if err != nil {
		d.writeError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.Write(w, r, http.StatusOK, playback)
}

func (d Deps) counselorVideoClipPlayback(w http.ResponseWriter, r *http.Request) {
	if !d.requireStore(w, r) {
		return
	}
	clipID, ok := videoClipID(w, r)
	if !ok {
		return
	}
	playback, err := ai.New(d.Store).ClipPlaybackForCounselor(r.Context(), videoReadCaller(r), clipID,
		r.Header.Get("X-Approval-Id"), d.Playback, d.Config.ObjectURLTTL)
	if err != nil {
		d.writeError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.Write(w, r, http.StatusOK, playback)
}
