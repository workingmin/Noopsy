// Command api serves the TAP business API on port 9200 by default.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/workingmin/noopsy/services/internal/api"
	"github.com/workingmin/noopsy/services/internal/platform/appinfo"
	"github.com/workingmin/noopsy/services/internal/platform/authn"
	"github.com/workingmin/noopsy/services/internal/platform/config"
	"github.com/workingmin/noopsy/services/internal/platform/logx"
	"github.com/workingmin/noopsy/services/internal/platform/migrate"
	"github.com/workingmin/noopsy/services/internal/platform/store"
	"github.com/workingmin/noopsy/services/internal/storage"
)

var buildCommit = "dev"

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "tap-api: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	flags := flag.NewFlagSet("tap-api", flag.ContinueOnError)
	migrateOnly := flags.Bool("migrate", false, "apply pending migrations and exit")
	showVersion := flags.Bool("version", false, "print version and exit")
	configFile := flags.String("c", "", "reserved config file path; settings are environment-driven")
	if err := flags.Parse(os.Args[1:]); err != nil {
		return err
	}

	cfg, err := config.LoadAPI()
	if err != nil {
		return err
	}
	log := logx.New(appinfo.ServiceAPI, cfg.Env, cfg.LogLevel)
	if *configFile != "" {
		log.Info("config_file_ignored", "path", *configFile, "hint", "configuration is read from environment variables")
	}

	if *showVersion {
		fmt.Printf("%s %s (%s)\n", appinfo.ServiceAPI, appinfo.Version, buildCommit)
		return nil
	}
	if *migrateOnly {
		return applyMigrations(cfg, log)
	}
	if cfg.AutoMigrate {
		if err := applyMigrations(cfg, log); err != nil {
			return err
		}
	}

	signer, err := authn.NewSigner(cfg.SessionSecret, cfg.SessionTTL)
	if err != nil {
		return err
	}
	if cfg.SessionSecret == "dev-only-insecure-session-secret-32b" {
		log.Warn("insecure_dev_session_secret", "hint", "set SESSION_SECRET outside development")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var st *store.Store
	if cfg.DatabaseURL == "" {
		log.Warn("database_unconfigured", "hint", "set DATABASE_URL to enable ready checks and business endpoints")
	} else {
		opened, openErr := store.Open(ctx, cfg.DatabaseURL, int32(envInt("DB_MAX_CONNS", 10)))
		if openErr != nil {
			log.Warn("database_unavailable", "error", openErr)
		} else {
			st = opened
			defer st.Close()
		}
	}

	migrations, migrationsErr := loadMigrations(cfg)
	if migrationsErr != nil {
		log.Warn("migrations_not_loaded", "error", migrationsErr)
	}

	var uploadSigner storage.Signer
	var playbackSigner storage.Getter
	if cfg.ObjectUploadBase != "" || cfg.ObjectSigningKey != "" {
		signer, signerErr := storage.NewHMACSigner(cfg.ObjectUploadBase, cfg.ObjectSigningKey)
		if signerErr != nil {
			if cfg.Env == "prod" {
				return fmt.Errorf("object storage: %w", signerErr)
			}
			log.Warn("object_storage_unconfigured", "error", signerErr)
		} else {
			uploadSigner = signer
		}
	}
	if cfg.ObjectPlaybackBase != "" && cfg.ObjectSigningKey != "" {
		signer, signerErr := storage.NewHMACSigner(cfg.ObjectPlaybackBase, cfg.ObjectSigningKey)
		if signerErr != nil {
			if cfg.Env == "prod" {
				return fmt.Errorf("object storage playback: %w", signerErr)
			}
			log.Warn("object_storage_playback_unconfigured", "error", signerErr)
		} else {
			playbackSigner = signer
		}
	}

	handler := api.New(api.Deps{
		Config:        cfg,
		Log:           log,
		Signer:        signer,
		Auth:          authn.NewMiddleware(signer, cfg.CookieSecure, cfg.CookieDomain),
		Store:         st,
		Migrations:    migrations,
		MigrationsErr: migrationsErr,
		Storage:       uploadSigner,
		Playback:      playbackSigner,
		Started:       time.Now(),
	})

	server := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    1 << 20,
		ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelWarn),
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("api_listening", "addr", cfg.Addr, "version", appinfo.Version, "commit", buildCommit)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		log.Info("shutdown_requested")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	return server.Shutdown(shutdownCtx)
}

func loadMigrations(cfg config.API) ([]migrate.Migration, error) {
	dir, err := migrate.ResolveDir(cfg.MigrationsDir)
	if err != nil {
		return nil, err
	}
	return migrate.Load(os.DirFS(dir))
}

func applyMigrations(cfg config.API, log *slog.Logger) error {
	if cfg.DatabaseURL == "" {
		return errors.New("DATABASE_URL is required to apply migrations")
	}
	dir, err := migrate.ResolveDir(cfg.MigrationsDir)
	if err != nil {
		return err
	}
	migrations, err := migrate.Load(os.DirFS(dir))
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	conn, err := migrate.OpenConn(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close(context.WithoutCancel(ctx)) }()

	applied, err := migrate.NewRunner(log).Apply(ctx, conn, migrations)
	if err != nil {
		return err
	}
	log.Info("migrations_complete", "dir", dir, "applied", applied)
	return nil
}

func envInt(key string, fallback int) int {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(raw)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}
