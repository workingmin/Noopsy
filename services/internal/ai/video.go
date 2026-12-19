package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/workingmin/noopsy/services/internal/platform/apperr"
	"github.com/workingmin/noopsy/services/internal/platform/store"
)

const (
	videoCapability = "dialog.companion"
	maxSignalBatch  = 30
	maxWindowSpan   = 10 * time.Minute
)

var allowedChannels = map[string]bool{
	"face": true, "voice": true, "behavior": true,
}

var allowedFeatures = map[string]bool{
	"expression_valence":    true,
	"expression_arousal":    true,
	"gaze_off_ratio":        true,
	"head_pose_variance":    true,
	"engagement_score":      true,
	"response_latency_ms":   true,
	"answer_latency_ms":     true,
	"answer_revision_count": true,
	"touch_path_entropy":    true,
	"voice_energy":          true,
	"voice_pause_ratio":     true,
}

// Service is the AI conversation application service.
type Service struct {
	store *store.Store
}

// New builds an AI service.
func New(st *store.Store) *Service { return &Service{store: st} }

// CreateSession starts a client-rendered video session for a student.
func (s *Service) CreateSession(ctx context.Context, tenantID, studentID string, in CreateInput) (CreateResult, error) {
	if tenantID == "" || studentID == "" {
		return CreateResult{}, apperr.Forbidden("缺少学生会话上下文")
	}
	if err := validateCaptureMode(in.CaptureMode); err != nil {
		return CreateResult{}, err
	}
	if in.CaptureMode != "off" && in.ConsentID == "" {
		return CreateResult{}, apperr.New(403, "VIDEO_CONSENT_MISSING", "开启摄像头需要单独的视频采集授权")
	}

	var out CreateResult
	err := s.store.WithTenant(ctx, tenantID, "self", func(tx pgx.Tx) error {
		if err := requireVideoEnabled(ctx, tx, tenantID); err != nil {
			return err
		}
		if in.CaptureMode != "off" {
			if err := requireConsent(ctx, tx, tenantID, studentID, in.ConsentID, "video_capture"); err != nil {
				return err
			}
		}

		conversationID, err := resolveConversation(ctx, tx, tenantID, studentID, in.ConversationID)
		if err != nil {
			return err
		}

		var avatar []byte
		if err := tx.QueryRow(ctx, `SELECT coalesce(settings->'avatar', '{}'::jsonb) FROM app.tenant WHERE id = $1`, tenantID).Scan(&avatar); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return apperr.NotFound("租户不存在")
			}
			return err
		}

		var consent any
		if in.ConsentID != "" {
			consent = in.ConsentID
		}
		var sessionID, renderMode, status string
		if err := tx.QueryRow(ctx, `
			INSERT INTO app.video_session
				(tenant_id, conversation_id, student_id, consent_id, capture_mode, client_platform)
			VALUES ($1, $2, $3, $4, $5::app.capture_mode, $6)
			RETURNING id::text, render_mode, status::text`,
			tenantID, conversationID, studentID, consent, in.CaptureMode, clientPlatform(in.Client)).Scan(&sessionID, &renderMode, &status); err != nil {
			return err
		}

		out = CreateResult{
			VideoSessionID: sessionID,
			ConversationID: conversationID,
			RenderMode:     renderMode,
			Status:         status,
			Avatar:         rawJSON(avatar),
			Capture:        capturePolicy(in.CaptureMode, in.Client.DeviceClass),
			ICE:            nil,
		}
		return nil
	})
	return out, err
}

