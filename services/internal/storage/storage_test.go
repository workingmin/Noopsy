package storage

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestHMACSigner(t *testing.T) {
	signer, err := NewHMACSigner("https://media.example.test/upload", strings.Repeat("k", 32))
	if err != nil {
		t.Fatalf("NewHMACSigner: %v", err)
	}
	signer.now = func() time.Time { return time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC) }

	first, err := signer.PresignPut(context.Background(), "video/t/s/c.mp4", "video/mp4", 10*time.Minute)
	if err != nil {
		t.Fatalf("PresignPut: %v", err)
	}
	if !strings.HasPrefix(first.URL, "https://media.example.test/upload/video/t/s/c.mp4?") {
		t.Fatalf("unexpected URL: %s", first.URL)
	}
	if first.Headers["Content-Type"] != "video/mp4" || !strings.Contains(first.URL, "signature=") {
		t.Fatalf("unexpected presign result: %+v", first)
	}
	if !first.ExpiresAt.Equal(time.Date(2026, 12, 19, 10, 10, 0, 0, time.UTC)) {
		t.Fatalf("unexpected expiry: %s", first.ExpiresAt)
	}

	second, _ := signer.PresignPut(context.Background(), "video/t/s/c.mp4", "video/quicktime", 10*time.Minute)
	if second.URL == first.URL {
		t.Fatal("content type must be bound into the signature")
	}
}

func TestHMACSignerValidation(t *testing.T) {
	if _, err := NewHMACSigner("", strings.Repeat("k", 32)); err == nil {
		t.Fatal("empty base must fail")
	}
	if _, err := NewHMACSigner("https://media.example.test", "short"); err == nil {
		t.Fatal("short secret must fail")
	}
}

func signCallback(t *testing.T, secret string, timestamp int64, body []byte) string {
	t.Helper()
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(strconv.FormatInt(timestamp, 10) + "." + string(body)))
	return "t=" + strconv.FormatInt(timestamp, 10) + ",v1=" + hex.EncodeToString(mac.Sum(nil))
}

func TestVerifyCallback(t *testing.T) {
	secret := strings.Repeat("s", 32)
	now := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	body := []byte(`{"event":"upload.completed"}`)

	valid := signCallback(t, secret, now.Unix(), body)
	if err := VerifyCallback(secret, valid, body, now); err != nil {
		t.Fatalf("valid signature rejected: %v", err)
	}
	if err := VerifyCallback(secret, valid, []byte(`{"event":"scan.completed"}`), now); err == nil {
		t.Fatal("tampered body accepted")
	}
	stale := signCallback(t, secret, now.Add(-6*time.Minute).Unix(), body)
	if err := VerifyCallback(secret, stale, body, now); err == nil {
		t.Fatal("stale signature accepted")
	}
	if err := VerifyCallback("", valid, body, now); err == nil {
		t.Fatal("empty secret accepted")
	}
	if err := VerifyCallback(secret, "t=broken", body, now); err == nil {
		t.Fatal("malformed header accepted")
	}
}

func TestVerifyCallbackRejectsBadHex(t *testing.T) {
	secret := strings.Repeat("s", 32)
	now := time.Unix(1766138400, 0).UTC()
	header := "t=" + strconv.FormatInt(now.Unix(), 10) + ",v1=zzzz"
	if err := VerifyCallback(secret, header, []byte("{}"), now); err == nil {
		t.Fatal("non-hex signature accepted")
	}
}

func TestPresignDelete(t *testing.T) {
	signer, err := NewHMACSigner("https://media.example.test/upload", strings.Repeat("k", 32))
	if err != nil {
		t.Fatalf("NewHMACSigner: %v", err)
	}
	signer.now = func() time.Time { return time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC) }
	signed, err := signer.PresignDelete(context.Background(), "video/t/s/c.mp4", 10*time.Minute)
	if err != nil {
		t.Fatalf("PresignDelete: %v", err)
	}
	if !strings.HasPrefix(signed.URL, "https://media.example.test/upload/video/t/s/c.mp4?") {
		t.Fatalf("unexpected URL: %s", signed.URL)
	}
	if !strings.Contains(signed.URL, "signature=") || !signed.ExpiresAt.Equal(time.Date(2026, 12, 19, 10, 10, 0, 0, time.UTC)) {
		t.Fatalf("unexpected deletion capability: %+v", signed)
	}
	if _, err := signer.PresignDelete(context.Background(), "", 10*time.Minute); err == nil {
		t.Fatal("empty object key must fail")
	}
}

func TestPresignGet(t *testing.T) {
	signer, err := NewHMACSigner("https://play.example.test/media", strings.Repeat("k", 32))
	if err != nil {
		t.Fatalf("NewHMACSigner: %v", err)
	}
	signer.now = func() time.Time { return time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC) }
	signed, err := signer.PresignGet(context.Background(), "video/t/s/c.mp4", 5*time.Minute)
	if err != nil {
		t.Fatalf("PresignGet: %v", err)
	}
	if !strings.HasPrefix(signed.URL, "https://play.example.test/media/video/t/s/c.mp4?") {
		t.Fatalf("unexpected URL: %s", signed.URL)
	}
	if !signed.ExpiresAt.Equal(time.Date(2026, 12, 19, 10, 5, 0, 0, time.UTC)) {
		t.Fatalf("unexpected expiry: %s", signed.ExpiresAt)
	}
	deleteURL, _ := signer.PresignDelete(context.Background(), "video/t/s/c.mp4", 5*time.Minute)
	if deleteURL.URL == signed.URL {
		t.Fatal("GET and DELETE capabilities must differ")
	}
}
