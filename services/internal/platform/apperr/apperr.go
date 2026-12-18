// Package apperr defines domain errors carried to the HTTP layer.
package apperr

import (
	"fmt"
	"net/http"
)

// Error is a domain error with a stable code and HTTP status.
type Error struct {
	Status  int
	Code    string
	Message string
	Data    any
}

// Error implements the error interface.
func (e *Error) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// New builds a domain error.
func New(status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

// WithData attaches a structured payload.
func (e *Error) WithData(data any) *Error {
	e.Data = data
	return e
}

// NotFound returns 404 NOT_FOUND.
func NotFound(message string) *Error {
	return New(http.StatusNotFound, "NOT_FOUND", message)
}

// Forbidden returns 403 FORBIDDEN.
func Forbidden(message string) *Error {
	return New(http.StatusForbidden, "FORBIDDEN", message)
}

// Validation returns 422 VALIDATION_FAILED with field errors.
func Validation(fields []map[string]string) *Error {
	return New(http.StatusUnprocessableEntity, "VALIDATION_FAILED", "字段校验失败").
		WithData(map[string]any{"errors": fields})
}

// ConflictVersion returns 409 CONFLICT_VERSION with the current version.
func ConflictVersion(current int) *Error {
	return New(http.StatusConflict, "CONFLICT_VERSION", "版本冲突，请刷新后重试").
		WithData(map[string]any{"current_version": current})
}
