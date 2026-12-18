// Package assessment implements student assessment tasks, answers, scoring and results.
package assessment

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/workingmin/noopsy/services/internal/platform/apperr"
	"github.com/workingmin/noopsy/services/internal/platform/store"
)

// Service is the assessment application service.
type Service struct {
	store *store.Store
}

// New builds an assessment service.
func New(st *store.Store) *Service { return &Service{store: st} }

// ListTasks returns tasks targeted at the student.
func (s *Service) ListTasks(ctx context.Context, tenantID, studentID string) ([]TaskSummary, error) {
	if tenantID == "" || studentID == "" {
		return nil, apperr.Forbidden("缺少学生会话上下文")
	}
	out := make([]TaskSummary, 0, 4)
	err := s.store.WithTenant(ctx, tenantID, "self", func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT t.id::text, t.title, t.status::text, t.start_at, t.end_at,
			       coalesce(t.scope->>'class_name', ''),
			       i.id::text, i.code, i.name, i.version, i.item_count,
			       tt.status::text, tt.submitted_at
			FROM app.assessment_task t
			JOIN app.instrument i ON i.id = t.instrument_id
			JOIN app.assessment_task_target tt ON tt.task_id = t.id AND tt.student_id = $2
			WHERE t.tenant_id = $1
			ORDER BY t.start_at DESC`, tenantID, studentID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var task TaskSummary
			if err := rows.Scan(
				&task.ID, &task.Title, &task.Status, &task.StartAt, &task.EndAt, &task.ClassName,
				&task.Instrument.ID, &task.Instrument.Code, &task.Instrument.Name,
				&task.Instrument.Version, &task.Instrument.ItemCount,
				&task.Progress.Status, &task.Progress.SubmittedAt,
			); err != nil {
				return err
			}
			out = append(out, task)
		}
		return rows.Err()
	})
	return out, err
}

// GetTask returns a task with its instrument items.
func (s *Service) GetTask(ctx context.Context, tenantID, studentID, taskID string) (TaskDetail, error) {
	if tenantID == "" || studentID == "" {
		return TaskDetail{}, apperr.Forbidden("缺少学生会话上下文")
	}
	var detail TaskDetail
	err := s.store.WithTenant(ctx, tenantID, "self", func(tx pgx.Tx) error {
		task, err := loadTask(ctx, tx, tenantID, studentID, taskID)
		if err != nil {
			return err
		}
		items, err := loadItems(ctx, tx, task.Instrument.ID)
		if err != nil {
			return err
		}
		detail = TaskDetail{TaskSummary: task, Items: items}
		return nil
	})
	return detail, err
}

// StartSession opens or resumes the student's session for a task.
func (s *Service) StartSession(ctx context.Context, tenantID, studentID, taskID string) (SessionSummary, error) {
	if tenantID == "" || studentID == "" {
		return SessionSummary{}, apperr.Forbidden("缺少学生会话上下文")
	}
	var out SessionSummary
	err := s.store.WithTenant(ctx, tenantID, "self", func(tx pgx.Tx) error {
		var taskStatus string
		var startAt, endAt time.Time
		var instrumentID string
		err := tx.QueryRow(ctx, `
			SELECT t.status::text, t.start_at, t.end_at, t.instrument_id::text
			FROM app.assessment_task t
			JOIN app.assessment_task_target tt ON tt.task_id = t.id AND tt.student_id = $3
			WHERE t.id = $2 AND t.tenant_id = $1
			FOR UPDATE OF t`, tenantID, taskID, studentID).
			Scan(&taskStatus, &startAt, &endAt, &instrumentID)
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.NotFound("测评任务不存在或未下发")
		}
		if err != nil {
			return err
		}
		now := time.Now()
		if taskStatus != "scheduled" && taskStatus != "in_progress" {
			return apperr.New(409, "TASK_CLOSED", "测评任务已结束")
		}
		if now.Before(startAt) {
			return apperr.New(409, "TASK_CLOSED", "测评尚未开始")
		}
		if now.After(endAt) {
			return apperr.New(409, "TASK_CLOSED", "测评已结束")
		}

		var sessionID string
		var status string
		var startedAt time.Time
		var submittedAt *time.Time
		err = tx.QueryRow(ctx, `
			INSERT INTO app.assessment_session (tenant_id, task_id, student_id, status)
			VALUES ($1, $2, $3, 'in_progress')
			ON CONFLICT (task_id, student_id) DO UPDATE SET updated_at = now()
			RETURNING id::text, status::text, started_at, submitted_at`,
			tenantID, taskID, studentID).Scan(&sessionID, &status, &startedAt, &submittedAt)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE app.assessment_task_target
			SET status = CASE WHEN status = 'pending' THEN 'in_progress'::app.target_status ELSE status END,
			    first_opened_at = coalesce(first_opened_at, now())
			WHERE task_id = $1 AND student_id = $2`, taskID, studentID); err != nil {
			return err
		}

		var instrument InstrumentSummary
		if err := tx.QueryRow(ctx, `
			SELECT i.id::text, i.code, i.name, i.version, i.item_count, t.title
			FROM app.instrument i JOIN app.assessment_task t ON t.instrument_id = i.id
			WHERE i.id = $1`, instrumentID).
			Scan(&instrument.ID, &instrument.Code, &instrument.Name, &instrument.Version, &instrument.ItemCount, &out.TaskTitle); err != nil {
			return err
		}
		out = SessionSummary{
			ID: sessionID, TaskID: taskID, TaskTitle: out.TaskTitle, Status: status,
			StartedAt: startedAt, SubmittedAt: submittedAt, Instrument: instrument,
		}
		return nil
	})
	return out, err
}

