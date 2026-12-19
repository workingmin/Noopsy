// Package storage signs short-lived object uploads without holding vendor SDKs in domain code.
package storage

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// CallbackSkew bounds how far a callback timestamp may drift from server time.
const CallbackSkew = 5 * time.Minute

// Presigned describes an upload URL and the headers the client must send.
type Presigned struct {
	URL       string            `json:"upload_url"`
	Headers   map[string]string `json:"upload_headers"`
	ExpiresAt time.Time         `json:"upload_expires_at"`
}

// Signer issues short-lived upload capabilities.
type Signer interface {
	PresignPut(ctx context.Context, objectKey, contentType string, ttl time.Duration) (Presigned, error)
}

// Deleter issues short-lived object deletion capabilities.
type Deleter interface {
	PresignDelete(ctx context.Context, objectKey string, ttl time.Duration) (Presigned, error)
}

// Getter issues short-lived object playback capabilities.
type Getter interface {
	PresignGet(ctx context.Context, objectKey string, ttl time.Duration) (Presigned, error)
}

// HMACSigner signs upload URLs for an object-storage gateway.
type HMACSigner struct {
	baseURL string
	key     []byte
	now     func() time.Time
}

// NewHMACSigner builds a signer from the gateway base URL and shared secret.
func NewHMACSigner(baseURL, secret string) (*HMACSigner, error) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		return nil, errors.New("object storage upload base is required")
	}
	parsed, err := url.Parse(baseURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil, errors.New("object storage upload base must be an absolute URL")
	}
	if len(secret) < 32 {
		return nil, errors.New("object storage signing key must be at least 32 bytes")
	}
	return &HMACSigner{baseURL: baseURL, key: []byte(secret), now: time.Now}, nil
}

// PresignPut returns a signed PUT URL scoped to one object and content type.
func (s *HMACSigner) PresignPut(_ context.Context, objectKey, contentType string, ttl time.Duration) (Presigned, error) {
	objectKey = strings.TrimLeft(strings.TrimSpace(objectKey), "/")
	contentType = strings.TrimSpace(contentType)
	if objectKey == "" || contentType == "" {
		return Presigned{}, errors.New("object key and content type are required")
	}
	if ttl <= 0 {
		return Presigned{}, errors.New("upload TTL must be positive")
	}
	expires := s.now().Add(ttl).UTC().Truncate(time.Second)
	payload := "PUT\n" + objectKey + "\n" + contentType + "\n" + strconv.FormatInt(expires.Unix(), 10)
	mac := hmac.New(sha256.New, s.key)
	_, _ = mac.Write([]byte(payload))
	signature := hex.EncodeToString(mac.Sum(nil))

	query := url.Values{}
	query.Set("expires", strconv.FormatInt(expires.Unix(), 10))
	query.Set("content_type", contentType)
	query.Set("signature", signature)
	return Presigned{
		URL:       s.baseURL + "/" + objectKey + "?" + query.Encode(),
		Headers:   map[string]string{"Content-Type": contentType},
		ExpiresAt: expires,
	}, nil
}

// PresignDelete returns a signed DELETE URL scoped to one object.
func (s *HMACSigner) PresignDelete(_ context.Context, objectKey string, ttl time.Duration) (Presigned, error) {
	objectKey = strings.TrimLeft(strings.TrimSpace(objectKey), "/")
	if objectKey == "" {
		return Presigned{}, errors.New("object key is required")
	}
	if ttl <= 0 {
		return Presigned{}, errors.New("deletion TTL must be positive")
	}
	expires := s.now().Add(ttl).UTC().Truncate(time.Second)
	payload := "DELETE\n" + objectKey + "\n" + strconv.FormatInt(expires.Unix(), 10)
	mac := hmac.New(sha256.New, s.key)
	_, _ = mac.Write([]byte(payload))
	signature := hex.EncodeToString(mac.Sum(nil))

	query := url.Values{}
	query.Set("expires", strconv.FormatInt(expires.Unix(), 10))
	query.Set("signature", signature)
	return Presigned{
		URL:       s.baseURL + "/" + objectKey + "?" + query.Encode(),
		ExpiresAt: expires,
	}, nil
}

// PresignGet returns a signed GET URL scoped to one object.
func (s *HMACSigner) PresignGet(_ context.Context, objectKey string, ttl time.Duration) (Presigned, error) {
	objectKey = strings.TrimLeft(strings.TrimSpace(objectKey), "/")
	if objectKey == "" {
		return Presigned{}, errors.New("object key is required")
	}
	if ttl <= 0 {
		return Presigned{}, errors.New("playback TTL must be positive")
	}
	expires := s.now().Add(ttl).UTC().Truncate(time.Second)
	payload := "GET\n" + objectKey + "\n" + strconv.FormatInt(expires.Unix(), 10)
	mac := hmac.New(sha256.New, s.key)
	_, _ = mac.Write([]byte(payload))
	signature := hex.EncodeToString(mac.Sum(nil))

	query := url.Values{}
	query.Set("expires", strconv.FormatInt(expires.Unix(), 10))
	query.Set("signature", signature)
	return Presigned{
		URL:       s.baseURL + "/" + objectKey + "?" + query.Encode(),
		ExpiresAt: expires,
	}, nil
}

// VerifyCallback checks an `X-Signature: t=<unix>,v1=<hex>` header over `t.body`.
func VerifyCallback(secret string, header string, body []byte, now time.Time) error {
	if strings.TrimSpace(secret) == "" {
		return errors.New("callback secret is not configured")
	}
	var timestamp, signature string
	for _, part := range strings.Split(header, ",") {
		part = strings.TrimSpace(part)
		switch {
		case strings.HasPrefix(part, "t="):
			timestamp = strings.TrimPrefix(part, "t=")
		case strings.HasPrefix(part, "v1="):
			signature = strings.TrimPrefix(part, "v1=")
		}
	}
	if timestamp == "" || signature == "" {
		return errors.New("callback signature is malformed")
	}
	unix, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return errors.New("callback timestamp is invalid")
	}
	delta := now.Sub(time.Unix(unix, 0))
	if delta > CallbackSkew || delta < -CallbackSkew {
		return errors.New("callback timestamp is outside the allowed window")
	}
	provided, err := hex.DecodeString(signature)
	if err != nil {
		return errors.New("callback signature is not hex")
	}
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(timestamp + "." + string(body)))
	if !hmac.Equal(provided, mac.Sum(nil)) {
		return errors.New("callback signature mismatch")
	}
	return nil
}
