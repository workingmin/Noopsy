package api_test

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/workingmin/noopsy/services/internal/api"
	"github.com/workingmin/noopsy/services/internal/platform/authn"
	"github.com/workingmin/noopsy/services/internal/platform/config"
)

const testSecret = "0123456789abcdef0123456789abcdef"

type testApp struct {
	handler http.Handler
	cfg     config.API
}

func newApp(t *testing.T, devSessions bool) *testApp {
	t.Helper()
	return newAppWithConfig(t, config.API{
		Env:           "dev",
		SessionSecret: testSecret,
		SessionTTL:    time.Hour,
		DevSessions:   devSessions,
		MaxBodyBytes:  1 << 20,
	})
}

func newAppWithConfig(t *testing.T, cfg config.API) *testApp {
	t.Helper()
	if cfg.SessionSecret == "" {
		cfg.SessionSecret = testSecret
	}
	if cfg.SessionTTL == 0 {
		cfg.SessionTTL = time.Hour
	}
	if cfg.MaxBodyBytes == 0 {
		cfg.MaxBodyBytes = 1 << 20
	}
	signer, err := authn.NewSigner(cfg.SessionSecret, cfg.SessionTTL)
	if err != nil {
		t.Fatalf("NewSigner: %v", err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := api.New(api.Deps{
		Config:  cfg,
		Log:     log,
		Signer:  signer,
		Auth:    authn.NewMiddleware(signer, false, ""),
		Started: time.Now(),
	})
	return &testApp{handler: handler, cfg: cfg}
}

func (a *testApp) do(t *testing.T, method, path, body string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	return a.doHeaders(t, method, path, body, nil, cookies...)
}

func (a *testApp) doHeaders(t *testing.T, method, path, body string, headers map[string]string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, req)
	return rec
}

func (a *testApp) devSession(t *testing.T, terminal, role, name string) *http.Cookie {
	t.Helper()
	payload, _ := json.Marshal(map[string]any{"terminal": terminal, "role": role, "name": name})
	rec := a.do(t, http.MethodPost, "/api/v1/auth/dev-sessions", string(payload))
	if rec.Code != http.StatusCreated {
		t.Fatalf("dev session status %d: %s", rec.Code, rec.Body.String())
	}
	for _, cookie := range rec.Result().Cookies() {
		if cookie.Name == authn.CookieName(terminal) {
			return cookie
		}
	}
	t.Fatalf("cookie %s not set", authn.CookieName(terminal))
	return nil
}

func TestHealthAndReadiness(t *testing.T) {
	app := newApp(t, false)

	rec := app.do(t, http.MethodGet, "/healthz", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"status":"ok"`) {
		t.Fatalf("healthz %d: %s", rec.Code, rec.Body.String())
	}

	rec = app.do(t, http.MethodGet, "/readyz", "")
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("readyz want 503 without database, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "unconfigured") {
		t.Fatalf("readyz body: %s", rec.Body.String())
	}

	rec = app.do(t, http.MethodGet, "/api/v1/meta/version", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"api_version":"v1"`) {
		t.Fatalf("meta/version %d: %s", rec.Code, rec.Body.String())
	}
}

func TestProtectedRouteRequiresSession(t *testing.T) {
	app := newApp(t, false)
	rec := app.do(t, http.MethodGet, "/api/v1/student/me", "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", rec.Code)
	}
}

