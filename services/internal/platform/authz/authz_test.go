package authz

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/workingmin/noopsy/services/internal/platform/authn"
)

func TestAllowed(t *testing.T) {
	cases := []struct {
		role       string
		permission string
		want       bool
	}{
		{"psy_teacher", "alert.review", true},
		{"psy_teacher", "video.read.staff", true},
		{"head_teacher", "video.read.staff", true},
		{"psy_teacher", "tenant.manage", false},
		{"student", "assessment.take", true},
		{"student", "video.read.staff", false},
		{"counselor", "video.read.case", true},
		{"guardian", "video.read.case", false},
		{"student", "alert.review", false},
		{"sys_admin", "platform.admin", true},
		{"unknown", "assessment.take", false},
	}
	for _, tc := range cases {
		if got := Allowed(tc.role, tc.permission); got != tc.want {
			t.Errorf("Allowed(%q, %q) = %v, want %v", tc.role, tc.permission, got, tc.want)
		}
	}
}

func TestScopeCovers(t *testing.T) {
	if !ScopeCovers("school", "class") {
		t.Fatal("school should cover class")
	}
	if ScopeCovers("class", "school") {
		t.Fatal("class must not cover school")
	}
	if ScopeCovers("", "self") {
		t.Fatal("empty scope must not cover self")
	}
}

func TestRequireAny(t *testing.T) {
	handler := RequireAny("alert.read.school", "alert.read.class")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	withRole := func(role string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/staff/alerts", nil)
		ctx := authn.WithSession(req.Context(), authn.Session{
			Claims: authn.Claims{Subject: "u-1", Audience: "s3", Role: role},
		})
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req.WithContext(ctx))
		return rec
	}

	if rec := withRole("head_teacher"); rec.Code != http.StatusNoContent {
		t.Fatalf("head_teacher want 204, got %d: %s", rec.Code, rec.Body.String())
	}
	if rec := withRole("student"); rec.Code != http.StatusForbidden {
		t.Fatalf("student want 403, got %d", rec.Code)
	}
}
