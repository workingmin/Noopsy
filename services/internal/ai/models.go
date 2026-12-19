// Package ai implements AI conversation supporting capabilities such as video sessions.
package ai

import (
	"encoding/json"
	"time"
)

// ClientInfo describes the student client starting a video session.
type ClientInfo struct {
	Platform    string `json:"platform"`
	AppVersion  string `json:"app_version"`
	DeviceClass string `json:"device_class"`
}

// CreateInput carries the request for a new video session.
type CreateInput struct {
	ConversationID string
	CaptureMode    string
	ConsentID      string
	Client         ClientInfo
}

// CapturePolicy tells the client what to collect and how often to upload.
type CapturePolicy struct {
	Mode              string `json:"mode"`
	FPS               int    `json:"fps"`
	UploadIntervalSec int    `json:"upload_interval_sec"`
	RawUpload         bool   `json:"raw_upload"`
}

// CreateResult is returned when a video session starts.
type CreateResult struct {
	VideoSessionID string          `json:"video_session_id"`
	ConversationID string          `json:"conversation_id"`
	RenderMode     string          `json:"render_mode"`
	Status         string          `json:"status"`
	Avatar         json.RawMessage `json:"avatar"`
	Capture        CapturePolicy   `json:"capture"`
	ICE            any             `json:"ice"`
}

// Session is one video session row.
type Session struct {
	ID              string          `json:"id"`
	ConversationID  string          `json:"conversation_id"`
	Status          string          `json:"status"`
	RenderMode      string          `json:"render_mode"`
	CaptureMode     string          `json:"capture_mode"`
	ConsentID       string          `json:"consent_id,omitempty"`
	ClientPlatform  string          `json:"client_platform,omitempty"`
	StartedAt       time.Time       `json:"started_at"`
	EndedAt         *time.Time      `json:"ended_at"`
	DurationSeconds *int            `json:"duration_seconds"`
	AnalysisStatus  string          `json:"analysis_status"`
	Quality         json.RawMessage `json:"quality"`
	Clips           []ClipSummary   `json:"clips,omitempty"`
}

// ClipInput carries an authorized short-clip upload request.
type ClipInput struct {
	ConsentID       string
	Purpose         string
	DurationSeconds int
	ContentType     string
}

// ClipIssued is returned when a short upload capability is issued.
type ClipIssued struct {
	ClipID          string            `json:"clip_id"`
	VideoSessionID  string            `json:"video_session_id"`
	Purpose         string            `json:"purpose"`
	Status          string            `json:"status"`
	ObjectKey       string            `json:"object_key"`
	UploadURL       string            `json:"upload_url"`
	UploadHeaders   map[string]string `json:"upload_headers"`
	UploadExpiresAt time.Time         `json:"upload_expires_at"`
	RetentionUntil  time.Time         `json:"retention_until"`
}

// ClipCompletionInput registers an uploaded object's integrity metadata.
type ClipCompletionInput struct {
	ByteSize int64
	SHA256   string
}

// ClipCompleted is returned after an upload is registered.
type ClipCompleted struct {
	ClipID         string    `json:"clip_id"`
	VideoSessionID string    `json:"video_session_id"`
	Status         string    `json:"status"`
	ByteSize       int64     `json:"byte_size"`
	SHA256         string    `json:"sha256"`
	UploadedAt     time.Time `json:"uploaded_at"`
	RetentionUntil time.Time `json:"retention_until"`
}