// GetSession returns the session with items, answers and progress.
func (s *Service) GetSession(ctx context.Context, tenantID, studentID, sessionID string) (SessionDetail, error) {
	if tenantID == "" || studentID == "" {
		return SessionDetail{}, apperr.Forbidden("缺少学生会话上下文")
	}
	var out SessionDetail
	err := s.store.WithTenant(ctx, tenantID, "self", func(tx pgx.Tx) error {
		var instrumentID string
		err := tx.QueryRow(ctx, `
			SELECT s.id::text, s.task_id::text, t.title, s.status::text, s.started_at, s.submitted_at,
			       s.duration_seconds, i.id::text, i.code, i.name, i.version, i.item_count
			FROM app.assessment_session s
			JOIN app.assessment_task t ON t.id = s.task_id
			JOIN app.instrument i ON i.id = t.instrument_id
			WHERE s.id = $2 AND s.tenant_id = $1 AND s.student_id = $3`,
			tenantID, sessionID, studentID).
			Scan(&out.ID, &out.TaskID, &out.TaskTitle, &out.Status, &out.StartedAt, &out.SubmittedAt,
				&out.DurationSeconds, &out.Instrument.ID, &out.Instrument.Code, &out.Instrument.Name,
				&out.Instrument.Version, &out.Instrument.ItemCount, &instrumentID)
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.NotFound("作答会话不存在")
		}
		if err != nil {
			return err
		}

		out.Items, err = loadItems(ctx, tx, out.Instrument.ID)
		if err != nil {
			return err
		}
		out.Answers = map[string]json.RawMessage{}
		rows, err := tx.Query(ctx, `SELECT item_id::text, raw_value FROM app.assessment_answer WHERE session_id = $1`, sessionID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var itemID string
			var raw []byte
			if err := rows.Scan(&itemID, &raw); err != nil {
				return err
			}
			out.Answers[itemID] = append(json.RawMessage(nil), raw...)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		out.Answered = len(out.Answers)
		out.Total = len(out.Items)
		return nil
	})
	return out, err
}

