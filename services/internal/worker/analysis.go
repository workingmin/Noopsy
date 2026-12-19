package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"math"

	"github.com/jackc/pgx/v5"
)

const (
	analysisModel        = "noopsy-rules"
	analysisModelVersion = "2026.12"
	analysisBatchSize    = 20
)

func (w *Worker) analyzeSessions(ctx context.Context) (int64, error) {
	if w.store == nil {
		return 0, nil
	}
	rows, err := w.store.Pool().Query(ctx, `SELECT session_id::text, tenant_id::text FROM app.list_pending_analyses($1)`, analysisBatchSize)
	if err != nil {
		return 0, err
	}
	type target struct{ sessionID, tenantID string }
	targets := make([]target, 0, analysisBatchSize)
	for rows.Next() {
		var item target
		if err := rows.Scan(&item.sessionID, &item.tenantID); err != nil {
			rows.Close()
			return 0, err
		}
		targets = append(targets, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, err
	}
	rows.Close()

	var analyzed int64
	for _, item := range targets {
		changed, err := w.analyzeSession(ctx, item.tenantID, item.sessionID)
		if err != nil {
			w.log.Warn("session_analysis_failed", "session_id", item.sessionID, "error", err)
			continue
		}
		if changed {
			analyzed++
			w.log.Info("session_analyzed", "session_id", item.sessionID)
		}
	}
	return analyzed, nil
}

func (w *Worker) analyzeSession(ctx context.Context, tenantID, sessionID string) (bool, error) {
	changed := false
	err := w.store.WithTenant(ctx, tenantID, "tenant", func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			UPDATE app.video_session SET analysis_status = 'processing'
			WHERE id = $2 AND tenant_id = $1 AND status = 'ended' AND analysis_status = 'pending'`,
			tenantID, sessionID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return nil
		}

		var total, faceCount, voiceCount, behaviorCount int
		var qualityAvg *float64
		if err := tx.QueryRow(ctx, `
			SELECT count(*),
			       count(*) FILTER (WHERE channel = 'face'),
			       count(*) FILTER (WHERE channel = 'voice'),
			       count(*) FILTER (WHERE channel = 'behavior'),
			       avg(quality)::float8
			FROM app.multimodal_signal
			WHERE tenant_id = $1 AND video_session_id = $2`, tenantID, sessionID).
			Scan(&total, &faceCount, &voiceCount, &behaviorCount, &qualityAvg); err != nil {
			return err
		}
		var valenceMin, valenceMax *float64
		if err := tx.QueryRow(ctx, `
			SELECT min(value_num)::float8, max(value_num)::float8
			FROM app.multimodal_signal
			WHERE tenant_id = $1 AND video_session_id = $2
			  AND channel = 'face' AND feature_code = 'expression_valence'`, tenantID, sessionID).
			Scan(&valenceMin, &valenceMax); err != nil {
			return err
		}

		payload, confidence := buildAnalysisPayload(total, faceCount, voiceCount, behaviorCount, qualityAvg, valenceMin, valenceMax)
		if _, err := tx.Exec(ctx, `
			UPDATE app.video_session
			SET analysis_status = 'ready', analysis_result = $3, analysis_model = $4,
			    analysis_model_version = $5, analysis_confidence = $6, analysis_completed_at = now()
			WHERE id = $2 AND tenant_id = $1 AND status = 'ended'`,
			tenantID, sessionID, payload, analysisModel, analysisModelVersion, confidence); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO app.audit_log (tenant_id, actor_role, terminal, action, resource_type, resource_id)
			VALUES ($1, 'system', 'worker', 'video.session.analyzed', 'video_session', $2)`,
			tenantID, sessionID); err != nil {
			return err
		}
		changed = true
		return nil
	})
	return changed, err
}

type analysisPayload struct {
	Labels       map[string]string `json:"labels"`
	Observations []string          `json:"observations"`
	Disclaimer   string            `json:"disclaimer"`
}

func buildAnalysisPayload(total, faceCount, voiceCount, behaviorCount int, qualityAvg, valenceMin, valenceMax *float64) ([]byte, float64) {
	channels := 0
	for _, count := range []int{faceCount, voiceCount, behaviorCount} {
		if count > 0 {
			channels++
		}
	}
	coverage := float64(channels) / 3
	quality := 0.0
	if qualityAvg != nil {
		quality = math.Max(0, math.Min(1, *qualityAvg))
	}
	confidence := math.Round(quality*coverage*1000) / 1000

	labels := map[string]string{
		"data_quality":     qualityLabel(quality),
		"channel_coverage": coverageLabel(coverage),
	}
	if valenceMin != nil && valenceMax != nil {
		labels["emotional_range"] = rangeLabel(*valenceMax - *valenceMin)
	}

	observations := []string{
		fmt.Sprintf("本次会话共采集 %d 个时间窗特征，覆盖 %d/3 个通道。", total, channels),
	}
	if qualityAvg != nil {
		observations = append(observations, fmt.Sprintf("平均采集质量 %.2f，结果仅反映端侧可采集程度。", quality))
	}
	if channels < 3 {
		observations = append(observations, "部分通道数据缺失，分析置信度相应下调。")
	}

	payload, _ := json.Marshal(analysisPayload{
		Labels:       labels,
		Observations: observations,
		Disclaimer:   "多模态分析仅用于辅助观察，不构成诊断、人格判断或危机结论。",
	})
	return payload, confidence
}

func qualityLabel(quality float64) string {
	switch {
	case quality >= 0.85:
		return "high"
	case quality >= 0.65:
		return "medium"
	default:
		return "low"
	}
}

func coverageLabel(coverage float64) string {
	switch {
	case coverage >= 0.99:
		return "full"
	case coverage >= 0.66:
		return "partial"
	default:
		return "sparse"
	}
}

func rangeLabel(span float64) string {
	switch {
	case span >= 0.6:
		return "variable"
	case span >= 0.3:
		return "moderate"
	default:
		return "stable"
	}
}
