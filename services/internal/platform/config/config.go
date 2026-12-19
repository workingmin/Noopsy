// Package config loads service configuration from environment variables.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const devSessionSecret = "dev-only-insecure-session-secret-32b"

// API is the configuration of cmd/api.
type API struct {
	Env                string
	Addr               string
	DatabaseURL        string
	SessionSecret      string
	SessionTTL         time.Duration
	CookieDomain       string
	CookieSecure       bool
	DevSessions        bool
	DemoMode           bool
	DemoKey            string
	MigrationsDir      string
	AutoMigrate        bool
	GatewayURL         string
	GatewayToken       string
	ObjectUploadBase   string
	ObjectPlaybackBase string
	ObjectSigningKey   string
	ObjectCallbackKey  string
	ObjectURLTTL       time.Duration
	AllowedOrigins     []string
	MaxBodyBytes       int64
	ShutdownTimeout    time.Duration
	ReadHeaderTimeout  time.Duration
	LogLevel           string
}

// AIGateway is the configuration of cmd/ai-gateway.
type AIGateway struct {
	Env             string
	Addr            string
	Token           string
	ChannelsJSON    string
	MaxBodyBytes    int64
	ShutdownTimeout time.Duration
	LogLevel        string
}

// Worker is the configuration of cmd/worker.
type Worker struct {
	Env              string
	DatabaseURL      string
	TickInterval     time.Duration
	ObjectUploadBase string
	ObjectSigningKey string
	ObjectURLTTL     time.Duration
	ShutdownTimeout  time.Duration
	LogLevel         string
}

// LoadAPI loads and validates the API configuration.
func LoadAPI() (API, error) {
	env := strings.ToLower(getenv("NOOPSY_ENV", "dev"))
	switch env {
	case "dev", "test", "staging", "prod":
	default:
		return API{}, fmt.Errorf("NOOPSY_ENV must be dev, test, staging or prod, got %q", env)
	}

	secret := os.Getenv("SESSION_SECRET")
	if secret == "" && env == "dev" {
		secret = devSessionSecret
	}
	if secret == "" {
		return API{}, fmt.Errorf("SESSION_SECRET is required when NOOPSY_ENV=%s", env)
	}
	if env != "dev" && len(secret) < 32 {
		return API{}, fmt.Errorf("SESSION_SECRET must be at least 32 bytes when NOOPSY_ENV=%s", env)
	}

	demoMode := getbool("DEMO_MODE", env == "dev")
	if env == "prod" {
		demoMode = false
	}
	demoKey := getenv("DEMO_KEY", "")
	if demoMode && demoKey == "" && env == "dev" {
		demoKey = "dev-demo-key"
	}
	if demoMode && demoKey == "" {
		return API{}, fmt.Errorf("DEMO_KEY is required when DEMO_MODE=true")
	}

	cfg := API{
		Env:                env,
		Addr:               getenv("API_ADDR", "127.0.0.1:"+getenv("API_PORT", "9200")),
		DatabaseURL:        os.Getenv("DATABASE_URL"),
		SessionSecret:      secret,
		SessionTTL:         getdur("AUTH_SESSION_TTL", 2*time.Hour),
		CookieDomain:       os.Getenv("SESSION_COOKIE_DOMAIN"),
		CookieSecure:       getbool("SESSION_COOKIE_SECURE", env != "dev"),
		DevSessions:        getbool("AUTH_DEV_SESSIONS", env == "dev"),
		DemoMode:           demoMode,
		DemoKey:            demoKey,
		MigrationsDir:      os.Getenv("NOOPSY_MIGRATIONS_DIR"),
		AutoMigrate:        getbool("DB_AUTO_MIGRATE", false),
		GatewayURL:         os.Getenv("LLM_GATEWAY_URL"),
		GatewayToken:       os.Getenv("LLM_GATEWAY_TOKEN"),
		ObjectUploadBase:   strings.TrimRight(strings.TrimSpace(os.Getenv("OBJECT_STORAGE_UPLOAD_BASE")), "/"),
		ObjectPlaybackBase: strings.TrimRight(firstNonEmpty(os.Getenv("OBJECT_STORAGE_PLAYBACK_BASE"), os.Getenv("OBJECT_STORAGE_UPLOAD_BASE")), "/"),
		ObjectSigningKey:   os.Getenv("OBJECT_STORAGE_SIGNING_KEY"),
		ObjectCallbackKey:  firstNonEmpty(os.Getenv("OBJECT_STORAGE_CALLBACK_SECRET"), os.Getenv("OBJECT_STORAGE_SIGNING_KEY")),
		ObjectURLTTL:       getdur("OBJECT_STORAGE_URL_TTL", 10*time.Minute),
		AllowedOrigins:     getlist("CORS_ALLOWED_ORIGINS", defaultOrigins(env)),
		MaxBodyBytes:       int64(getint("HTTP_MAX_BODY_BYTES", 1<<20)),
		ShutdownTimeout:    getdur("HTTP_SHUTDOWN_TIMEOUT", 20*time.Second),
		ReadHeaderTimeout:  getdur("HTTP_READ_HEADER_TIMEOUT", 5*time.Second),
		LogLevel:           getenv("LOG_LEVEL", "info"),
	}
	if env == "prod" && !cfg.CookieSecure {
		return API{}, fmt.Errorf("SESSION_COOKIE_SECURE must be true when NOOPSY_ENV=prod")
	}
	return cfg, nil
}

