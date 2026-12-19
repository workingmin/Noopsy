// Package worker runs asynchronous maintenance jobs for cmd/worker.
package worker

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/workingmin/noopsy/services/internal/platform/store"
	"github.com/workingmin/noopsy/services/internal/storage"
)

// Snapshot is the result of one worker tick.
type Snapshot struct {
	At               time.Time `json:"at"`
	Database         string    `json:"database"`
	OverdueAlerts    int64     `json:"overdue_alerts"`
	PendingOutbox    int64     `json:"pending_outbox"`
	PurgedClips      int64     `json:"purged_clips"`
	AnalyzedSessions int64     `json:"analyzed_sessions"`
}

// Worker polls business tables for overdue work.
type Worker struct {
	log     *slog.Logger
	store   *store.Store
	tick    time.Duration
	deleter storage.Deleter
	client  *http.Client
}

// New builds a worker; store may be nil for offline development.
func New(log *slog.Logger, st *store.Store, tick time.Duration) *Worker {
	if tick <= 0 {
		tick = 30 * time.Second
	}
	return &Worker{log: log, store: st, tick: tick}
}

// WithClipDeleter enables retention purges through the object-storage gateway.
func (w *Worker) WithClipDeleter(deleter storage.Deleter) *Worker {
	w.deleter = deleter
	w.client = &http.Client{Timeout: 15 * time.Second}
	return w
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
	purged, err := w.purgeExpiredClips(queryCtx)
	if err != nil {
		return snapshot, fmt.Errorf("purge expired clips: %w", err)
	}
	snapshot.PurgedClips = purged
	workCtx, workCancel := context.WithTimeout(ctx, 30*time.Second)
	defer workCancel()
	analyzed, err := w.analyzeSessions(workCtx)
	if err != nil {
		return snapshot, fmt.Errorf("analyze video sessions: %w", err)
	}
	snapshot.AnalyzedSessions = analyzed
	return snapshot, nil
}

type expiredClip struct {
	id, tenantID, objectKey, status string
}

func (w *Worker) purgeExpiredClips(ctx context.Context) (int64, error) {
	if w.deleter == nil || w.client == nil {
		return 0, nil
	}
	rows, err := w.store.Pool().Query(ctx, `SELECT clip_id::text, tenant_id::text, object_key, status FROM app.list_expired_clips(100)`)
	if err != nil {
		return 0, err
	}
	clips := make([]expiredClip, 0, 16)
	for rows.Next() {
		var clip expiredClip
		if err := rows.Scan(&clip.id, &clip.tenantID, &clip.objectKey, &clip.status); err != nil {
			rows.Close()
			return 0, err
		}
		clips = append(clips, clip)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, err
	}
	rows.Close()

	var purged int64
	for _, clip := range clips {
		if err := w.deleteObject(ctx, clip.objectKey); err != nil {
			w.log.Warn("clip_purge_object_failed", "clip_id", clip.id, "object_key", clip.objectKey, "error", err)
			continue
		}
		var changed bool
		if err := w.store.Pool().QueryRow(ctx,
			`SELECT app.purge_clip($1, $2)`, clip.tenantID, clip.id).Scan(&changed); err != nil {
			w.log.Warn("clip_purge_record_failed", "clip_id", clip.id, "error", err)
			continue
		}
		if changed {
			purged++
			w.log.Info("clip_purged", "clip_id", clip.id, "status", clip.status)
		}
	}
	return purged, nil
}

func (w *Worker) deleteObject(ctx context.Context, objectKey string) error {
	presigned, err := w.deleter.PresignDelete(ctx, objectKey, 5*time.Minute)
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodDelete, presigned.URL, nil)
	if err != nil {
		return err
	}
	response, err := w.client.Do(request)
	if err != nil {
		return err
	}
	_ = response.Body.Close()
	if response.StatusCode == http.StatusNotFound {
		return nil
	}
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return fmt.Errorf("object storage returned %d", response.StatusCode)
	}
	return nil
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
		"purged_clips", snapshot.PurgedClips,
		"analyzed_sessions", snapshot.AnalyzedSessions,
	)
	return nil
}
