package api

import (
	"net/http"
	"strings"

	"github.com/workingmin/noopsy/services/internal/consent"
	"github.com/workingmin/noopsy/services/internal/platform/httpx"
)

func (d Deps) studentConsents(w http.ResponseWriter, r *http.Request) {
	if !d.requireStore(w, r) {
		return
	}
	tenantID, studentID, ok := d.studentContext(w, r)
	if !ok {
		return
	}
	consentType := strings.TrimSpace(r.URL.Query().Get("consent_type"))
	if consentType != "" && !consent.ValidType(consentType) {
		httpx.WriteValidation(w, r, []httpx.FieldError{{Field: "consent_type", Code: "invalid", Message: "授权类型不正确"}})
		return
	}
	activeOnly := strings.EqualFold(strings.TrimSpace(r.URL.Query().Get("active_only")), "true")
	items, err := consent.New(d.Store).List(r.Context(), tenantID, studentID, consentType, activeOnly)
	if err != nil {
		d.writeError(w, r, err)
		return
	}
	httpx.Write(w, r, http.StatusOK, map[string]any{"items": items})
}