// SaveAnswers upserts a batch of answers.
func (s *Service) SaveAnswers(ctx context.Context, tenantID, studentID, sessionID string, answers []AnswerInput, clientSeq int) (SaveResult, error) {
	if tenantID == "" || studentID == "" {
		return SaveResult{}, apperr.Forbidden("缺少学生会话上下文")
	}
	if len(answers) == 0 {
		return SaveResult{}, apperr.Validation([]map[string]string{{"field": "answers", "code": "required", "message": "至少提交一道题"}})
	}
	if len(answers) > 200 {
		return SaveResult{}, apperr.Validation([]map[string]string{{"field": "answers", "code": "too_many", "message": "单次最多 200 道题"}})
	}
	out := SaveResult{ClientSeq: clientSeq}
	err := s.store.WithTenant(ctx, tenantID, "self", func(tx pgx.Tx) error {
		var status, instrumentID string
		err := tx.QueryRow(ctx, `
			SELECT s.status::text, t.instrument_id::text
			FROM app.assessment_session s JOIN app.assessment_task t ON t.id = s.task_id
			WHERE s.id = $2 AND s.tenant_id = $1 AND s.student_id = $3
			FOR UPDATE OF s`, tenantID, sessionID, studentID).Scan(&status, &instrumentID)
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.NotFound("作答会话不存在")
		}
		if err != nil {
			return err
		}
		if status != "in_progress" {
			return apperr.New(409, "STATE_TRANSITION_INVALID", "会话已提交，不能继续作答")
		}
		items, err := loadItems(ctx, tx, instrumentID)
		if err != nil {
			return err
		}
		byID := make(map[string]Item, len(items))
		for _, item := range items {
			byID[item.ID] = item
		}
		for _, answer := range answers {
			item, ok := byID[answer.ItemID]
			if !ok {
				return apperr.Validation([]map[string]string{{"field": "item_id", "code": "invalid", "message": "题目不属于当前量表"}})
			}
			score, err := itemScore(item, answer.Value)
			if err != nil {
				return apperr.New(422, "VALIDATION_FAILED", err.Error())
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO app.assessment_answer (tenant_id, session_id, item_id, raw_value, score)
				VALUES ($1, $2, $3, $4, $5)
				ON CONFLICT (session_id, item_id) DO UPDATE
				SET raw_value = EXCLUDED.raw_value, score = EXCLUDED.score, answered_at = now()`,
				tenantID, sessionID, answer.ItemID, []byte(answer.Value), score); err != nil {
				return err
			}
			out.Saved++
		}
		if _, err := tx.Exec(ctx, `UPDATE app.assessment_session SET updated_at = now() WHERE id = $1 AND tenant_id = $2`, sessionID, tenantID); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM app.assessment_answer WHERE session_id = $1`, sessionID).Scan(&out.Answered); err != nil {
			return err
		}
		out.Total = len(items)
		return nil
	})
	return out, err
}