func TestStudentConsentsRequiresSession(t *testing.T) {
	app := newApp(t, false)
	rec := app.do(t, http.MethodGet, "/api/v1/student/consents", "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestStudentConsentsRouteRegistered(t *testing.T) {
	app := newApp(t, true)
	cookie := app.devSession(t, "s1", "student", "林小满")

	rec := app.do(t, http.MethodGet, "/api/v1/student/consents?consent_type=video_capture&active_only=true", "", cookie)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("want 503 without database, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestDevSessionLoginFlow(t *testing.T) {
	app := newApp(t, true)
	cookie := app.devSession(t, "s1", "student", "林小满")

	rec := app.do(t, http.MethodGet, "/api/v1/student/me", "", cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("student/me %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "林小满") {
		t.Fatalf("display name missing: %s", rec.Body.String())
	}

	rec = app.do(t, http.MethodGet, "/api/v1/auth/session", "", cookie)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"terminal":"s1"`) {
		t.Fatalf("auth/session %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "assessment.take") {
		t.Fatalf("permissions missing: %s", rec.Body.String())
	}
}

func TestStaffAlertsEnforcesPermission(t *testing.T) {
	app := newApp(t, true)

	psyTeacher := app.devSession(t, "s3", "psy_teacher", "王老师")
	rec := app.do(t, http.MethodGet, "/api/v1/staff/alerts", "", psyTeacher)
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "SERVICE_UNAVAILABLE") {
		t.Fatalf("psy_teacher alerts %d: %s", rec.Code, rec.Body.String())
	}

	studentOnStaff := app.devSession(t, "s3", "student", "误入学生")
	rec = app.do(t, http.MethodGet, "/api/v1/staff/alerts", "", studentOnStaff)
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "FORBIDDEN") {
		t.Fatalf("student alert access %d: %s", rec.Code, rec.Body.String())
	}
}

func TestVideoRoutesRequireDatabaseAndPermission(t *testing.T) {
	app := newApp(t, true)

	student := app.devSession(t, "s1", "student", "林小满")
	rec := app.do(t, http.MethodGet, "/api/v1/student/ai/video-sessions", "", student)
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "SERVICE_UNAVAILABLE") {
		t.Fatalf("student video sessions %d: %s", rec.Code, rec.Body.String())
	}

	guardian := app.devSession(t, "s1", "guardian", "家长")
	rec = app.do(t, http.MethodGet, "/api/v1/student/ai/video-sessions", "", guardian)
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "FORBIDDEN") {
		t.Fatalf("guardian video sessions %d: %s", rec.Code, rec.Body.String())
	}
}

func TestVideoReadRoutesEnforceRolePermissions(t *testing.T) {
	app := newApp(t, true)
	const sessionID = "11111111-1111-4111-8111-111111111111"

	psyTeacher := app.devSession(t, "s3", "psy_teacher", "王老师")
	rec := app.do(t, http.MethodGet, "/api/v1/staff/students/55555555-5555-4555-8555-555555555551/video-sessions", "", psyTeacher)
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "SERVICE_UNAVAILABLE") {
		t.Fatalf("psy_teacher video sessions %d: %s", rec.Code, rec.Body.String())
	}
	rec = app.do(t, http.MethodGet, "/api/v1/staff/video-sessions/"+sessionID+"/signals", "", psyTeacher)
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "SERVICE_UNAVAILABLE") {
		t.Fatalf("psy_teacher signals %d: %s", rec.Code, rec.Body.String())
	}

	studentOnStaff := app.devSession(t, "s3", "student", "误入学生")
	rec = app.do(t, http.MethodGet, "/api/v1/staff/video-sessions/"+sessionID+"/signals", "", studentOnStaff)
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "FORBIDDEN") {
		t.Fatalf("student staff signals %d: %s", rec.Code, rec.Body.String())
	}

	counselor := app.devSession(t, "s5", "counselor", "陈咨询师")
	rec = app.do(t, http.MethodGet, "/api/v1/counselor/video-sessions/"+sessionID+"/signals", "", counselor)
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "SERVICE_UNAVAILABLE") {
		t.Fatalf("counselor signals %d: %s", rec.Code, rec.Body.String())
	}

	guardianOnS5 := app.devSession(t, "s5", "guardian", "家长")
	rec = app.do(t, http.MethodGet, "/api/v1/counselor/video-sessions/"+sessionID+"/signals", "", guardianOnS5)
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "FORBIDDEN") {
		t.Fatalf("guardian counselor signals %d: %s", rec.Code, rec.Body.String())
	}
}

func TestDevSessionDisabled(t *testing.T) {
	app := newApp(t, false)
	payload := bytes.NewBufferString(`{"terminal":"s1","role":"student"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/dev-sessions", payload)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	app.handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d", rec.Code)
	}
}

func TestDevSessionRejectsUnknownRole(t *testing.T) {
	app := newApp(t, true)
	rec := app.do(t, http.MethodPost, "/api/v1/auth/dev-sessions", `{"terminal":"s1","role":"nobody"}`)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("want 422, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestEnvelopeHasTraceID(t *testing.T) {
	app := newApp(t, false)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/meta/version", nil)
	req.Header.Set("X-Request-Id", "trace-12345678")
	rec := httptest.NewRecorder()
	app.handler.ServeHTTP(rec, req)
	if rec.Header().Get("X-Request-Id") != "trace-12345678" {
		t.Fatalf("X-Request-Id = %q", rec.Header().Get("X-Request-Id"))
	}
	if !strings.Contains(rec.Body.String(), `"trace_id":"trace-12345678"`) {
		t.Fatalf("body: %s", rec.Body.String())
	}
}

func TestDemoSessionDisabled(t *testing.T) {
	app := newAppWithConfig(t, config.API{Env: "dev", DemoMode: false, DemoKey: "k"})
	rec := app.doHeaders(t, http.MethodPost, "/api/v1/auth/demo-sessions", `{"persona":"s3-psy"}`,
		map[string]string{"X-Demo-Key": "k"})
	if rec.Code != http.StatusNotFound {
		t.Fatalf("want 404 when demo mode off, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestDemoSessionRejectsWrongKey(t *testing.T) {
	app := newAppWithConfig(t, config.API{Env: "test", DemoMode: true, DemoKey: "expected"})
	rec := app.doHeaders(t, http.MethodPost, "/api/v1/auth/demo-sessions", `{"persona":"s3-psy"}`,
		map[string]string{"X-Demo-Key": "wrong"})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("want 403 for wrong demo key, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestDemoSessionIssuesTerminalCookie(t *testing.T) {
	app := newAppWithConfig(t, config.API{Env: "test", DemoMode: true, DemoKey: "expected"})
	rec := app.doHeaders(t, http.MethodPost, "/api/v1/auth/demo-sessions", `{"persona":"s4a-leader"}`,
		map[string]string{"X-Demo-Key": "expected"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("want 201, got %d: %s", rec.Code, rec.Body.String())
	}
	for _, cookie := range rec.Result().Cookies() {
		if cookie.Name == authn.CookieName("s4a") && cookie.Value != "" {
			return
		}
	}
	t.Fatalf("cookie %s not set", authn.CookieName("s4a"))
}

func TestSessionTerminalHintPicksMatchingCookie(t *testing.T) {
	app := newApp(t, true)
	s3 := app.devSession(t, "s3", "psy_teacher", "王老师")
	s4a := app.devSession(t, "s4a", "school_leader", "赵校长")
	rec := app.doHeaders(t, http.MethodGet, "/api/v1/auth/session", "",
		map[string]string{"X-Terminal": "s4a"}, s3, s4a)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"terminal":"s4a"`) {
		t.Fatalf("want s4a session, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestSchoolConsoleRoutesAcceptS4aSession(t *testing.T) {
	app := newApp(t, true)
	s4a := app.devSession(t, "s4a", "school_leader", "赵校长")
	for _, path := range []string{"/api/v1/school/dashboard", "/api/v1/school/alerts"} {
		rec := app.do(t, http.MethodGet, path, "", s4a)
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("%s want 503 with store nil, got %d: %s", path, rec.Code, rec.Body.String())
		}
	}
	rec := app.do(t, http.MethodGet, "/api/v1/staff/dashboard/school", "", s4a)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("s4a cookie must not authenticate /staff path, got %d: %s", rec.Code, rec.Body.String())
	}
}
