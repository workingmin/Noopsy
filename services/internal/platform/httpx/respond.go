// Package httpx implements the shared HTTP envelope and middleware stack.
package httpx

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
)

// Envelope is the uniform response body defined in api-spec.md.
type Envelope struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	Data       any    `json:"data"`
	TraceID    string `json:"trace_id"`
	ServerTime string `json:"server_time"`
}

// FieldError is the per-field item returned in data.errors.
type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type traceKey struct{}

var cst = time.FixedZone("CST", 8*60*60)

// WithTraceID stores the request trace id in the context.
func WithTraceID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, traceKey{}, id)
}

// TraceID returns the request trace id, or an empty string.
func TraceID(ctx context.Context) string {
	id, _ := ctx.Value(traceKey{}).(string)
	return id
}

// NewTraceID returns a random 128-bit hex identifier.
func NewTraceID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "0000000000000000"
	}
	return hex.EncodeToString(b[:])
}

// Write renders a success envelope.
func Write(w http.ResponseWriter, r *http.Request, status int, data any) {
	message := "success"
	if status == http.StatusAccepted {
		message = "accepted"
	}
	write(w, r, status, Envelope{
		Code:       "OK",
		Message:    message,
		Data:       data,
		TraceID:    TraceID(r.Context()),
		ServerTime: time.Now().In(cst).Format(time.RFC3339),
	})
}

// WriteError renders an error envelope.
func WriteError(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	WriteErrorData(w, r, status, code, message, nil)
}

// WriteErrorData renders an error envelope with a structured data payload.
func WriteErrorData(w http.ResponseWriter, r *http.Request, status int, code, message string, data any) {
	write(w, r, status, Envelope{
		Code:       code,
		Message:    message,
		Data:       data,
		TraceID:    TraceID(r.Context()),
		ServerTime: time.Now().In(cst).Format(time.RFC3339),
	})
}

// WriteValidation renders VALIDATION_FAILED with field-level errors.
func WriteValidation(w http.ResponseWriter, r *http.Request, fields []FieldError) {
	WriteErrorData(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "字段校验失败", map[string]any{"errors": fields})
}

// DecodeJSON decodes a JSON request body, enforcing size and single-value rules.
// It writes the error response and returns false when decoding fails.
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any, maxBytes int64) bool {
	contentType := r.Header.Get("Content-Type")
	if contentType != "" && !strings.HasPrefix(strings.ToLower(contentType), "application/json") {
		WriteError(w, r, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE", "仅支持 application/json")
		return false
	}
	body := http.MaxBytesReader(w, r.Body, maxBytes)
	decoder := json.NewDecoder(body)
	if err := decoder.Decode(dst); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			WriteError(w, r, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE", "请求体超出大小限制")
			return false
		}
		WriteError(w, r, http.StatusBadRequest, "BAD_REQUEST", "请求体不是合法的 JSON")
		return false
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		WriteError(w, r, http.StatusBadRequest, "BAD_REQUEST", "请求体只能包含一个 JSON 对象")
		return false
	}
	return true
}

func write(w http.ResponseWriter, _ *http.Request, status int, body Envelope) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