// Submit scores the session and creates an alert for orange/red results.
func (s *Service) Submit(ctx context.Context, tenantID, studentID, sessionID string, in SubmitInput) (SubmitResult, error) {
	if tenantID == "" || studentID == "" {
		return SubmitResult{}, apperr.Forbidden("缺少学生会话上下文")
	}
	var out SubmitResult
	err := s.store.WithTenant(ctx, tenantID, "self", func(tx pgx.Tx) error {
		var status, taskID, instrumentID, schoolID string
		var startedAt time.Time
		err := tx.QueryRow(ctx, `
			SELECT s.status::text, s.started_at, s.task_id::text, t.instrument_id::text, t.school_id::text
			FROM app.assessment_session s JOIN app.assessment_task t ON t.id = s.task_id
			WHERE s.id = $2 AND s.tenant_id = $1 AND s.student_id = $3
			FOR UPDATE OF s`, tenantID, sessionID, studentID).
			Scan(&status, &startedAt, &taskID, &instrumentID, &schoolID)
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.NotFound("作答会话不存在")
		}
		if err != nil {
			return err
		}
		if status == "scored" {
			result, err := loadResult(ctx, tx, tenantID, studentID, sessionID)
			if err != nil {
				return err
			}
			out = SubmitResult{
				SessionID: sessionID, Status: "scored", ResultID: result.resultID,
				TotalScore: result.TotalScore, RiskLevel: result.RiskLevel, ScoredAt: result.ScoredAt,
				AlertID: result.AlertID, AlertLevel: result.AlertLevel,
				EstimatedReady: result.ScoredAt,
			}
			return nil
		}
		if status != "in_progress" {
			return apperr.New(409, "ASSESSMENT_ALREADY_SUBMITTED", "测评已提交，请查看结果")
		}

		var rule ScoringRule
		var ruleRaw []byte
		if err := tx.QueryRow(ctx, `SELECT scoring_rule FROM app.instrument WHERE id = $1`, instrumentID).Scan(&ruleRaw); err != nil {
			return err
		}
		if len(ruleRaw) > 0 {
			if err := json.Unmarshal(ruleRaw, &rule); err != nil {
				return fmt.Errorf("parse scoring_rule: %w", err)
			}
		}
		items, err := loadItems(ctx, tx, instrumentID)
		if err != nil {
			return err
		}
		answers := map[string]json.RawMessage{}
		rows, err := tx.Query(ctx, `SELECT item_id::text, raw_value FROM app.assessment_answer WHERE session_id = $1`, sessionID)
		if err != nil {
			return err
		}
		for rows.Next() {
			var itemID string
			var raw []byte
			if err := rows.Scan(&itemID, &raw); err != nil {
				rows.Close()
				return err
			}
			answers[itemID] = append(json.RawMessage(nil), raw...)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}

		missing := make([]string, 0)
		for _, item := range items {
			if _, ok := answers[item.ID]; !ok {
				missing = append(missing, item.ID)
			}
		}
		if len(missing) > 0 {
			return apperr.New(422, "VALIDATION_FAILED", "还有题目未作答").
				WithData(map[string]any{"missing_item_ids": missing})
		}

		submittedAt := in.SubmittedAt
		if submittedAt.IsZero() {
			submittedAt = time.Now()
		}
		duration := in.DurationSeconds
		if duration <= 0 {
			duration = int(submittedAt.Sub(startedAt).Seconds())
		}
		outcome, err := Score(items, rule, answers, duration)
		if err != nil {
			return apperr.New(422, "VALIDATION_FAILED", err.Error())
		}

		dims, _ := json.Marshal(outcome.Dimensions)
		validity, _ := json.Marshal(outcome.Validity)
		var resultID string
		var scoredAt time.Time
		err = tx.QueryRow(ctx, `
			INSERT INTO app.assessment_result
			  (tenant_id, session_id, instrument_id, total_score, dimension_scores, risk_level, validity, scoring_version)
			VALUES ($1, $2, $3, $4, $5, $6, $7, 'sum-v1')
			ON CONFLICT (session_id) DO NOTHING
			RETURNING id::text, scored_at`,
			tenantID, sessionID, instrumentID, outcome.Total, dims, outcome.RiskLevel, validity).
			Scan(&resultID, &scoredAt)
		if errors.Is(err, pgx.ErrNoRows) {
			result, err := loadResult(ctx, tx, tenantID, studentID, sessionID)
			if err != nil {
				return err
			}
			out = SubmitResult{
				SessionID: sessionID, Status: "scored", ResultID: result.resultID,
				TotalScore: result.TotalScore, RiskLevel: result.RiskLevel, ScoredAt: result.ScoredAt,
				AlertID: result.AlertID, AlertLevel: result.AlertLevel, EstimatedReady: result.ScoredAt,
			}
			return nil
		}
		if err != nil {
			return err
		}

		if _, err := tx.Exec(ctx, `
			UPDATE app.assessment_session
			SET status = 'scored', submitted_at = $3, duration_seconds = $4, updated_at = now(), version = version + 1
			WHERE id = $1 AND tenant_id = $2`, sessionID, tenantID, submittedAt, duration); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE app.assessment_task_target SET status = 'submitted', submitted_at = $3
			WHERE task_id = $1 AND student_id = $2`, taskID, studentID, submittedAt); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO app.student_profile (tenant_id, student_id, risk_level, risk_updated_at, last_assessment_at)
			VALUES ($1, $2, $3, now(), now())
			ON CONFLICT (student_id) DO UPDATE SET
			  risk_level = CASE
			    WHEN app.student_profile.risk_level = 'red' OR EXCLUDED.risk_level = 'red' THEN 'red'::app.risk_level
			    WHEN app.student_profile.risk_level = 'orange' OR EXCLUDED.risk_level = 'orange' THEN 'orange'::app.risk_level
			    WHEN app.student_profile.risk_level = 'yellow' OR EXCLUDED.risk_level = 'yellow' THEN 'yellow'::app.risk_level
			    ELSE 'green'::app.risk_level END,
			  risk_updated_at = now(), last_assessment_at = now(), updated_at = now()`,
			tenantID, studentID, outcome.RiskLevel); err != nil {
			return err
		}

		alertID, alertLevel, err := ensureAlert(ctx, tx, tenantID, schoolID, studentID, taskID, instrumentID, outcome, submittedAt)
		if err != nil {
			return err
		}
		out = SubmitResult{
			SessionID: sessionID, Status: "scored", ResultID: resultID,
			TotalScore: outcome.Total, RiskLevel: outcome.RiskLevel, ScoredAt: scoredAt,
			AlertID: alertID, AlertLevel: alertLevel, EstimatedReady: scoredAt,
		}
		return nil
	})
	return out, err
}

