package api

import (
	"net/http"
	"time"

	"github.com/workingmin/noopsy/services/internal/assessment"
	"github.com/workingmin/noopsy/services/internal/identity"
	"github.com/workingmin/noopsy/services/internal/platform/authn"
	"github.com/workingmin/noopsy/services/internal/platform/httpx"
)

type classCodeSessionRequest struct {
	SchoolCode        string `json:"school_code"`
	ClassCode         string `json:"class_code"`
	StudentName       string `json:"student_name"`
	DeviceFingerprint string `json:"device_fingerprint"`
	TaskID            string `json:"task_id"`
}

func (d Deps) classCodeSession(w http.ResponseWriter, r *http.Request) {
	if !d.requireStore(w, r) {
		return
	}
	var req classCodeSessionRequest
	if !httpx.DecodeJSON(w, r, &req, d.Config.MaxBodyBytes) {
		return
	}
	resolved, err := identity.New(d.Store).ResolveClassCode(r.Context(), identity.ClassCodeInput{
		SchoolCode: req.SchoolCode, ClassCode: req.ClassCode, StudentName: req.StudentName, TaskID: req.TaskID,
	})
	if err != nil {
		d.writeError(w, r, err)
		return
	}

	subject := resolved.StudentUserID
	if subject == "" {
		subject = resolved.StudentID
	}
	claims := authn.Claims{
		Subject:   subject,
		StudentID: resolved.StudentID,
		Audience:  "s1",
		TenantID:  resolved.TenantID,
		OrgIDs:    []string{resolved.OrgUnitID},
		Role:      "student",
		Scope:     "self",
		AMR:       []string{"class_code"},
		Name:      resolved.DisplayName,
	}
	token, issued, err := d.Signer.Issue(claims)
	if err != nil {
		d.writeError(w, r, err)
		return
	}
	d.Auth.SetSessionCookie(w, "s1", token, issued.Expires())
	httpx.Write(w, r, http.StatusOK, map[string]any{
		"session_token": token,
		"expires_at":    issued.Expires().In(cst).Format(time.RFC3339),
		"student": map[string]any{
			"id":           resolved.StudentID,
			"display_name": resolved.DisplayName,
			"class_name":   resolved.ClassName,
		},
		"task": map[string]any{
			"id":       resolved.TaskID,
			"status":   resolved.TaskStatus,
			"deadline": resolved.TaskEndAt.In(cst).Format(time.RFC3339),
		},
	})
}

func (d Deps) studentAssessmentTasks(w http.ResponseWriter, r *http.Request) {
	if !d.requireStore(w, r) {
		return
	}
	tenantID, studentID, ok := d.studentContext(w, r)
	if !ok {
		return
	}
	tasks, err := assessment.New(d.Store).ListTasks(r.Context(), tenantID, studentID)
	if err != nil {
		d.writeError(w, r, err)
		return
	}
	httpx.Write(w, r, http.StatusOK, map[string]any{"items": tasks})
}

func (d Deps) studentAssessmentTask(w http.ResponseWriter, r *http.Request) {
	if !d.requireStore(w, r) {
		return
	}
	tenantID, studentID, ok := d.studentContext(w, r)
	if !ok {
		return
	}
	task, err := assessment.New(d.Store).GetTask(r.Context(), tenantID, studentID, r.PathValue("taskId"))
	if err != nil {
		d.writeError(w, r, err)
		return
	}
	httpx.Write(w, r, http.StatusOK, task)
}

func (d Deps) studentStartAssessmentSession(w http.ResponseWriter, r *http.Request) {
	if !d.requireStore(w, r) {
		return
	}
	tenantID, studentID, ok := d.studentContext(w, r)
	if !ok {
		return
	}
	session, err := assessment.New(d.Store).StartSession(r.Context(), tenantID, studentID, r.PathValue("taskId"))
	if err != nil {
		d.writeError(w, r, err)
		return
	}
	httpx.Write(w, r, http.StatusCreated, session)
}

func (d Deps) studentAssessmentSession(w http.ResponseWriter, r *http.Request) {
	if !d.requireStore(w, r) {
		return
	}
	tenantID, studentID, ok := d.studentContext(w, r)
	if !ok {
		return
	}
	session, err := assessment.New(d.Store).GetSession(r.Context(), tenantID, studentID, r.PathValue("sessionId"))
	if err != nil {
		d.writeError(w, r, err)
		return
	}
	httpx.Write(w, r, http.StatusOK, session)
}

type answerBatchRequest struct {
	Answers   []assessment.AnswerInput `json:"answers"`
	ClientSeq int                      `json:"client_seq"`
}

func (d Deps) studentSaveAnswers(w http.ResponseWriter, r *http.Request) {
	if !d.requireStore(w, r) {
		return
	}
	tenantID, studentID, ok := d.studentContext(w, r)
	if !ok {
		return
	}
	var req answerBatchRequest
	if !httpx.DecodeJSON(w, r, &req, d.Config.MaxBodyBytes) {
		return
	}
	result, err := assessment.New(d.Store).SaveAnswers(r.Context(), tenantID, studentID, r.PathValue("sessionId"), req.Answers, req.ClientSeq)
	if err != nil {
		d.writeError(w, r, err)
		return
	}
	httpx.Write(w, r, http.StatusOK, map[string]any{
		"saved": result.Saved, "answered": result.Answered, "total": result.Total,
		"client_seq": result.ClientSeq, "saved_at": time.Now().In(cst).Format(time.RFC3339),
	})
}

func (d Deps) studentSubmitAssessment(w http.ResponseWriter, r *http.Request) {
	if !d.requireStore(w, r) {
		return
	}
	if !requireIdempotencyKey(w, r) {
		return
	}
	tenantID, studentID, ok := d.studentContext(w, r)
	if !ok {
		return
	}
	var req assessment.SubmitInput
	if !httpx.DecodeJSON(w, r, &req, d.Config.MaxBodyBytes) {
		return
	}
	if req.DurationSeconds < 0 {
		httpx.WriteValidation(w, r, []httpx.FieldError{{Field: "duration_seconds", Code: "range", Message: "作答时长不能为负数"}})
		return
	}
	result, err := assessment.New(d.Store).Submit(r.Context(), tenantID, studentID, r.PathValue("sessionId"), req)
	if err != nil {
		d.writeError(w, r, err)
		return
	}
	httpx.Write(w, r, http.StatusAccepted, map[string]any{
		"session_id":         result.SessionID,
		"status":             result.Status,
		"result_id":          result.ResultID,
		"result_url":         "/api/v1/student/assessment-sessions/" + result.SessionID + "/result",
		"estimated_ready_at": result.EstimatedReady.In(cst).Format(time.RFC3339),
		"total_score":        result.TotalScore,
		"risk_level":         result.RiskLevel,
		"alert_id":           result.AlertID,
		"alert_level":        result.AlertLevel,
	})
}

func (d Deps) studentAssessmentResult(w http.ResponseWriter, r *http.Request) {
	if !d.requireStore(w, r) {
		return
	}
	tenantID, studentID, ok := d.studentContext(w, r)
	if !ok {
		return
	}
	result, err := assessment.New(d.Store).Result(r.Context(), tenantID, studentID, r.PathValue("sessionId"))
	if err != nil {
		d.writeError(w, r, err)
		return
	}
	httpx.Write(w, r, http.StatusOK, result)
}
