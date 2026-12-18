package assessment

import (
	"encoding/json"
	"time"
)

// Option is one answer choice of an item.
type Option struct {
	Value float64 `json:"value"`
	Label string  `json:"label"`
}

// Item is one instrument question.
type Item struct {
	ID            string   `json:"id"`
	Seq           int      `json:"seq"`
	Dimension     string   `json:"dimension"`
	Stem          string   `json:"stem"`
	Options       []Option `json:"options"`
	ReverseScored bool     `json:"reverse_scored"`
	Weight        float64  `json:"weight"`
}

// Band maps a score range to a risk level.
type Band struct {
	Min   float64 `json:"min"`
	Max   float64 `json:"max"`
	Level string  `json:"level"`
}

// ValidityRule configures answer-quality checks.
type ValidityRule struct {
	MinDurationSeconds float64 `json:"min_duration_seconds"`
	MaxIdenticalRatio  float64 `json:"max_identical_ratio"`
}

// ScoringRule is stored in instrument.scoring_rule.
type ScoringRule struct {
	Method   string       `json:"method"`
	Bands    []Band       `json:"bands"`
	Validity ValidityRule `json:"validity"`
}

// InstrumentSummary is the header shown before answering.
type InstrumentSummary struct {
	ID        string `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Version   string `json:"version"`
	ItemCount int    `json:"item_count"`
}

// TaskProgress is the student's state on one task.
type TaskProgress struct {
	Status      string     `json:"status"`
	SubmittedAt *time.Time `json:"submitted_at"`
}

// TaskSummary is one row of the student task list.
type TaskSummary struct {
	ID         string            `json:"id"`
	Title      string            `json:"title"`
	Status     string            `json:"status"`
	StartAt    time.Time         `json:"start_at"`
	EndAt      time.Time         `json:"end_at"`
	ClassName  string            `json:"class_name,omitempty"`
	Instrument InstrumentSummary `json:"instrument"`
	Progress   TaskProgress      `json:"progress"`
}

// TaskDetail adds the item list to a task.
type TaskDetail struct {
	TaskSummary
	Items []Item `json:"items"`
}

// SessionSummary is returned when starting or fetching a session.
type SessionSummary struct {
	ID              string            `json:"id"`
	TaskID          string            `json:"task_id"`
	TaskTitle       string            `json:"task_title"`
	Status          string            `json:"status"`
	StartedAt       time.Time         `json:"started_at"`
	SubmittedAt     *time.Time        `json:"submitted_at"`
	DurationSeconds *int              `json:"duration_seconds"`
	Instrument      InstrumentSummary `json:"instrument"`
}

// SessionDetail adds answers and progress.
type SessionDetail struct {
	SessionSummary
	Items    []Item                     `json:"items"`
	Answers  map[string]json.RawMessage `json:"answers"`
	Answered int                        `json:"answered"`
	Total    int                        `json:"total"`
}

// AnswerInput is one answer in a batch save.
type AnswerInput struct {
	ItemID string          `json:"item_id"`
	Value  json.RawMessage `json:"value"`
}

// SaveResult reports how many answers were accepted.
type SaveResult struct {
	Saved     int `json:"saved"`
	Answered  int `json:"answered"`
	Total     int `json:"total"`
	ClientSeq int `json:"client_seq"`
}

// SubmitInput carries the submission metadata.
type SubmitInput struct {
	SubmittedAt     time.Time `json:"submitted_at"`
	DurationSeconds int       `json:"duration_seconds"`
	ClientSeq       int       `json:"client_seq"`
}

// SubmitResult is returned after synchronous scoring.
type SubmitResult struct {
	SessionID      string    `json:"session_id"`
	Status         string    `json:"status"`
	ResultID       string    `json:"result_id"`
	TotalScore     float64   `json:"total_score"`
	RiskLevel      string    `json:"risk_level"`
	ScoredAt       time.Time `json:"scored_at"`
	AlertID        *string   `json:"alert_id"`
	AlertLevel     *string   `json:"alert_level"`
	EstimatedReady time.Time `json:"estimated_ready_at"`
}

// Result is the student-facing scoring result.
type Result struct {
	SessionID       string             `json:"session_id"`
	Status          string             `json:"status"`
	TotalScore      float64            `json:"total_score"`
	DimensionScores map[string]float64 `json:"dimension_scores"`
	RiskLevel       string             `json:"risk_level"`
	Validity        map[string]any     `json:"validity"`
	ScoredAt        time.Time          `json:"scored_at"`
	AlertID         *string            `json:"alert_id"`
	AlertLevel      *string            `json:"alert_level"`
}