// Result returns the scored result for a session.
func (s *Service) Result(ctx context.Context, tenantID, studentID, sessionID string) (Result, error) {
	if tenantID == "" || studentID == "" {
		return Result{}, apperr.Forbidden("缺少学生会话上下文")
	}
	var out Result
	err := s.store.WithTenant(ctx, tenantID, "self", func(tx pgx.Tx) error {
		loaded, err := loadResult(ctx, tx, tenantID, studentID, sessionID)
		if err != nil {
			return err
		}
		out = Result{
			SessionID: sessionID, Status: "scored", TotalScore: loaded.TotalScore,
			DimensionScores: loaded.DimensionScores, RiskLevel: loaded.RiskLevel,
			Validity: loaded.Validity, ScoredAt: loaded.ScoredAt,
			AlertID: loaded.AlertID, AlertLevel: loaded.AlertLevel,
		}
		return nil
	})
	return out, err
}

type loadedResult struct {
	resultID        string
	TotalScore      float64
	DimensionScores map[string]float64
	RiskLevel       string
	Validity        map[string]any
	ScoredAt        time.Time
	AlertID         *string
	AlertLevel      *string
}

func loadResult(ctx context.Context, tx pgx.Tx, tenantID, studentID, sessionID string) (loadedResult, error) {
	var out loadedResult
	var dims, validity []byte
	err := tx.QueryRow(ctx, `
		SELECT r.id::text, coalesce(r.total_score, 0), r.dimension_scores, r.risk_level::text,
		       r.validity, r.scored_at
		FROM app.assessment_result r
		JOIN app.assessment_session s ON s.id = r.session_id
		WHERE r.session_id = $2 AND r.tenant_id = $1 AND s.student_id = $3`,
		tenantID, sessionID, studentID).
		Scan(&out.resultID, &out.TotalScore, &dims, &out.RiskLevel, &validity, &out.ScoredAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, apperr.NotFound("测评结果尚未生成")
	}
	if err != nil {
		return out, err
	}
	_ = json.Unmarshal(dims, &out.DimensionScores)
	if out.DimensionScores == nil {
		out.DimensionScores = map[string]float64{}
	}
	_ = json.Unmarshal(validity, &out.Validity)
	if out.Validity == nil {
		out.Validity = map[string]any{}
	}
	var alertID, alertLevel string
	err = tx.QueryRow(ctx, `
		SELECT a.id::text, a.level::text FROM app.alert a
		JOIN app.assessment_session s ON s.id = $3
		WHERE a.tenant_id = $1 AND a.student_id = $2 AND a.source = 'assessment'
		  AND a.dedup_key = 'assessment:' || s.task_id::text || ':' || s.student_id::text
		ORDER BY a.created_at DESC LIMIT 1`, tenantID, studentID, sessionID).Scan(&alertID, &alertLevel)
	if err == nil {
		out.AlertID, out.AlertLevel = &alertID, &alertLevel
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return out, err
	}
	return out, nil
}

func loadTask(ctx context.Context, tx pgx.Tx, tenantID, studentID, taskID string) (TaskSummary, error) {
	var task TaskSummary
	err := tx.QueryRow(ctx, `
		SELECT t.id::text, t.title, t.status::text, t.start_at, t.end_at,
		       coalesce(t.scope->>'class_name', ''),
		       i.id::text, i.code, i.name, i.version, i.item_count,
		       tt.status::text, tt.submitted_at
		FROM app.assessment_task t
		JOIN app.instrument i ON i.id = t.instrument_id
		JOIN app.assessment_task_target tt ON tt.task_id = t.id AND tt.student_id = $3
		WHERE t.id = $2 AND t.tenant_id = $1`,
		tenantID, taskID, studentID).
		Scan(&task.ID, &task.Title, &task.Status, &task.StartAt, &task.EndAt, &task.ClassName,
			&task.Instrument.ID, &task.Instrument.Code, &task.Instrument.Name,
			&task.Instrument.Version, &task.Instrument.ItemCount,
			&task.Progress.Status, &task.Progress.SubmittedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return task, apperr.NotFound("测评任务不存在或未下发")
	}
	return task, err
}

