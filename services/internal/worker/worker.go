// Package worker runs asynchronous maintenance jobs for cmd/worker.
package worker

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/workingmin/noopsy/services/internal/platform/store"
)

// Snapshot is the result of one worker tick.
type Snapshot struct {
	At            time.Time `json:"at"`
	Database      string    `json:"database"`
	OverdueAlerts int64     `json:"overdue_alerts"`
	PendingOutbox int64     `json:"pending_outbox"`
}

// Worker polls business tables for overdue work.
type Worker struct {
	log   *slog.Logger
	store *store.Store
	tick  time.Duration
}

// New builds a worker; store may be nil for offline development.
func New(log *slog.Logger, st *store.Store, tick time.Duration) *Worker {
	if tick <= 0 {
		tick = 30 * time.Second
	}
	return &Worker{log: log, store: st, tick: tick}
}

// Run executes ticks until the context is cancelled.
func (w *Worker) Run(ctx context.Context) error {
	w.log.Info("worker_started", "tick", w.tick.String())
	if err := w.runOnce(ctx); err != nil {
		w.log.Warn("worker_tick_failed", "error", err)
	}
	ticker := time.NewTicker(w.tick)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			w.log.Info("worker_stopped")
			return nil
		case <-ticker.C:
			if err := w.runOnce(ctx); err != nil {
				w.log.Warn("worker_tick_failed", "error", err)
			}
		}
	}
}

// Tick performs one poll and returns the snapshot.
func (w *Worker) Tick(ctx context.Context) (Snapshot, error) {
	snapshot := Snapshot{At: time.Now().In(time.FixedZone("CST", 8*60*60)), Database: "unconfigured"}
	if w.store == nil {
		return snapshot, nil
	}
	snapshot.Database = "ok"
	queryCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := w.store.Pool().QueryRow(queryCtx,
		`SELECT count(*) FROM app.alert WHERE status IN ('pending_review','escalated') AND sla_due_at < now()`,
	).Scan(&snapshot.OverdueAlerts); err != nil {
		return snapshot, fmt.Errorf("count overdue alerts: %w", err)
	}
	if err := w.store.Pool().QueryRow(queryCtx,
		`SELECT count(*) FROM app.outbox_event WHERE status IN ('pending','failed') AND available_at <= now()`,
	).Scan(&snapshot.PendingOutbox); err != nil {
		return snapshot, fmt.Errorf("count pending outbox events: %w", err)
	}
	return snapshot, nil
}

func (w *Worker) runOnce(ctx context.Context) error {
	snapshot, err := w.Tick(ctx)
	if err != nil {
		return err
	}
	w.log.Info("worker_tick",
		"database", snapshot.Database,
		"overdue_alerts", snapshot.OverdueAlerts,
		"pending_outbox", snapshot.PendingOutbox,
	)
	return nil
}
