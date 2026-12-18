package authn

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const testSecret = "0123456789abcdef0123456789abcdef"

func newTestSigner(t *testing.T, ttl time.Duration) *Signer {
	t.Helper()
	signer, err := NewSigner(testSecret, ttl)
	if err != nil {
		t.Fatalf("NewSigner: %v", err)
	}
	return signer
}

func TestIssueAndVerify(t *testing.T) {
	signer := newTestSigner(t, time.Hour)
	token, issued, err := signer.Issue(Claims{Subject: "u-1", Audience: "s1", Role: "student", Scope: "self", Name: "林小满"})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	if issued.ID == "" || issued.ExpiresAt <= issued.IssuedAt {
		t.Fatalf("issue did not fill jti/exp: %+v", issued)
	}
	claims, err := signer.Verify(token)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if claims.Subject != "u-1" || claims.Audience != "s1" || claims.Name != "林小满" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}

func TestVerifyRejectsTampering(t *testing.T) {
	signer := newTestSigner(t, time.Hour)
	token, _, err := signer.Issue(Claims{Subject: "u-1", Audience: "s1", Role: "student"})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	tampered := token[:len(token)-2] + "aa"
	if _, err := signer.Verify(tampered); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("want ErrInvalidToken, got %v", err)
	}
}

func TestVerifyRejectsExpired(t *testing.T) {
	signer := newTestSigner(t, time.Hour)
	token, _, err := signer.Issue(Claims{Subject: "u-1", Audience: "s1", Role: "student"})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	signer.now = func() time.Time { return time.Now().Add(2 * time.Hour) }
	if _, err := signer.Verify(token); !errors.Is(err, ErrExpiredToken) {
		t.Fatalf("want ErrExpiredToken, got %v", err)
	}
}

func TestSignerRejectsShortSecret(t *testing.T) {
	if _, err := NewSigner("short", time.Hour); err == nil {
		t.Fatal("expected error for short secret")
	}
}

func TestMiddlewareTerminalMismatch(t *testing.T) {
	signer := newTestSigner(t, time.Hour)
	middleware := NewMiddleware(signer, false, "")
	handler := middleware.Authenticate(RequireSession(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})))

	// A valid s3 token placed in the S1 cookie must be rejected as a mismatch.
	token, _, err := signer.Issue(Claims{Subject: "t-1", Audience: "s3", Role: "psy_teacher"})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/student/me", nil)
	req.AddCookie(&http.Cookie{Name: "tap_s1_session", Value: token})
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("want 403, got %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "AUTH_TERMINAL_MISMATCH") {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}

	// An s3 cookie is invisible to the S1 route and stays anonymous.
	req = httptest.NewRequest(http.MethodGet, "/api/v1/student/me", nil)
	req.AddCookie(&http.Cookie{Name: "tap_s3_session", Value: token})
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("foreign cookie want 401, got %d", rec.Code)
	}
}

func TestMiddlewareAnonymous(t *testing.T) {
	signer := newTestSigner(t, time.Hour)
	middleware := NewMiddleware(signer, false, "")
	handler := middleware.Authenticate(RequireSession(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/student/me", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", rec.Code)
	}
}

func TestSharedPathFallsBackToValidCookie(t *testing.T) {
	signer := newTestSigner(t, time.Hour)
	middleware := NewMiddleware(signer, false, "")
	handler := middleware.Authenticate(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, ok := SessionFrom(r.Context())
		if !ok {
			t.Fatal("session missing")
		}
		_, _ = w.Write([]byte(session.Terminal.Code))
	}))

	stale := signExpired(t, Claims{Subject: "u-1", Audience: "s1", Role: "student"})
	valid, _, err := signer.Issue(Claims{Subject: "u-2", Audience: "s3", Role: "psy_teacher"})
	if err != nil {
		t.Fatalf("Issue valid: %v", err)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/session", nil)
	req.AddCookie(&http.Cookie{Name: "tap_s1_session", Value: stale})
	req.AddCookie(&http.Cookie{Name: "tap_s3_session", Value: valid})
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Body.String() != "s3" {
		t.Fatalf("want s3 session, got %d %q", rec.Code, rec.Body.String())
	}
}

func signExpired(t *testing.T, claims Claims) string {
	t.Helper()
	now := time.Now()
	claims.IssuedAt = now.Add(-2 * time.Hour).Unix()
	claims.ExpiresAt = now.Add(-time.Hour).Unix()
	claims.ID = "expired-test"

	header := encode([]byte(`{"alg":"HS256","typ":"JWT"}`))
	payload, err := json.Marshal(claims)
	if err != nil {
		t.Fatalf("marshal claims: %v", err)
	}
	mac := hmac.New(sha256.New, []byte(testSecret))
	mac.Write([]byte(header + "." + encode(payload)))
	return header + "." + encode(payload) + "." + encode(mac.Sum(nil))
}