func loadItems(ctx context.Context, tx pgx.Tx, instrumentID string) ([]Item, error) {
	rows, err := tx.Query(ctx, `
		SELECT id::text, seq, dimension, stem, options, reverse_scored, weight
		FROM app.instrument_item WHERE instrument_id = $1 ORDER BY seq`, instrumentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Item, 0, 16)
	for rows.Next() {
		var item Item
		var options []byte
		if err := rows.Scan(&item.ID, &item.Seq, &item.Dimension, &item.Stem, &options, &item.ReverseScored, &item.Weight); err != nil {
			return nil, err
		}
		if len(options) > 0 {
			if err := json.Unmarshal(options, &item.Options); err != nil {
				return nil, fmt.Errorf("parse options of item %s: %w", item.ID, err)
			}
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func ensureAlert(ctx context.Context, tx pgx.Tx, tenantID, schoolID, studentID, taskID, instrumentID string, outcome ScoreOutcome, detectedAt time.Time) (*string, *string, error) {
	level := outcome.RiskLevel
	if level != "orange" && level != "red" {
		return nil, nil, nil
	}
	dedupKey := "assessment:" + taskID + ":" + studentID
	sla := detectedAt.Add(30 * time.Minute)
	if level == "red" {
		sla = detectedAt.Add(5 * time.Minute)
	}
	reasons, _ := json.Marshal([]map[string]any{{
		"code": "assessment_risk", "level": level, "total_score": outcome.Total,
		"instrument_id": instrumentID, "band": outcome.Band,
	}})

	var alertID, alertLevel string
	err := tx.QueryRow(ctx, `
		INSERT INTO app.alert
		  (tenant_id, school_id, student_id, source, rule_id, level, status, score, reasons, first_detected_at, sla_due_at, dedup_key)
		VALUES ($1, $2, $3, 'assessment',
		        (SELECT id FROM app.alert_rule WHERE tenant_id IS NULL AND code = 'default_assessment_red' LIMIT 1),
		        $4, 'pending_review', $5, $6, $7, $8, $9)
		ON CONFLICT DO NOTHING
		RETURNING id::text, level::text`,
		tenantID, schoolID, studentID, level, outcome.Total, reasons, detectedAt, sla, dedupKey).
		Scan(&alertID, &alertLevel)
	if errors.Is(err, pgx.ErrNoRows) {
		err = tx.QueryRow(ctx, `
			SELECT id::text, level::text FROM app.alert
			WHERE tenant_id = $1 AND dedup_key = $2 AND status IN ('pending_review', 'confirmed', 'escalated')
			ORDER BY created_at DESC LIMIT 1`, tenantID, dedupKey).Scan(&alertID, &alertLevel)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil, nil
		}
		if err != nil {
			return nil, nil, err
		}
		return &alertID, &alertLevel, nil
	}
	if err != nil {
		return nil, nil, err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO app.alert_event (tenant_id, alert_id, from_status, to_status, action, note)
		VALUES ($1, $2, NULL, 'pending_review', 'created', '测评结果触发预警')`, tenantID, alertID); err != nil {
		return nil, nil, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO app.student_event (tenant_id, student_id, event_type, ref_type, ref_id, occurred_at, visible_roles, summary)
		VALUES ($1, $2, 'assessment_alert', 'alert', $3, $4, $5, '测评结果触发预警')`,
		tenantID, studentID, alertID, detectedAt, []string{"psy_teacher", "school_leader", "head_teacher"}); err != nil {
		return nil, nil, err
	}
	payload, _ := json.Marshal(map[string]any{
		"alert_id": alertID, "student_id": studentID, "level": alertLevel, "source": "assessment",
	})
	if _, err := tx.Exec(ctx, `
		INSERT INTO app.outbox_event (tenant_id, event_type, aggregate_type, aggregate_id, payload)
		VALUES ($1, 'alert.created', 'alert', $2, $3)`, tenantID, alertID, payload); err != nil {
		return nil, nil, err
	}
	return &alertID, &alertLevel, nil
}
