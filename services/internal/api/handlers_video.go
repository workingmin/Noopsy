package api

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/workingmin/noopsy/services/internal/ai"
	"github.com/workingmin/noopsy/services/internal/platform/httpx"
	"github.com/workingmin/noopsy/services/internal/storage"
)

type videoSessionCreateRequest struct {
	ConversationID string        `json:"conversation_id"`
	CaptureMode    string        `json:"capture_mode"`
	ConsentID      string        `json:"consent_id"`
	Client         ai.ClientInfo `json:"client"`
}

func (d Deps) studentCreateVideoSession(w http.ResponseWriter, r *http.Request) {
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

	var req videoSessionCreateRequest
	if !httpx.DecodeJSON(w, r, &req, d.Config.MaxBodyBytes) {
		return
	}
	req.ConversationID = strings.TrimSpace(req.ConversationID)
	req.ConsentID = strings.TrimSpace(req.ConsentID)
	req.CaptureMode = strings.TrimSpace(req.CaptureMode)
	if req.CaptureMode == "" {
		req.CaptureMode = "off"
	}
	if req.ConversationID != "" && !looksLikeUUID(req.ConversationID) {
		httpx.WriteValidation(w, r, []httpx.FieldError{{Field: "conversation_id", Code: "invalid", Message: "对话 ID 格式不正确"}})
		return
	}
	if req.ConsentID != "" && !looksLikeUUID(req.ConsentID) {
		httpx.WriteValidation(w, r, []httpx.FieldError{{Field: "consent_id", Code: "invalid", Message: "授权 ID 格式不正确"}})
		return
	}

	result, err := ai.New(d.Store).CreateSession(r.Context(), tenantID, studentID, ai.CreateInput{
		ConversationID: req.ConversationID,
		CaptureMode:    req.CaptureMode,
		ConsentID:      req.ConsentID,
		Client:         req.Client,
	})
	if err != nil {
		d.writeError(w, r, err)
		return
	}
	httpx.Write(w, r, http.StatusCreated, result)
}

func (d Deps) studentVideoSessions(w http.ResponseWriter, r *http.Request) {
	if !d.requireStore(w, r) {
		return
	}
	tenantID, studentID, ok := d.studentContext(w, r)
	if !ok {
		return
	}

	limit := 20
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 50 {
			httpx.WriteValidation(w, r, []httpx.FieldError{{Field: "limit", Code: "range", Message: "limit 需在 1–50 之间"}})
			return
		}
		limit = parsed
	}
	var cursor *time.Time
	if raw := strings.TrimSpace(r.URL.Query().Get("cursor")); raw != "" {
		parsed, err := time.Parse(time.RFC3339Nano, raw)
		if err != nil {
			httpx.WriteValidation(w, r, []httpx.FieldError{{Field: "cursor", Code: "invalid", Message: "cursor 需为 RFC3339 时间"}})
			return
		}
		cursor = &parsed
	}

	items, next, err := ai.New(d.Store).ListSessions(r.Context(), tenantID, studentID, limit, cursor)
	if err != nil {
		d.writeError(w, r, err)
		return
	}
	httpx.Write(w, r, http.StatusOK, map[string]any{"items": items, "next_cursor": next})
}

func (d Deps) studentVideoSession(w http.ResponseWriter, r *http.Request) {
	if !d.requireStore(w, r) {
		return
	}
	tenantID, studentID, ok := d.studentContext(w, r)
	if !ok {
		return
	}
	sessionID, ok := videoSessionID(w, r)
	if !ok {
		return
	}
	session, err := ai.New(d.Store).GetSession(r.Context(), tenantID, studentID, sessionID)
	if err != nil {
		d.writeError(w, r, err)
		return
	}
	httpx.Write(w, r, http.StatusOK, session)
}

type videoSignalsRequest struct {
	BatchID     string           `json:"batch_id"`
	Signals     []ai.SignalInput `json:"signals"`
	ClientModel struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	} `json:"client_model"`
}

func (d Deps) studentVideoSignals(w http.ResponseWriter, r *http.Request) {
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
	sessionID, ok := videoSessionID(w, r)
	if !ok {
		return
	}

	var req videoSignalsRequest
	if !httpx.DecodeJSON(w, r, &req, d.Config.MaxBodyBytes) {
		return
	}
	result, err := ai.New(d.Store).SubmitSignals(r.Context(), tenantID, studentID, sessionID, ai.SignalBatch{
		BatchID:      strings.TrimSpace(req.BatchID),
		Signals:      req.Signals,
		ModelName:    strings.TrimSpace(req.ClientModel.Name),
		ModelVersion: strings.TrimSpace(req.ClientModel.Version),
	})
	if err != nil {
		d.writeError(w, r, err)
		return
	}
	httpx.Write(w, r, http.StatusOK, result)
}

func (d Deps) studentVideoSessionClosure(w http.ResponseWriter, r *http.Request) {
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
	sessionID, ok := videoSessionID(w, r)
	if !ok {
		return
	}
	result, err := ai.New(d.Store).CloseSession(r.Context(), tenantID, studentID, sessionID)
	if err != nil {
		d.writeError(w, r, err)
		return
	}
	httpx.Write(w, r, http.StatusOK, result)
}

func (d Deps) studentVideoSessionSummary(w http.ResponseWriter, r *http.Request) {
	if !d.requireStore(w, r) {
		return
	}
	tenantID, studentID, ok := d.studentContext(w, r)
	if !ok {
		return
	}
	sessionID, ok := videoSessionID(w, r)
	if !ok {
		return
	}
	summary, err := ai.New(d.Store).Summary(r.Context(), tenantID, studentID, sessionID)
	if err != nil {
		d.writeError(w, r, err)
		return
	}
	httpx.Write(w, r, http.StatusOK, summary)
}

