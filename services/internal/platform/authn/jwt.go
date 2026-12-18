package authn

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrInvalidToken = errors.New("invalid session token")
	ErrExpiredToken = errors.New("session token expired")
)

// Claims is the session payload carried by cookie and bearer tokens.
type Claims struct {
	Subject   string   `json:"sub"`
	StudentID string   `json:"student_id,omitempty"`
	Audience  string   `json:"aud"`
	TenantID  string   `json:"tenant_id,omitempty"`
	OrgIDs    []string `json:"org_ids,omitempty"`
	Role      string   `json:"role"`
	Scope     string   `json:"scope,omitempty"`
	AMR       []string `json:"amr,omitempty"`
	IssuedAt  int64    `json:"iat"`
	ExpiresAt int64    `json:"exp"`
	ID        string   `json:"jti"`
	Name      string   `json:"name,omitempty"`
}

// Expires returns the absolute expiry time.
func (c Claims) Expires() time.Time { return time.Unix(c.ExpiresAt, 0) }

// Signer issues and verifies HS256 session tokens.
type Signer struct {
	key []byte
	ttl time.Duration
	now func() time.Time
}

// NewSigner builds a signer; secrets shorter than 16 bytes are rejected.
func NewSigner(secret string, ttl time.Duration) (*Signer, error) {
	if len(secret) < 16 {
		return nil, fmt.Errorf("session secret must be at least 16 bytes")
	}
	if ttl <= 0 {
		return nil, fmt.Errorf("session ttl must be positive")
	}
	return &Signer{key: []byte(secret), ttl: ttl, now: time.Now}, nil
}

// Issue fills iat/exp/jti as needed and returns the signed token and final claims.
func (s *Signer) Issue(claims Claims) (string, Claims, error) {
	now := s.now().Unix()
	claims.IssuedAt = now
	if claims.ExpiresAt == 0 {
		claims.ExpiresAt = now + int64(s.ttl/time.Second)
	}
	if claims.ExpiresAt <= now {
		return "", Claims{}, fmt.Errorf("expires_at must be in the future")
	}
	if claims.ID == "" {
		claims.ID = randomID()
	}
	if claims.Subject == "" || claims.Audience == "" || claims.Role == "" {
		return "", Claims{}, fmt.Errorf("sub, aud and role are required")
	}

	header, _ := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", Claims{}, err
	}
	signingInput := encode(header) + "." + encode(payload)
	mac := hmac.New(sha256.New, s.key)
	mac.Write([]byte(signingInput))
	return signingInput + "." + encode(mac.Sum(nil)), claims, nil
}

// Verify validates signature, algorithm, expiry and required claims.
func (s *Signer) Verify(token string) (Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Claims{}, ErrInvalidToken
	}
	headerBytes, err := decode(parts[0])
	if err != nil {
		return Claims{}, ErrInvalidToken
	}
	var header struct {
		Alg string `json:"alg"`
		Typ string `json:"typ"`
	}
	if err := json.Unmarshal(headerBytes, &header); err != nil || header.Alg != "HS256" {
		return Claims{}, ErrInvalidToken
	}
	signature, err := decode(parts[2])
	if err != nil {
		return Claims{}, ErrInvalidToken
	}
	mac := hmac.New(sha256.New, s.key)
	mac.Write([]byte(parts[0] + "." + parts[1]))
	if !hmac.Equal(signature, mac.Sum(nil)) {
		return Claims{}, ErrInvalidToken
	}
	payloadBytes, err := decode(parts[1])
	if err != nil {
		return Claims{}, ErrInvalidToken
	}
	var claims Claims
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return Claims{}, ErrInvalidToken
	}
	if claims.Subject == "" || claims.Audience == "" || claims.Role == "" || claims.ExpiresAt == 0 {
		return Claims{}, ErrInvalidToken
	}
	if claims.ExpiresAt <= s.now().Unix() {
		return Claims{}, ErrExpiredToken
	}
	return claims, nil
}

func randomID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b[:])
}

func encode(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func decode(s string) ([]byte, error) { return base64.RawURLEncoding.DecodeString(s) }