// LoadAIGateway loads and validates the L1 gateway configuration.
func LoadAIGateway() (AIGateway, error) {
	env := strings.ToLower(getenv("NOOPSY_ENV", "dev"))
	cfg := AIGateway{
		Env:             env,
		Addr:            getenv("AI_GATEWAY_ADDR", "127.0.0.1:9201"),
		Token:           os.Getenv("LLM_GATEWAY_TOKEN"),
		ChannelsJSON:    os.Getenv("LLM_CHANNELS"),
		MaxBodyBytes:    int64(getint("HTTP_MAX_BODY_BYTES", 2<<20)),
		ShutdownTimeout: getdur("HTTP_SHUTDOWN_TIMEOUT", 20*time.Second),
		LogLevel:        getenv("LOG_LEVEL", "info"),
	}
	if cfg.Token == "" && env != "dev" {
		return AIGateway{}, fmt.Errorf("LLM_GATEWAY_TOKEN is required when NOOPSY_ENV=%s", env)
	}
	return cfg, nil
}

// LoadWorker loads and validates the worker configuration.
func LoadWorker() (Worker, error) {
	return Worker{
		Env:              strings.ToLower(getenv("NOOPSY_ENV", "dev")),
		DatabaseURL:      os.Getenv("DATABASE_URL"),
		TickInterval:     getdur("WORKER_TICK", 30*time.Second),
		ObjectUploadBase: strings.TrimRight(strings.TrimSpace(os.Getenv("OBJECT_STORAGE_UPLOAD_BASE")), "/"),
		ObjectSigningKey: os.Getenv("OBJECT_STORAGE_SIGNING_KEY"),
		ObjectURLTTL:     getdur("OBJECT_STORAGE_URL_TTL", 10*time.Minute),
		ShutdownTimeout:  getdur("HTTP_SHUTDOWN_TIMEOUT", 20*time.Second),
		LogLevel:         getenv("LOG_LEVEL", "info"),
	}, nil
}

func defaultOrigins(env string) string {
	if env == "dev" {
		return "http://localhost:5173,http://127.0.0.1:5173,http://localhost:8766"
	}
	return ""
}

func getenv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func getbool(key string, fallback bool) bool {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return parsed
}

func getint(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return parsed
}

func getdur(key string, fallback time.Duration) time.Duration {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(v)
	if err != nil {
		return fallback
	}
	return parsed
}

func getlist(key, fallback string) []string {
	raw := getenv(key, fallback)
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