type videoClipCreateRequest struct {
	ConsentID       string `json:"consent_id"`
	Purpose         string `json:"purpose"`
	DurationSeconds int    `json:"duration_seconds"`
	ContentType     string `json:"content_type"`
}

func (d Deps) studentCreateVideoClip(w http.ResponseWriter, r *http.Request) {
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
	sessionID, ok := videoSessionID(w, r)
	if !ok {
		return
	}

	var req videoClipCreateRequest
	if !httpx.DecodeJSON(w, r, &req, d.Config.MaxBodyBytes) {
		return
	}
	req.ConsentID = strings.TrimSpace(req.ConsentID)
	req.Purpose = strings.TrimSpace(req.Purpose)
	req.ContentType = strings.TrimSpace(req.ContentType)
	if req.ConsentID != "" && !looksLikeUUID(req.ConsentID) {
		httpx.WriteValidation(w, r, []httpx.FieldError{{Field: "consent_id", Code: "invalid", Message: "授权 ID 格式不正确"}})
		return
	}

	issued, err := ai.New(d.Store).CreateClip(r.Context(), tenantID, studentID, sessionID, ai.ClipInput{
		ConsentID:       req.ConsentID,
		Purpose:         req.Purpose,
		DurationSeconds: req.DurationSeconds,
		ContentType:     req.ContentType,
	}, d.Storage, d.Config.ObjectURLTTL)
	if err != nil {
		d.writeError(w, r, err)
		return
	}
	httpx.Write(w, r, http.StatusCreated, issued)
}

type videoClipCompletionRequest struct {
	ByteSize int64  `json:"byte_size"`
	SHA256   string `json:"sha256"`
}

type storageClipCallbackRequest struct {
	TenantID   string `json:"tenant_id"`
	Event      string `json:"event"`
	ClipID     string `json:"clip_id"`
	ObjectKey  string `json:"object_key"`
	ByteSize   int64  `json:"byte_size"`
	SHA256     string `json:"sha256"`
	ScanResult string `json:"scan_result"`
}

func (d Deps) storageVideoClipCallback(w http.ResponseWriter, r *http.Request) {
	if !d.requireStore(w, r) {
		return
	}
	if strings.TrimSpace(d.Config.ObjectCallbackKey) == "" {
		httpx.WriteError(w, r, http.StatusServiceUnavailable, "STORAGE_CALLBACK_UNCONFIGURED", "对象存储回调密钥未配置")
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, d.Config.MaxBodyBytes))
	if err != nil {
		httpx.WriteError(w, r, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE", "回调内容超出大小限制")
		return
	}
	if err := storage.VerifyCallback(d.Config.ObjectCallbackKey, r.Header.Get("X-Signature"), body, time.Now()); err != nil {
		httpx.WriteError(w, r, http.StatusUnauthorized, "STORAGE_SIGNATURE_INVALID", "回调签名无效或已过期")
		return
	}

	var req storageClipCallbackRequest
	if err := json.Unmarshal(body, &req); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, "BAD_REQUEST", "回调内容不是合法 JSON")
		return
	}
	req.TenantID = strings.TrimSpace(req.TenantID)
	req.ClipID = strings.TrimSpace(req.ClipID)
	fields := make([]httpx.FieldError, 0, 2)
	if !looksLikeUUID(req.TenantID) {
		fields = append(fields, httpx.FieldError{Field: "tenant_id", Code: "invalid", Message: "租户 ID 格式不正确"})
	}
	if !looksLikeUUID(req.ClipID) {
		fields = append(fields, httpx.FieldError{Field: "clip_id", Code: "invalid", Message: "片段 ID 格式不正确"})
	}
	if len(fields) > 0 {
		httpx.WriteValidation(w, r, fields)
		return
	}

	result, err := ai.New(d.Store).ApplyStorageEvent(r.Context(), req.TenantID, ai.StorageClipEvent{
		Event:      req.Event,
		ClipID:     req.ClipID,
		ObjectKey:  req.ObjectKey,
		ByteSize:   req.ByteSize,
		SHA256:     req.SHA256,
		ScanResult: req.ScanResult,
	})
	if err != nil {
		d.writeError(w, r, err)
		return
	}
	httpx.Write(w, r, http.StatusOK, result)
}

func (d Deps) studentCompleteVideoClip(w http.ResponseWriter, r *http.Request) {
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
	sessionID, ok := videoSessionID(w, r)
	if !ok {
		return
	}
	clipID, ok := videoClipID(w, r)
	if !ok {
		return
	}

	var req videoClipCompletionRequest
	if !httpx.DecodeJSON(w, r, &req, d.Config.MaxBodyBytes) {
		return
	}
	completed, err := ai.New(d.Store).CompleteClip(r.Context(), tenantID, studentID, sessionID, clipID, ai.ClipCompletionInput{
		ByteSize: req.ByteSize,
		SHA256:   req.SHA256,
	})
	if err != nil {
		d.writeError(w, r, err)
		return
	}
	httpx.Write(w, r, http.StatusOK, completed)
}

func videoSessionID(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := strings.TrimSpace(r.PathValue("id"))
	if !looksLikeUUID(id) {
		httpx.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "视频会话不存在")
		return "", false
	}
	return id, true
}

func videoClipID(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := strings.TrimSpace(r.PathValue("clipId"))
	if !looksLikeUUID(id) {
		httpx.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "片段不存在")
		return "", false
	}
	return id, true
}
