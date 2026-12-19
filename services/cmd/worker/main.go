// Command worker runs asynchronous maintenance jobs; it listens on no port.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/workingmin/noopsy/services/internal/platform/appinfo"
	"github.com/workingmin/noopsy/services/internal/platform/config"
	"github.com/workingmin/noopsy/services/internal/platform/logx"
	"github.com/workingmin/noopsy/services/internal/platform/store"
	"github.com/workingmin/noopsy/services/internal/storage"
	"github.com/workingmin/noopsy/services/internal/worker"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "tap-worker: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	flags := flag.NewFlagSet("tap-worker", flag.ContinueOnError)
	once := flags.Bool("once", false, "run a single tick and exit")
	if err := flags.Parse(os.Args[1:]); err != nil {
		return err
	}

	cfg, err := config.LoadWorker()
	if err != nil {
		return err
	}
	log := logx.New(appinfo.ServiceWorker, cfg.Env, cfg.LogLevel)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var st *store.Store
	if cfg.DatabaseURL == "" {
		log.Warn("database_unconfigured", "hint", "worker runs heartbeat only")
	} else {
		opened, openErr := store.Open(ctx, cfg.DatabaseURL, 5)
		if openErr != nil {
			log.Warn("database_unavailable", "error", openErr)
		} else {
			st = opened
			defer st.Close()
		}
	}

	w := worker.New(log, st, cfg.TickInterval)
	if cfg.ObjectUploadBase != "" && cfg.ObjectSigningKey != "" {
		signer, signerErr := storage.NewHMACSigner(cfg.ObjectUploadBase, cfg.ObjectSigningKey)
		if signerErr != nil {
			if cfg.Env == "prod" {
				return fmt.Errorf("object storage: %w", signerErr)
			}
			log.Warn("object_storage_unconfigured", "error", signerErr)
		} else {
			w = w.WithClipDeleter(signer)
		}
	} else if cfg.Env == "prod" {
		return fmt.Errorf("object storage is required for clip retention when NOOPSY_ENV=prod")
	}
	if *once {
		snapshot, tickErr := w.Tick(ctx)
		log.Info("worker_tick", "database", snapshot.Database, "overdue_alerts", snapshot.OverdueAlerts, "pending_outbox", snapshot.PendingOutbox, "purged_clips", snapshot.PurgedClips, "analyzed_sessions", snapshot.AnalyzedSessions)
		return tickErr
	}
	return w.Run(ctx)
}
