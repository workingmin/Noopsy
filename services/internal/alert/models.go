package alert

import (
	"encoding/json"
	"time"
)

// Caller is the staff context used for scoping and audit.
type Caller struct {
	UserID       string
	Role         string
	Terminal     string
	TenantID     string
	SchoolID     string
	Scope        string
	OrgIDs       []string
	TraceID      string
	AccessReason string
}

// Summary is one row of the staff alert queue.
type Summary struct {
	ID          string    `json:"id"`
	StudentID   string    `json:"student_id"`
	StudentName string    `json:"student_name"`
	ClassName   string    `json:"class_name"`
	Source      string    `json:"source"`
	Level       string    `json:"level"`
	Status      string    `json:"status"`
	Score       *float64  `json:"score"`
	SLADueAt    time.Time `json:"sla_due_at"`
	CreatedAt   time.Time `json:"created_at"`
	Version     int       `json:"version"`
	CaseID      *string   `json:"case_id"`
	Overdue     bool      `json:"overdue"`
}

// Event is one alert timeline entry.
type Event struct {
	ID        string    `json:"id"`
	Action    string    `json:"action"`
	From      *string   `json:"from_status"`
	To        string    `json:"to_status"`
	Note      string    `json:"note,omitempty"`
	ActorName *string   `json:"actor_name"`
	CreatedAt time.Time `json:"created_at"`
}

// CaseSummary is the linked case header.
type CaseSummary struct {
	ID        string  `json:"id"`
	Status    string  `json:"status"`
	Level     string  `json:"level"`
	OwnerName *string `json:"owner_name"`
	Version   int     `json:"version"`
}

// Detail is the alert detail with reasons and timeline.
type Detail struct {
	Summary
	Reasons []map[string]any `json:"reasons"`
	Events  []Event          `json:"events"`
	Case    *CaseSummary     `json:"case"`
}

// Page is the list envelope.
type Page struct {
	Items      []Summary `json:"items"`
	NextCursor *string   `json:"next_cursor"`
	HasMore    bool      `json:"has_more"`
	Limit      int       `json:"limit"`
}

// ReviewInput is the review decision.
type ReviewInput struct {
	Decision    string   `json:"decision"`
	Disposition string   `json:"disposition"`
	Reason      string   `json:"reason"`
	Evidence    []string `json:"evidence_refs"`
	AssigneeID  string   `json:"assignee_id"`
}

// ReviewResult is returned after a review.
type ReviewResult struct {
	AlertID string   `json:"alert_id"`
	Status  string   `json:"status"`
	Version int      `json:"version"`
	CaseID  *string  `json:"case_id"`
	Actions []string `json:"allowed_actions"`
}

// Case is a case list row.
type Case struct {
	ID          string    `json:"id"`
	StudentID   string    `json:"student_id"`
	StudentName string    `json:"student_name"`
	ClassName   string    `json:"class_name"`
	Level       string    `json:"level"`
	Status      string    `json:"status"`
	OwnerName   *string   `json:"owner_name"`
	OpenedAt    time.Time `json:"opened_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Version     int       `json:"version"`
	AlertID     string    `json:"alert_id"`
}

// CaseAction is one case ledger entry.
type CaseAction struct {
	ID         string    `json:"id"`
	ActionType string    `json:"action_type"`
	OccurredAt time.Time `json:"occurred_at"`
	Visibility string    `json:"visibility"`
}

// CaseDetail adds the action ledger.
type CaseDetail struct {
	Case
	Actions []CaseAction `json:"actions"`
}

// CasePage is the cursor-paginated case list envelope.
type CasePage struct {
	Items      []Case  `json:"items"`
	NextCursor *string `json:"next_cursor"`
	HasMore    bool    `json:"has_more"`
	Limit      int     `json:"limit"`
}

// TransitionInput is a case state change.
type TransitionInput struct {
	Action   string `json:"action"`
	ToStatus string `json:"to_status"`
	Reason   string `json:"reason"`
}

// TransitionResult is returned after a transition.
type TransitionResult struct {
	CaseID  string   `json:"case_id"`
	Status  string   `json:"status"`
	Version int      `json:"version"`
	Actions []string `json:"allowed_actions"`
}

// Cursor is the opaque keyset cursor payload.
type Cursor struct {
	CreatedAt time.Time `json:"t"`
	ID        string    `json:"id"`
}

// UnmarshalReasons decodes jsonb into a generic list.
func UnmarshalReasons(raw []byte) []map[string]any {
	var out []map[string]any
	_ = json.Unmarshal(raw, &out)
	if out == nil {
		out = []map[string]any{}
	}
	return out
}
