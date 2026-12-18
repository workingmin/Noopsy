// Package logx configures structured JSON logging for all services.
package logx

import (
	"log/slog"
	"os"
	"strings"
)

// New returns a JSON logger tagged with the service name and environment.
func New(service, env, level string) *slog.Logger {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: parseLevel(level),
		ReplaceAttr: func(_ []string, attr slog.Attr) slog.Attr {
			switch attr.Key {
			case slog.TimeKey:
				attr.Key = "ts"
			case slog.LevelKey:
				attr.Key = "level"
			case slog.MessageKey:
				attr.Key = "msg"
			}
			return attr
		},
	})
	return slog.New(handler).With("service", service, "env", env)
}

func parseLevel(level string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
