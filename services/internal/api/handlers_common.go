package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/workingmin/noopsy/services/internal/platform/apperr"
	"github.com/workingmin/noopsy/services/internal/platform/authn"
	"github.com/workingmin/noopsy/services/internal/platform/httpx"
)

func (d Deps) requireStore(w http.ResponseWriter, r *http.Request) bool {
	if d.Store != nil {
		return true
	}
	httpx.WriteError(w, r, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "数据库未配置，业务接口暂不可用")
	return false
}

func (d Deps) writeError(w http.ResponseWriter, r *http.Request, err error) {
	var domain *apperr.Error
	if errors.As(err, &domain) {
		httpx.WriteErrorData(w, r, domain.Status, domain.Code, domain.Message, domain.Data)
		return
	}
	d.Log.Error("request_failed", "trace_id", httpx.TraceID(r.Context()), "path", r.URL.Path, "error", err)
	httpx.WriteError(w, r, http.StatusInternalServerError, "INTERNAL", "服务内部错误")
}

func (d Deps) studentContext(w http.ResponseWriter, r *http.Request) (tenantID, studentID string, ok bool) {
	session, authenticated := authn.SessionFrom(r.Context())
	if !authenticated {
		httpx.WriteError(w, r, http.StatusUnauthorized, "UNAUTHENTICATED", "请先登录")
		return "", "", false
	}
	tenantID = strings.TrimSpace(session.Claims.TenantID)
	studentID = strings.TrimSpace(session.Claims.StudentID)
	if studentID == "" && looksLikeUUID(session.Claims.Subject) {
		studentID = session.Claims.Subject
	}
	if tenantID == "" || studentID == "" {
		httpx.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "会话缺少学生或学校上下文")
		return "", "", false
	}
	return tenantID, studentID, true
}

func parseIfMatch(w http.ResponseWriter, r *http.Request) (int, bool) {
	raw := strings.TrimSpace(r.Header.Get("If-Match"))
	if raw == "" {
		httpx.WriteValidation(w, r, []httpx.FieldError{{Field: "If-Match", Code: "required", Message: "缺少版本号"}})
		return 0, false
	}
	raw = strings.TrimPrefix(raw, "W/")
	raw = strings.Trim(raw, `"`)
	version, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || version < 1 {
		httpx.WriteValidation(w, r, []httpx.FieldError{{Field: "If-Match", Code: "invalid", Message: "版本号需为正整数"}})
		return 0, false
	}
	return version, true
}

func requireIdempotencyKey(w http.ResponseWriter, r *http.Request) bool {
	key := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if key == "" {
		httpx.WriteValidation(w, r, []httpx.FieldError{{Field: "Idempotency-Key", Code: "required", Message: "副作用请求缺少幂等键"}})
		return false
	}
	if len(key) > 128 {
		httpx.WriteValidation(w, r, []httpx.FieldError{{Field: "Idempotency-Key", Code: "too_long", Message: "幂等键不能超过 128 字符"}})
		return false
	}
	return true
}

func setETag(w http.ResponseWriter, version int) {
	w.Header().Set("ETag", `"`+strconv.Itoa(version)+`"`)
}

func looksLikeUUID(value string) bool {
	if len(value) != 36 {
		return false
	}
	for i, c := range value {
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return false
			}
		default:
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
				return false
			}
		}
	}
	return true
}