// ListSessions returns a student's video sessions, newest first.
func (s *Service) ListSessions(ctx context.Context, tenantID, studentID string, limit int, cursor *time.Time) ([]Session, string, error) {
	if tenantID == "" || studentID == "" {
		return nil, "", apperr.Forbidden("缺少学生会话上下文")
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}

	out := make([]Session, 0, limit)
	var next string
	err := s.store.WithTenant(ctx, tenantID, "self", func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT id::text, conversation_id::text, status::text, render_mode, capture_mode::text,
			       coalesce(consent_id::text, ''), coalesce(client_platform, ''), started_at, ended_at,
			       CASE WHEN ended_at IS NULL THEN NULL ELSE extract(epoch FROM ended_at - started_at)::int END,
			       analysis_status, quality
			FROM app.video_session
			WHERE tenant_id = $1 AND student_id = $2
			  AND ($3::timestamptz IS NULL OR started_at < $3)
			ORDER BY started_at DESC
			LIMIT $4`, tenantID, studentID, cursor, limit+1)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			session, err := scanSession(rows)
			if err != nil {
				return err
			}
			out = append(out, session)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if len(out) > limit {
			out = out[:limit]
			next = out[len(out)-1].StartedAt.Format(time.RFC3339Nano)
		}
		return nil
	})
	return out, next, err
}

// GetSession returns one video session owned by the student.
func (s *Service) GetSession(ctx context.Context, tenantID, studentID, sessionID string) (Session, error) {
	if tenantID == "" || studentID == "" {
		return Session{}, apperr.Forbidden("缺少学生会话上下文")
	}
	var out Session
	err := s.store.WithTenant(ctx, tenantID, "self", func(tx pgx.Tx) error {
		row := tx.QueryRow(ctx, `
			SELECT id::text, conversation_id::text, status::text, render_mode, capture_mode::text,
			       coalesce(consent_id::text, ''), coalesce(client_platform, ''), started_at, ended_at,
			       CASE WHEN ended_at IS NULL THEN NULL ELSE extract(epoch FROM ended_at - started_at)::int END,
			       analysis_status, quality
			FROM app.video_session
			WHERE id = $2 AND tenant_id = $1 AND student_id = $3`, tenantID, sessionID, studentID)
		var err error
		out, err = scanSession(row)
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.NotFound("视频会话不存在")
		}
		if err != nil {
			return err
		}
		out.Clips, err = loadClips(ctx, tx, tenantID, sessionID)
		return err
	})
	return out, err
}

// SubmitSignals stores a batch of on-device derived features.
func (s *Service) SubmitSignals(ctx context.Context, tenantID, studentID, sessionID string, batch SignalBatch) (SignalResult, error) {
	if tenantID == "" || studentID == "" {
		return SignalResult{}, apperr.Forbidden("缺少学生会话上下文")
	}
	if err := validateSignals(batch.Signals); err != nil {
		return SignalResult{}, err
	}

	out := SignalResult{VideoSessionID: sessionID, BatchID: batch.BatchID}
	err := s.store.WithTenant(ctx, tenantID, "self", func(tx pgx.Tx) error {
		var status, captureMode, consentID string
		err := tx.QueryRow(ctx, `
			SELECT status::text, capture_mode::text, coalesce(consent_id::text, '')
			FROM app.video_session
			WHERE id = $2 AND tenant_id = $1 AND student_id = $3`, tenantID, sessionID, studentID).
			Scan(&status, &captureMode, &consentID)
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.NotFound("视频会话不存在")
		}
		if err != nil {
			return err
		}
		if status != "active" {
			return apperr.New(409, "VIDEO_SESSION_CLOSED", "视频会话已结束")
		}
		if captureMode == "off" {
			return apperr.New(409, "VIDEO_CAPTURE_DISABLED", "该会话未开启视频采集")
		}
		if err := requireVideoEnabled(ctx, tx, tenantID); err != nil {
			return err
		}
		if consentID == "" {
			return apperr.New(403, "VIDEO_CONSENT_MISSING", "缺少有效的视频采集授权")
		}
		if err := requireConsent(ctx, tx, tenantID, studentID, consentID, "video_capture"); err != nil {
			return err
		}

		modelName, modelVersion := nullableModel(batch.ModelName), nullableModel(batch.ModelVersion)
		for _, signal := range batch.Signals {
			var confidence, quality any
			if signal.Confidence != nil {
				confidence = *signal.Confidence
			}
			if signal.Quality != nil {
				quality = *signal.Quality
			}
			tag, err := tx.Exec(ctx, `
				INSERT INTO app.multimodal_signal
					(tenant_id, video_session_id, channel, feature_code, window_start, window_end,
					 value_num, confidence, quality, model_name, model_version, on_device, raw_uploaded)
				VALUES ($1, $2, $3::app.multimodal_channel, $4, $5, $6, $7, $8, $9, $10, $11, true, false)
				ON CONFLICT (video_session_id, channel, feature_code, window_start) DO NOTHING`,
				tenantID, sessionID, signal.Channel, signal.Feature, signal.WindowFrom, signal.WindowTo,
				*signal.Value, confidence, quality, modelName, modelVersion)
			if err != nil {
				return err
			}
			out.Accepted += int(tag.RowsAffected())
		}
		out.Duplicates = len(batch.Signals) - out.Accepted
		return nil
	})
	return out, err
}

// CloseSession ends an active session and queues multimodal analysis.
func (s *Service) CloseSession(ctx context.Context, tenantID, studentID, sessionID string) (ClosureResult, error) {
	if tenantID == "" || studentID == "" {
		return ClosureResult{}, apperr.Forbidden("缺少学生会话上下文")
	}
	var out ClosureResult
	err := s.store.WithTenant(ctx, tenantID, "self", func(tx pgx.Tx) error {
		var status, analysisStatus string
		var startedAt time.Time
		var endedAt *time.Time
		err := tx.QueryRow(ctx, `
			SELECT status::text, started_at, ended_at, analysis_status
			FROM app.video_session
			WHERE id = $2 AND tenant_id = $1 AND student_id = $3`, tenantID, sessionID, studentID).
			Scan(&status, &startedAt, &endedAt, &analysisStatus)
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.NotFound("视频会话不存在")
		}
		if err != nil {
			return err
		}
		if status == "failed" {
			return apperr.New(409, "VIDEO_SESSION_CLOSED", "视频会话已失败结束")
		}
		if status == "active" {
			err := tx.QueryRow(ctx, `
				UPDATE app.video_session
				SET status = 'ended', ended_at = now(), analysis_status = 'pending'
				WHERE id = $2 AND tenant_id = $1 AND student_id = $3 AND status = 'active'
				RETURNING ended_at, analysis_status`, tenantID, sessionID, studentID).Scan(&endedAt, &analysisStatus)
			if errors.Is(err, pgx.ErrNoRows) {
				if err := tx.QueryRow(ctx, `
					SELECT status::text, ended_at, analysis_status
					FROM app.video_session
					WHERE id = $2 AND tenant_id = $1 AND student_id = $3`, tenantID, sessionID, studentID).
					Scan(&status, &endedAt, &analysisStatus); err != nil {
					return err
				}
			} else if err != nil {
				return err
			}
		}

		var signalCount, channelCount int
		var qualityAvg *float64
		if err := tx.QueryRow(ctx, `
			SELECT count(*), count(DISTINCT channel), avg(quality)::float8
			FROM app.multimodal_signal
			WHERE tenant_id = $1 AND video_session_id = $2`, tenantID, sessionID).
			Scan(&signalCount, &channelCount, &qualityAvg); err != nil {
			return err
		}
		finish := time.Now()
		if endedAt != nil {
			finish = *endedAt
		}
		out = ClosureResult{
			VideoSessionID:  sessionID,
			Status:          "ended",
			EndedAt:         finish,
			DurationSeconds: secondsBetween(startedAt, finish),
			SignalCount:     signalCount,
			SignalCoverage:  float64(channelCount) / 3,
			QualityAvg:      qualityAvg,
			AnalysisStatus:  analysisStatus,
			SummaryURL:      "/api/v1/student/ai/video-sessions/" + sessionID + "/summary",
		}
		return nil
	})
	return out, err
}

// Summary aggregates stored signals into a non-diagnostic student summary.
func (s *Service) Summary(ctx context.Context, tenantID, studentID, sessionID string) (Summary, error) {
	if tenantID == "" || studentID == "" {
		return Summary{}, apperr.Forbidden("缺少学生会话上下文")
	}
	var out Summary
	err := s.store.WithTenant(ctx, tenantID, "self", func(tx pgx.Tx) error {
		var status, analysisStatus string
		var startedAt time.Time
		var endedAt *time.Time
		var analysisResult []byte
		var analysisModel, analysisVersion string
		var analysisConfidence *float64
		var analysisCompletedAt *time.Time
		err := tx.QueryRow(ctx, `
			SELECT status::text, analysis_status, started_at, ended_at,
			       analysis_result, coalesce(analysis_model, ''), coalesce(analysis_model_version, ''),
			       analysis_confidence::float8, analysis_completed_at
			FROM app.video_session
			WHERE id = $2 AND tenant_id = $1 AND student_id = $3`, tenantID, sessionID, studentID).
			Scan(&status, &analysisStatus, &startedAt, &endedAt,
				&analysisResult, &analysisModel, &analysisVersion, &analysisConfidence, &analysisCompletedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.NotFound("视频会话不存在")
		}
		if err != nil {
			return err
		}
		if status == "active" {
			return apperr.New(409, "VIDEO_SESSION_ACTIVE", "视频会话尚未结束")
		}

		aggregate, err := loadSummaryAggregate(ctx, tx, tenantID, sessionID)
		if err != nil {
			return err
		}

		finish := time.Now()
		if endedAt != nil {
			finish = *endedAt
		}
		out = Summary{
			VideoSessionID:  sessionID,
			Status:          status,
			AnalysisStatus:  analysisStatus,
			DurationSeconds: secondsBetween(startedAt, finish),
			SignalCount:     aggregate.Total,
			ChannelCounts:   aggregate.Counts,
			FeatureAverages: aggregate.Averages,
			QualityAvg:      aggregate.QualityAvg,
			Observations:    buildObservations(aggregate.Total, aggregate.Counts, aggregate.Averages, aggregate.QualityAvg),
			Disclaimer:      "视频信号仅用于辅助观察，不构成诊断、人格判断或危机结论。",
			GeneratedAt:     time.Now(),
		}
		if analysisStatus == "ready" && len(analysisResult) > 0 {
			out.Analysis = buildSessionAnalysis(analysisResult, analysisModel, analysisVersion, analysisConfidence, analysisCompletedAt)
		}
		return nil
	})
	return out, err
}

type summaryAggregate struct {
	Total      int
	Counts     map[string]int
	Averages   map[string]float64
	QualityAvg *float64
}

func loadSummaryAggregate(ctx context.Context, tx pgx.Tx, tenantID, sessionID string) (summaryAggregate, error) {
	out := summaryAggregate{
		Counts:   map[string]int{"face": 0, "voice": 0, "behavior": 0},
		Averages: map[string]float64{},
	}
	var faceCount, voiceCount, behaviorCount int
	if err := tx.QueryRow(ctx, `
		SELECT count(*),
		       count(*) FILTER (WHERE channel = 'face'),
		       count(*) FILTER (WHERE channel = 'voice'),
		       count(*) FILTER (WHERE channel = 'behavior'),
		       avg(quality)::float8
		FROM app.multimodal_signal
		WHERE tenant_id = $1 AND video_session_id = $2`, tenantID, sessionID).
		Scan(&out.Total, &faceCount, &voiceCount, &behaviorCount, &out.QualityAvg); err != nil {
		return summaryAggregate{}, err
	}
	out.Counts["face"], out.Counts["voice"], out.Counts["behavior"] = faceCount, voiceCount, behaviorCount

	rows, err := tx.Query(ctx, `
		SELECT channel::text || '.' || feature_code, avg(value_num)::float8
		FROM app.multimodal_signal
		WHERE tenant_id = $1 AND video_session_id = $2 AND value_num IS NOT NULL
		GROUP BY 1
		ORDER BY 1`, tenantID, sessionID)
	if err != nil {
		return summaryAggregate{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var key string
		var value float64
		if err := rows.Scan(&key, &value); err != nil {
			return summaryAggregate{}, err
		}
		out.Averages[key] = value
	}
	if err := rows.Err(); err != nil {
		return summaryAggregate{}, err
	}
	return out, nil
}

func resolveConversation(ctx context.Context, tx pgx.Tx, tenantID, studentID, conversationID string) (string, error) {
	if conversationID != "" {
		var id string
		err := tx.QueryRow(ctx, `
			SELECT c.id::text
			FROM app.ai_conversation c
			JOIN app.student s ON s.user_id = c.user_id AND s.tenant_id = c.tenant_id
			WHERE c.id = $2 AND c.tenant_id = $1 AND s.id = $3 AND c.status = 'active'`,
			tenantID, conversationID, studentID).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return "", apperr.NotFound("对话不存在或已结束")
		}
		return id, err
	}

	var userID *string
	err := tx.QueryRow(ctx, `SELECT user_id::text FROM app.student WHERE id = $2 AND tenant_id = $1 AND status = 'active'`, tenantID, studentID).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", apperr.NotFound("学生不存在")
	}
	if err != nil {
		return "", err
	}
	if userID == nil {
		return "", apperr.New(409, "VIDEO_STUDENT_UNBOUND", "学生尚未绑定账号，无法发起视频咨询")
	}

	var releaseID string
	err = tx.QueryRow(ctx, `
		SELECT id::text FROM app.ai_release
		WHERE capability_key = $1 AND status = 'active'
		ORDER BY published_at DESC NULLS LAST, created_at DESC
		LIMIT 1`, videoCapability).Scan(&releaseID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", apperr.New(409, "AI_RELEASE_MISSING", "对话能力尚未发布")
	}
	if err != nil {
		return "", err
	}

	var id string
	err = tx.QueryRow(ctx, `
		INSERT INTO app.ai_conversation (tenant_id, user_id, terminal, scene, capability_key, release_id)
		VALUES ($1, $2, 's1', 'ai_video', $3, $4)
		RETURNING id::text`, tenantID, *userID, videoCapability, releaseID).Scan(&id)
	return id, err
}

func requireConsent(ctx context.Context, tx pgx.Tx, tenantID, studentID, consentID, consentType string) error {
	var one int
	err := tx.QueryRow(ctx, `
		SELECT 1 FROM app.student_consent
		WHERE id = $1 AND tenant_id = $2 AND student_id = $3
		  AND consent_type = $4::app.consent_type AND status = 'signed'
		  AND (expires_at IS NULL OR expires_at > now())`, consentID, tenantID, studentID, consentType).Scan(&one)
	if errors.Is(err, pgx.ErrNoRows) {
		return apperr.New(403, "VIDEO_CONSENT_MISSING", "缺少有效的视频采集授权")
	}
	return err
}

func validateCaptureMode(mode string) error {
	switch mode {
	case "off", "on_device", "clip_upload":
		return nil
	default:
		return apperr.Validation([]map[string]string{{"field": "capture_mode", "code": "unsupported", "message": "仅支持 off、on_device、clip_upload"}})
	}
}

func capturePolicy(mode, deviceClass string) CapturePolicy {
	policy := CapturePolicy{Mode: mode, UploadIntervalSec: 15, RawUpload: false}
	if mode == "off" {
		return policy
	}
	policy.FPS = 10
	if deviceClass == "low" {
		policy.FPS = 5
	}
	return policy
}

func validateSignals(signals []SignalInput) error {
	if len(signals) == 0 {
		return apperr.Validation([]map[string]string{{"field": "signals", "code": "required", "message": "至少上报一条信号"}})
	}
	if len(signals) > maxSignalBatch {
		return apperr.Validation([]map[string]string{{"field": "signals", "code": "too_many", "message": fmt.Sprintf("单批最多 %d 条信号", maxSignalBatch)}})
	}
	now := time.Now()
	fields := make([]map[string]string, 0, 4)
	for i, signal := range signals {
		prefix := fmt.Sprintf("signals[%d]", i)
		if !allowedChannels[signal.Channel] {
			fields = append(fields, map[string]string{"field": prefix + ".channel", "code": "unsupported", "message": "通道仅支持 face、voice、behavior"})
		}
		if !allowedFeatures[signal.Feature] {
			fields = append(fields, map[string]string{"field": prefix + ".feature", "code": "unsupported", "message": "特征码不在白名单"})
		}
		if signal.WindowFrom.IsZero() || signal.WindowTo.IsZero() {
			fields = append(fields, map[string]string{"field": prefix + ".window", "code": "required", "message": "时间窗不能为空"})
		} else {
			if !signal.WindowTo.After(signal.WindowFrom) {
				fields = append(fields, map[string]string{"field": prefix + ".window", "code": "range", "message": "结束时间必须晚于开始时间"})
			}
			if signal.WindowTo.Sub(signal.WindowFrom) > maxWindowSpan {
				fields = append(fields, map[string]string{"field": prefix + ".window", "code": "range", "message": "时间窗不能超过 10 分钟"})
			}
			if signal.WindowTo.After(now.Add(2 * time.Minute)) {
				fields = append(fields, map[string]string{"field": prefix + ".window_end", "code": "future", "message": "不能上报未来时间窗"})
			}
		}
		if signal.Value == nil || math.IsNaN(*signal.Value) || math.IsInf(*signal.Value, 0) {
			fields = append(fields, map[string]string{"field": prefix + ".value", "code": "required", "message": "信号值必须是有限数字"})
		}
		if signal.Confidence != nil && (*signal.Confidence < 0 || *signal.Confidence > 1 || math.IsNaN(*signal.Confidence)) {
			fields = append(fields, map[string]string{"field": prefix + ".confidence", "code": "range", "message": "置信度需在 0–1 之间"})
		}
		if signal.Quality != nil && (*signal.Quality < 0 || *signal.Quality > 1 || math.IsNaN(*signal.Quality)) {
			fields = append(fields, map[string]string{"field": prefix + ".quality", "code": "range", "message": "质量分需在 0–1 之间"})
		}
	}
	if len(fields) > 0 {
		return apperr.Validation(fields)
	}
	return nil
}

func buildObservations(total int, channels map[string]int, averages map[string]float64, qualityAvg *float64) []string {
	out := make([]string, 0, 5)
	if total == 0 {
		out = append(out, "本次会话未采集到可用的视频信号。")
	} else {
		if channels["face"] > 0 {
			out = append(out, fmt.Sprintf("面部信号覆盖 %d 个时间窗。", channels["face"]))
		}
		if channels["behavior"] > 0 {
			out = append(out, fmt.Sprintf("行为信号覆盖 %d 个时间窗。", channels["behavior"]))
		}
		if value, ok := averages["face.gaze_off_ratio"]; ok && value > 0.5 {
			out = append(out, "部分时间窗视线离屏比例较高，可能与环境干扰或注意力转移有关。")
		}
		if value, ok := averages["face.engagement_score"]; ok && value < 0.4 {
			out = append(out, "部分时间窗参与度偏低，建议结合对话内容与当下状态理解。")
		}
		if value, ok := averages["behavior.response_latency_ms"]; ok && value > 8000 {
			out = append(out, "作答节奏偏慢，建议结合题目难度与当下状态理解。")
		}
		if qualityAvg != nil && *qualityAvg < 0.6 {
			out = append(out, "部分时间窗采集质量一般，解读时需谨慎。")
		}
	}
	return out
}

func scanSession(row pgx.Row) (Session, error) {
	var out Session
	var quality []byte
	err := row.Scan(
		&out.ID, &out.ConversationID, &out.Status, &out.RenderMode, &out.CaptureMode,
		&out.ConsentID, &out.ClientPlatform, &out.StartedAt, &out.EndedAt, &out.DurationSeconds,
		&out.AnalysisStatus, &quality,
	)
	if err != nil {
		return Session{}, err
	}
	out.Quality = rawJSON(quality)
	return out, nil
}

func rawJSON(value []byte) json.RawMessage {
	if len(value) == 0 {
		return json.RawMessage(`{}`)
	}
	return json.RawMessage(value)
}

func nullableModel(value string) any {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return value
}

func clientPlatform(client ClientInfo) string {
	parts := make([]string, 0, 3)
	for _, value := range []string{client.Platform, client.AppVersion, client.DeviceClass} {
		if value = strings.TrimSpace(value); value != "" {
			parts = append(parts, value)
		}
	}
	return strings.Join(parts, "/")
}

func secondsBetween(start, end time.Time) int {
	seconds := int(end.Sub(start).Seconds())
	if seconds < 0 {
		return 0
	}
	return seconds
}

type analysisPayload struct {
	Labels       map[string]string `json:"labels"`
	Observations []string          `json:"observations"`
	Disclaimer   string            `json:"disclaimer"`
}

func requireVideoEnabled(ctx context.Context, tx pgx.Tx, tenantID string) error {
	var enabled bool
	if err := tx.QueryRow(ctx, `
		SELECT coalesce((settings->'video'->>'enabled')::boolean, false)
		FROM app.tenant WHERE id = $1`, tenantID).Scan(&enabled); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.NotFound("租户不存在")
		}
		return err
	}
	if !enabled {
		return apperr.New(403, "VIDEO_DISABLED", "视频咨询未对该校开通或已停用")
	}
	return nil
}

func buildSessionAnalysis(raw []byte, model, version string, confidence *float64, completedAt *time.Time) *SessionAnalysis {
	var payload analysisPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil
	}
	return &SessionAnalysis{
		Model:        model,
		ModelVersion: version,
		Confidence:   confidence,
		Labels:       payload.Labels,
		Observations: payload.Observations,
		Disclaimer:   payload.Disclaimer,
		CompletedAt:  completedAt,
	}
}