// ClipSummary is clip metadata shown with a session or review.
type ClipSummary struct {
	ID              string     `json:"id"`
	Purpose         string     `json:"purpose"`
	Status          string     `json:"status"`
	DurationSeconds int        `json:"duration_seconds"`
	ByteSize        *int64     `json:"byte_size,omitempty"`
	SHA256          string     `json:"sha256,omitempty"`
	RetentionUntil  time.Time  `json:"retention_until"`
	UploadedAt      *time.Time `json:"uploaded_at,omitempty"`
	ScannedAt       *time.Time `json:"scanned_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
}

// SignalInput is one windowed derived feature from the client.
type SignalInput struct {
	Channel    string    `json:"channel"`
	Feature    string    `json:"feature"`
	WindowFrom time.Time `json:"window_start"`
	WindowTo   time.Time `json:"window_end"`
	Value      *float64  `json:"value"`
	Confidence *float64  `json:"confidence"`
	Quality    *float64  `json:"quality"`
}

// SignalBatch is a batch of derived features.
type SignalBatch struct {
	BatchID      string
	Signals      []SignalInput
	ModelName    string
	ModelVersion string
}

// SignalResult reports how many signals were accepted.
type SignalResult struct {
	VideoSessionID string `json:"video_session_id"`
	BatchID        string `json:"batch_id,omitempty"`
	Accepted       int    `json:"accepted"`
	Duplicates     int    `json:"duplicates"`
}

// ClosureResult is returned when a session ends.
type ClosureResult struct {
	VideoSessionID  string    `json:"video_session_id"`
	Status          string    `json:"status"`
	EndedAt         time.Time `json:"ended_at"`
	DurationSeconds int       `json:"duration_seconds"`
	SignalCount     int       `json:"signal_count"`
	SignalCoverage  float64   `json:"signal_coverage"`
	QualityAvg      *float64  `json:"quality_avg"`
	AnalysisStatus  string    `json:"analysis_status"`
	SummaryURL      string    `json:"summary_url"`
}

// Summary is a non-diagnostic aggregation of session signals.
type Summary struct {
	VideoSessionID  string             `json:"video_session_id"`
	Status          string             `json:"status"`
	AnalysisStatus  string             `json:"analysis_status"`
	Analysis        *SessionAnalysis   `json:"analysis,omitempty"`
	DurationSeconds int                `json:"duration_seconds"`
	SignalCount     int                `json:"signal_count"`
	ChannelCounts   map[string]int     `json:"channel_counts"`
	FeatureAverages map[string]float64 `json:"feature_averages"`
	QualityAvg      *float64           `json:"quality_avg"`
	Observations    []string           `json:"observations"`
	Disclaimer      string             `json:"disclaimer"`
	GeneratedAt     time.Time          `json:"generated_at"`
}

// SessionAnalysis is the stored multimodal analysis for an ended session.
type SessionAnalysis struct {
	Model        string            `json:"model,omitempty"`
	ModelVersion string            `json:"model_version,omitempty"`
	Confidence   *float64          `json:"confidence,omitempty"`
	Labels       map[string]string `json:"labels,omitempty"`
	Observations []string          `json:"observations,omitempty"`
	Disclaimer   string            `json:"disclaimer,omitempty"`
	CompletedAt  *time.Time        `json:"completed_at,omitempty"`
}

// ReadCaller is an authorized staff or counselor context for video review.
type ReadCaller struct {
	UserID       string
	Role         string
	Terminal     string
	TenantID     string
	Scope        string
	OrgIDs       []string
	TraceID      string
	AccessReason string
}

// StaffSession is one video session visible to a staff member.
type StaffSession struct {
	ID              string          `json:"id"`
	Status          string          `json:"status"`
	RenderMode      string          `json:"render_mode"`
	CaptureMode     string          `json:"capture_mode"`
	StartedAt       time.Time       `json:"started_at"`
	EndedAt         *time.Time      `json:"ended_at"`
	DurationSeconds *int            `json:"duration_seconds"`
	AnalysisStatus  string          `json:"analysis_status"`
	SignalCount     int             `json:"signal_count"`
	Quality         json.RawMessage `json:"quality"`
}

// StaffSessionPage is a cursor page of a student's video sessions.
type StaffSessionPage struct {
	Items      []StaffSession `json:"items"`
	NextCursor string         `json:"next_cursor,omitempty"`
}

// SignalRow is one aggregated on-device feature window.
type SignalRow struct {
	Channel      string    `json:"channel"`
	Feature      string    `json:"feature"`
	WindowStart  time.Time `json:"window_start"`
	WindowEnd    time.Time `json:"window_end"`
	Value        *float64  `json:"value"`
	Confidence   *float64  `json:"confidence"`
	Quality      *float64  `json:"quality"`
	ModelName    string    `json:"model_name,omitempty"`
	ModelVersion string    `json:"model_version,omitempty"`
	OnDevice     bool      `json:"on_device"`
}

// SignalReview is the audited staff/counselor view of a video session.
type SignalReview struct {
	VideoSessionID   string             `json:"video_session_id"`
	StudentID        string             `json:"student_id"`
	StudentName      string             `json:"student_name"`
	ClassName        string             `json:"class_name"`
	Status           string             `json:"status"`
	RenderMode       string             `json:"render_mode"`
	CaptureMode      string             `json:"capture_mode"`
	AnalysisStatus   string             `json:"analysis_status"`
	StartedAt        time.Time          `json:"started_at"`
	EndedAt          *time.Time         `json:"ended_at"`
	DurationSeconds  int                `json:"duration_seconds"`
	Quality          json.RawMessage    `json:"quality"`
	ChannelCounts    map[string]int     `json:"channel_counts"`
	FeatureAverages  map[string]float64 `json:"feature_averages"`
	QualityAvg       *float64           `json:"quality_avg"`
	Signals          []SignalRow        `json:"signals"`
	SignalsTruncated bool               `json:"signals_truncated"`
	Clips            []ClipSummary      `json:"clips,omitempty"`
	Observations     []string           `json:"observations"`
	Disclaimer       string             `json:"disclaimer"`
	GeneratedAt      time.Time          `json:"generated_at"`
}
