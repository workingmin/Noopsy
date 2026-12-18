package aigateway

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testServer(t *testing.T, channels []Channel) *httptest.Server {
	t.Helper()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv, err := New(Config{Env: "test", Token: "gw-token", Channels: channels, MaxBodyBytes: 1 << 20}, log)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	return ts
}

func TestProxyForwardsWithVendorKey(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer vendor-key" {
			t.Errorf("upstream Authorization = %q", got)
		}
		if got := r.Header.Get("Cookie"); got != "" {
			t.Errorf("cookie must not be forwarded, got %q", got)
		}
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("upstream path = %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"id":"cmpl-1"}`)
	}))
	defer upstream.Close()

	ts := testServer(t, []Channel{{Name: "vendor-a", BaseURL: upstream.URL, APIKey: "vendor-key"}})

	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1/chat/completions", strings.NewReader(`{"model":"m","messages":[]}`))
	req.Header.Set("Authorization", "Bearer gw-token")
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: "tap_s1_session", Value: "business-session"})
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "cmpl-1") {
		t.Fatalf("unexpected response %d: %s", resp.StatusCode, body)
	}
	if got := resp.Header.Get("X-Tap-Channel"); got != "vendor-a" {
		t.Errorf("X-Tap-Channel = %q", got)
	}
}

func TestRequiresGatewayToken(t *testing.T) {
	ts := testServer(t, []Channel{{Name: "vendor-a", BaseURL: "https://example.com"}})
	resp, err := http.Post(ts.URL+"/v1/chat/completions", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", resp.StatusCode)
	}
}

func TestChannelsAreMasked(t *testing.T) {
	ts := testServer(t, []Channel{{Name: "vendor-a", BaseURL: "https://api.example.com", APIKey: "super-secret"}})
	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/v1/channels", nil)
	req.Header.Set("Authorization", "Bearer gw-token")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if strings.Contains(string(body), "super-secret") {
		t.Fatalf("api key leaked: %s", body)
	}
	if !strings.Contains(string(body), "api.example.com") {
		t.Fatalf("expected masked host: %s", body)
	}
}

func TestReadyWithoutChannels(t *testing.T) {
	ts := testServer(t, nil)
	resp, err := http.Get(ts.URL + "/readyz")
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("want 503, got %d", resp.StatusCode)
	}
}
