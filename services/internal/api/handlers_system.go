package api

import (
	"context"
	"net/http"
	"time"

	"github.com/workingmin/noopsy/services/internal/platform/appinfo"
	"github.com/workingmin/noopsy/services/internal/platform/httpx"
	"github.com/workingmin/noopsy/services/internal/platform/migrate"
)

type checkResult struct {
	Status    string `json:"status"`
	Detail    string `json:"detail,omitempty"`
	LatencyMS int64  `json:"latency_ms,omitempty"`
}

func (d Deps) health(w http.ResponseWriter, r *http.Request) {
	httpx.Write(w, r, http.StatusOK, map[string]any{
		"status":         "ok",
		"service":        appinfo.ServiceAPI,
		"version":        appinfo.Version,
		"uptime_seconds": int64(time.Since(d.Started).Seconds()),
	})
}

func (d Deps) ready(w http.ResponseWriter, r *http.Request) {
	checks := map[string]checkResult{}
	overall := "ok"
	status := http.StatusOK

	if d.Store == nil {
		checks["database"] = checkResult{Status: "unconfigured", Detail: "DATABASE_URL 未配置"}
		overall, status = "degraded", http.StatusServiceUnavailable
	} else {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		start := time.Now()
		err := d.Store.Ping(ctx)
		cancel()
		if err != nil {
			checks["database"] = checkResult{Status: "down", Detail: "数据库不可达", LatencyMS: time.Since(start).Milliseconds()}
			overall, status = "degraded", http.StatusServiceUnavailable
		} else {
			checks["database"] = checkResult{Status: "ok", LatencyMS: time.Since(start).Milliseconds()}
		}
	}

	switch {
	case d.MigrationsErr != nil:
		checks["migrations"] = checkResult{Status: "error", Detail: d.MigrationsErr.Error()}
		overall, status = "degraded", http.StatusServiceUnavailable
	case len(d.Migrations) == 0:
		checks["migrations"] = checkResult{Status: "unconfigured", Detail: "未加载迁移文件"}
	case d.Store != nil && checks["database"].Status == "ok":
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		statusSnapshot, err := migrate.NewRunner(d.Log).Status(ctx, d.Store.Pool(), d.Migrations)
		cancel()
		if err != nil {
			checks["migrations"] = checkResult{Status: "error", Detail: err.Error()}
			overall, status = "degraded", http.StatusServiceUnavailable
		} else if len(statusSnapshot.Pending) > 0 || len(statusSnapshot.Drifted) > 0 {
			checks["migrations"] = checkResult{
				Status: "pending",
				Detail: "存在未应用或校验和不一致的迁移",
			}
			overall, status = "degraded", http.StatusServiceUnavailable
		} else {
			checks["migrations"] = checkResult{Status: "ok"}
		}
	}

	httpx.Write(w, r, status, map[string]any{
		"status":         overall,
		"service":        appinfo.ServiceAPI,
		"version":        appinfo.Version,
		"uptime_seconds": int64(time.Since(d.Started).Seconds()),
		"checks":         checks,
	})
}

func (d Deps) metaVersion(w http.ResponseWriter, r *http.Request) {
	httpx.Write(w, r, http.StatusOK, map[string]any{
		"service":     appinfo.ServiceAPI,
		"version":     appinfo.Version,
		"api_version": appinfo.APIVersion,
		"env":         d.Config.Env,
		"capabilities": map[string]any{
			"ai_gateway":   d.Config.GatewayURL != "",
			"dev_sessions": d.Config.DevSessions,
			"streaming":    "sse",
		},
		"maintenance": nil,
	})
}
