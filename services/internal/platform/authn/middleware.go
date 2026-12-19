package authn

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/workingmin/noopsy/services/internal/platform/httpx"
)

// Session is the authenticated caller context.
type Session struct {
	Claims   Claims
	Terminal Terminal
	Source   string
}

type sessionKey struct{}

// WithSession stores the session in the context.
func WithSession(ctx context.Context, session Session) context.Context {
	return context.WithValue(ctx, sessionKey{}, session)
}

// SessionFrom returns the session attached by the middleware.
func SessionFrom(ctx context.Context) (Session, bool) {
	session, ok := ctx.Value(sessionKey{}).(Session)
	return session, ok
}

// Middleware authenticates requests and is a no-op when no credential exists.
type Middleware struct {
	Signer *Signer
	Secure bool
	Domain string
}

// NewMiddleware builds the authentication middleware.
func NewMiddleware(signer *Signer, secure bool, domain string) *Middleware {
	return &Middleware{Signer: signer, Secure: secure, Domain: domain}
}

// Authenticate resolves a session from cookie or bearer token.
// Anonymous requests continue without a session; RequireSession enforces login.
func (m *Middleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		expected, scoped := TerminalForPath(r.URL.Path)

		type credential struct {
			token    string
			source   string
			terminal string
		}
		var credentials []credential
		if scoped {
			if c, err := r.Cookie(expected.Cookie); err == nil && c.Value != "" {
				credentials = append(credentials, credential{token: c.Value, source: "cookie", terminal: expected.Code})
			}
		}
		if header := r.Header.Get("Authorization"); strings.HasPrefix(header, "Bearer ") {
			credentials = append(credentials, credential{token: strings.TrimSpace(strings.TrimPrefix(header, "Bearer ")), source: "bearer"})
		}
		if !scoped && len(credentials) == 0 {
			if hint, ok := TerminalByCode(strings.ToLower(strings.TrimSpace(r.Header.Get("X-Terminal")))); ok {
				if c, err := r.Cookie(hint.Cookie); err == nil && c.Value != "" {
					credentials = append(credentials, credential{token: c.Value, source: "cookie", terminal: hint.Code})
				}
			} else {
				for _, t := range registry {
					if c, err := r.Cookie(t.Cookie); err == nil && c.Value != "" {
						credentials = append(credentials, credential{token: c.Value, source: "cookie", terminal: t.Code})
					}
				}
			}
		}
		if len(credentials) == 0 {
			next.ServeHTTP(w, r)
			return
		}

		expired, invalid, mismatch := false, false, false
		mismatchActual := ""
		for _, cred := range credentials {
			claims, err := m.Signer.Verify(cred.token)
			if err != nil {
				if errors.Is(err, ErrExpiredToken) {
					expired = true
				} else {
					invalid = true
				}
				continue
			}
			terminal, ok := TerminalByCode(claims.Audience)
			if !ok {
				invalid = true
				continue
			}
			if scoped && claims.Audience != expected.Code {
				mismatch, mismatchActual = true, claims.Audience
				continue
			}
			if cred.source == "cookie" && cred.terminal != "" && terminal.Code != cred.terminal {
				invalid = true
				continue
			}
			ctx := WithSession(r.Context(), Session{Claims: claims, Terminal: terminal, Source: cred.source})
			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}

		switch {
		case mismatch:
			httpx.WriteErrorData(w, r, http.StatusForbidden, "AUTH_TERMINAL_MISMATCH", "会话与当前终端不匹配",
				map[string]any{"expected": expected.Code, "actual": mismatchActual})
		case expired:
			httpx.WriteError(w, r, http.StatusUnauthorized, "AUTH_SESSION_EXPIRED", "会话已过期，请重新登录")
		default:
			_ = invalid
			httpx.WriteError(w, r, http.StatusUnauthorized, "UNAUTHENTICATED", "会话无效，请重新登录")
		}
	})
}

// RequireSession rejects anonymous requests.
func RequireSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := SessionFrom(r.Context()); !ok {
			httpx.WriteError(w, r, http.StatusUnauthorized, "UNAUTHENTICATED", "请先登录")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// RequireTerminal enforces the terminal audience beyond path scoping.
func RequireTerminal(code string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			session, ok := SessionFrom(r.Context())
			if !ok {
				httpx.WriteError(w, r, http.StatusUnauthorized, "UNAUTHENTICATED", "请先登录")
				return
			}
			if session.Terminal.Code != code {
				httpx.WriteError(w, r, http.StatusForbidden, "AUTH_TERMINAL_MISMATCH", "会话与当前终端不匹配")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// SetSessionCookie writes the terminal session cookie.
func (m *Middleware) SetSessionCookie(w http.ResponseWriter, terminalCode, token string, expires time.Time) {
	name := CookieName(terminalCode)
	if name == "" {
		return
	}
	maxAge := int(time.Until(expires) / time.Second)
	if maxAge < 0 {
		maxAge = 0
	}
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    token,
		Path:     "/",
		Domain:   m.Domain,
		HttpOnly: true,
		Secure:   m.Secure,
		SameSite: http.SameSiteLaxMode,
		Expires:  expires,
		MaxAge:   maxAge,
	})
}

// ClearSessionCookies expires every terminal cookie.
func (m *Middleware) ClearSessionCookies(w http.ResponseWriter) {
	for _, t := range registry {
		http.SetCookie(w, &http.Cookie{
			Name:     t.Cookie,
			Value:    "",
			Path:     "/",
			Domain:   m.Domain,
			HttpOnly: true,
			Secure:   m.Secure,
			SameSite: http.SameSiteLaxMode,
			Expires:  time.Unix(1, 0),
			MaxAge:   -1,
		})
	}
}
