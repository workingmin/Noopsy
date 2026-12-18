package aigateway

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// Version is the current gateway build version.
const Version = "0.1.0"

// Server is the L1 gateway HTTP handler.
type Server struct {
	cfg      Config
	log      *slog.Logger
	registry *Registry
	handler  http.Handler
}

// New validates channels and builds the gateway routes.
func New(cfg Config, log *slog.Logger) (*Server, error) {
	registry, err := NewRegistry(cfg.Channels)
	if err != nil {
		return nil, err
	}
	s := &Server{cfg: cfg, log: log, registry: registry}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("GET /readyz", s.ready)
	mux.Handle("GET /v1/channels", s.requireToken(http.HandlerFunc(s.channels)))

	var chat http.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeError(w, r, http.StatusServiceUnavailable, "AI_UPSTREAM_UNAVAILABLE", "未配置模型通道")
	})
	if channel, ok := registry.Default(); ok {
		chat = newChannelProxy(channel, log)
	}
	mux.Handle("POST /v1/chat/completions", s.requireToken(chat))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, r, http.StatusNotFound, "NOT_FOUND", "接口不存在")
	})

	s.handler = bodyLimit(mux, cfg.MaxBodyBytes)
	return s, nil
}

// Handler returns the gateway handler chain.
func (s *Server) Handler() http.Handler { return s.handler }

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, r, http.StatusOK, "OK", "success", map[string]any{
		"status":  "ok",
		"service": "tap-ai-gateway",
		"version": Version,
	})
}

func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	count := s.registry.Len()
	status := http.StatusOK
	payloadStatus := "ok"
	if count == 0 {
		status, payloadStatus = http.StatusServiceUnavailable, "degraded"
	}
	writeJSON(w, r, status, "OK", "success", map[string]any{
		"status":   payloadStatus,
		"service":  "tap-ai-gateway",
		"version":  Version,
		"channels": count,
		"checks": map[string]any{
			"channels": map[string]any{"status": payloadStatus, "count": count},
		},
	})
}

func (s *Server) channels(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, r, http.StatusOK, "OK", "success", map[string]any{"items": s.registry.Public()})
}

func (s *Server) requireToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.cfg.Token == "" {
			if s.cfg.Env == "dev" {
				next.ServeHTTP(w, r)
				return
			}
			writeError(w, r, http.StatusServiceUnavailable, "INTERNAL", "网关未配置访问令牌")
			return
		}
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			writeError(w, r, http.StatusUnauthorized, "UNAUTHENTICATED", "缺少网关令牌")
			return
		}
		got := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		if subtle.ConstantTimeCompare([]byte(got), []byte(s.cfg.Token)) != 1 {
			writeError(w, r, http.StatusUnauthorized, "UNAUTHENTICATED", "网关令牌无效")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func bodyLimit(next http.Handler, maxBytes int64) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && maxBytes > 0 {
			r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
		}
		next.ServeHTTP(w, r)
	})
}

type envelope struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	Data       any    `json:"data"`
	TraceID    string `json:"trace_id"`
	ServerTime string `json:"server_time"`
}

func writeJSON(w http.ResponseWriter, r *http.Request, status int, code, message string, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(envelope{
		Code:       code,
		Message:    message,
		Data:       data,
		TraceID:    traceID(r),
		ServerTime: time.Now().In(time.FixedZone("CST", 8*60*60)).Format(time.RFC3339),
	})
}

func writeError(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	writeJSON(w, r, status, code, message, nil)
}

func traceID(r *http.Request) string {
	if id := strings.TrimSpace(r.Header.Get("X-Request-Id")); id != "" {
		return id
	}
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "0000000000000000"
	}
	return hex.EncodeToString(b[:])
}
