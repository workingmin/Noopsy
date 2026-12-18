// Package alert implements the staff alert queue, review and case ledger.
package alert

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/workingmin/noopsy/services/internal/platform/apperr"
	"github.com/workingmin/noopsy/services/internal/platform/store"
)

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// Service is the alert application service.
type Service struct {
	store *store.Store
}

// New builds an alert service.
func New(st *store.Store) *Service { return &Service{store: st} }

// List returns alerts in scope.
func (s *Service) List(ctx context.Context, caller Caller, status, level, cursor string, limit int) (Page, error) {
	schoolID, err := caller.school()
	if err != nil {
		return Page{}, err
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	where := []string{"a.tenant_id = $1"}
	args := []any{caller.TenantID}
	if caller.Scope != "platform" && caller.Scope != "district" {
		args = append(args, schoolID)
		where = append(where, fmt.Sprintf("a.school_id = $%d", len(args)))
	}
	if status != "" {
		if !oneOf(status, "pending_review", "excluded", "confirmed", "escalated", "closed") {
			return Page{}, apperr.Validation([]map[string]string{{"field": "status", "code": "invalid", "message": "未知预警状态"}})
		}
		args = append(args, status)
		where = append(where, fmt.Sprintf("a.status::text = $%d", len(args)))
	}
	if level != "" {
		if !oneOf(level, "yellow", "orange", "red") {
			return Page{}, apperr.Validation([]map[string]string{{"field": "level", "code": "invalid", "message": "未知预警等级"}})
		}
		args = append(args, level)
		where = append(where, fmt.Sprintf("a.level::text = $%d", len(args)))
	}
	if caller.Scope == "class" && len(caller.OrgIDs) > 0 {
		args = append(args, caller.OrgIDs)
		where = append(where, fmt.Sprintf("st.org_unit_id = ANY($%d::uuid[])", len(args)))
	}
	if cursor != "" {
		parsed, err := decodeCursor(cursor)
		if err != nil {
			return Page{}, apperr.Validation([]map[string]string{{"field": "cursor", "code": "invalid", "message": "cursor 无效"}})
		}
		args = append(args, parsed.CreatedAt, parsed.ID)
		where = append(where, fmt.Sprintf("(a.created_at, a.id) < ($%d::timestamptz, $%d::uuid)", len(args)-1, len(args)))
	}
	args = append(args, limit+1)
	query := fmt.Sprintf(`
		SELECT a.id::text, a.student_id::text, st.name_masked, ou.name,
		       a.source::text, a.level::text, a.status::text, a.score,
		       a.sla_due_at, a.created_at, a.version, a.current_case_id::text,
		       (a.sla_due_at < now() AND a.status IN ('pending_review', 'escalated'))
		FROM app.alert a
		JOIN app.student st ON st.id = a.student_id
		JOIN app.org_unit ou ON ou.id = st.org_unit_id
		WHERE %s
		ORDER BY a.created_at DESC, a.id DESC
		LIMIT $%d`, strings.Join(where, " AND "), len(args))

	page := Page{Limit: limit, Items: []Summary{}}
	err = s.store.WithTenant(ctx, caller.TenantID, caller.Scope, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var item Summary
			var caseID *string
			if err := rows.Scan(&item.ID, &item.StudentID, &item.StudentName, &item.ClassName,
				&item.Source, &item.Level, &item.Status, &item.Score,
				&item.SLADueAt, &item.CreatedAt, &item.Version, &caseID, &item.Overdue); err != nil {
				return err
			}
			item.CaseID = caseID
			page.Items = append(page.Items, item)
		}
		return rows.Err()
	})
	if err != nil {
		return Page{}, err
	}
	if len(page.Items) > limit {
		page.HasMore = true
		page.Items = page.Items[:limit]
		last := page.Items[len(page.Items)-1]
		encoded := encodeCursor(Cursor{CreatedAt: last.CreatedAt, ID: last.ID})
		page.NextCursor = &encoded
	}
	return page, nil
}

// Get returns alert detail and writes an access audit row.
func (s *Service) Get(ctx context.Context, caller Caller, alertID string) (Detail, error) {
	schoolID, err := caller.school()
	if err != nil {
		return Detail{}, err
	}
	var out Detail
	err = s.store.WithTenant(ctx, caller.TenantID, caller.Scope, func(tx pgx.Tx) error {
		var reasons []byte
		var caseID *string
		query := `SELECT a.id::text, a.student_id::text, st.name_masked, ou.name,
		                 a.source::text, a.level::text, a.status::text, a.score,
		                 a.sla_due_at, a.created_at, a.version, a.current_case_id::text, a.reasons,
		                 (a.sla_due_at < now() AND a.status IN ('pending_review', 'escalated'))
		          FROM app.alert a
		          JOIN app.student st ON st.id = a.student_id
		          JOIN app.org_unit ou ON ou.id = st.org_unit_id
		          WHERE a.id = $2 AND a.tenant_id = $1`
		args := []any{caller.TenantID, alertID}
		if caller.Scope != "platform" && caller.Scope != "district" {
			query += " AND a.school_id = $3"
			args = append(args, schoolID)
		}
		if caller.Scope == "class" {
			args = append(args, caller.OrgIDs)
			query += fmt.Sprintf(" AND st.org_unit_id = ANY($%d::uuid[])", len(args))
		}
		err := tx.QueryRow(ctx, query, args...).Scan(
			&out.ID, &out.StudentID, &out.StudentName, &out.ClassName,
			&out.Source, &out.Level, &out.Status, &out.Score,
			&out.SLADueAt, &out.CreatedAt, &out.Version, &caseID, &reasons, &out.Overdue)
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.NotFound("预警不存在")
		}
		if err != nil {
			return err
		}
		out.CaseID = caseID
		out.Reasons = UnmarshalReasons(reasons)

		rows, err := tx.Query(ctx, `
			SELECT e.id::text, e.action, e.from_status, e.to_status, coalesce(e.note, ''),
			       u.display_name, e.created_at
			FROM app.alert_event e
			LEFT JOIN app.user_account u ON u.id = e.actor_id
			WHERE e.alert_id = $1 ORDER BY e.created_at ASC`, alertID)
		if err != nil {
			return err
		}
		defer rows.Close()
		out.Events = []Event{}
		for rows.Next() {
			var event Event
			if err := rows.Scan(&event.ID, &event.Action, &event.From, &event.To, &event.Note, &event.ActorName, &event.CreatedAt); err != nil {
				return err
			}
			out.Events = append(out.Events, event)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if caseID != nil {
			var summary CaseSummary
			summary.ID = *caseID
			err := tx.QueryRow(ctx, `
				SELECT c.status::text, c.level::text, c.version, u.display_name
				FROM app.case_file c LEFT JOIN app.user_account u ON u.id = c.owner_user_id
				WHERE c.id = $1`, *caseID).Scan(&summary.Status, &summary.Level, &summary.Version, &summary.OwnerName)
			if err == nil {
				out.Case = &summary
			}
		}
		return writeAudit(ctx, tx, caller, "alert.read", "alert", alertID)
	})
	return out, err
}

// Review applies an exclude/confirm/escalate decision.
func (s *Service) Review(ctx context.Context, caller Caller, alertID string, ifMatch int, in ReviewInput) (ReviewResult, error) {
	schoolID, err := caller.school()
	if err != nil {
		return ReviewResult{}, err
	}
	if !oneOf(in.Decision, "exclude", "confirm", "escalate") {
		return ReviewResult{}, apperr.Validation([]map[string]string{{"field": "decision", "code": "invalid", "message": "decision 必须是 exclude/confirm/escalate"}})
	}
	if in.Decision == "confirm" {
		if !oneOf(in.Disposition, "self_help", "refer_org", "refer_medical", "follow_up") {
			return ReviewResult{}, apperr.Validation([]map[string]string{{"field": "disposition", "code": "required", "message": "确认预警必须给出分流方向"}})
		}
	}
	if strings.TrimSpace(in.Reason) == "" {
		return ReviewResult{}, apperr.Validation([]map[string]string{{"field": "reason", "code": "required", "message": "复核依据必填"}})
	}

	var out ReviewResult
	err = s.store.WithTenant(ctx, caller.TenantID, caller.Scope, func(tx pgx.Tx) error {
		var alertSchool, studentID, level, status string
		var version int
		query := `SELECT a.school_id::text, a.student_id::text, a.level::text, a.status::text, a.version
		          FROM app.alert a JOIN app.student st ON st.id = a.student_id
		          WHERE a.id = $2 AND a.tenant_id = $1`
		args := []any{caller.TenantID, alertID}
		if caller.Scope != "platform" && caller.Scope != "district" {
			query += " AND a.school_id = $3"
			args = append(args, schoolID)
		}
		if caller.Scope == "class" {
			args = append(args, caller.OrgIDs)
			query += fmt.Sprintf(" AND st.org_unit_id = ANY($%d::uuid[])", len(args))
		}
		query += " FOR UPDATE"
		err := tx.QueryRow(ctx, query, args...).Scan(&alertSchool, &studentID, &level, &status, &version)
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.NotFound("预警不存在")
		}
		if err != nil {
			return err
		}
		if version != ifMatch {
			return apperr.ConflictVersion(version)
		}
		if status != "pending_review" && status != "escalated" {
			return apperr.New(409, "STATE_TRANSITION_INVALID", "当前预警状态不允许复核").
				WithData(map[string]any{"current_status": status, "allowed_actions": allowedAlertActions(status)})
		}

		newStatus := "excluded"
		var caseID *string
		caseStatus := ""
		switch in.Decision {
		case "exclude":
			newStatus = "excluded"
		case "escalate":
			newStatus = "escalated"
		case "confirm":
			newStatus = "confirmed"
			createdCase, createdStatus, err := ensureCase(ctx, tx, caller, alertSchool, studentID, alertID, level, in)
			if err != nil {
				return err
			}
			caseID = &createdCase
			caseStatus = createdStatus
		}

		assignee := uuidOrNil(in.AssigneeID)
		if assignee == nil {
			assignee = uuidOrNil(caller.UserID)
		}
		var newVersion int
		if err := tx.QueryRow(ctx, `
			UPDATE app.alert
			SET status = $3, reviewed_at = now(), current_case_id = $4,
			    assignee_id = coalesce($5::uuid, assignee_id), version = version + 1, updated_at = now()
			WHERE id = $1 AND tenant_id = $2
			RETURNING version`, alertID, caller.TenantID, newStatus, caseID, assignee).Scan(&newVersion); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO app.alert_event (tenant_id, alert_id, from_status, to_status, action, actor_id, note)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			caller.TenantID, alertID, status, newStatus, "review_"+in.Decision, uuidOrNil(caller.UserID), in.Reason); err != nil {
			return err
		}
		if caseID != nil {
			if _, err := tx.Exec(ctx, `
				INSERT INTO app.case_action (tenant_id, case_id, action_type, actor_id, visibility)
				VALUES ($1, $2, 'case_created', $3, 'school')`,
				caller.TenantID, *caseID, uuidOrNil(caller.UserID)); err != nil {
				return err
			}
			payload, _ := json.Marshal(map[string]any{
				"case_id": *caseID, "alert_id": alertID, "from": nil, "to": caseStatus, "action": "confirm",
			})
			if _, err := tx.Exec(ctx, `
				INSERT INTO app.outbox_event (tenant_id, event_type, aggregate_type, aggregate_id, payload)
				VALUES ($1, 'case.transitioned', 'case_file', $2, $3)`, caller.TenantID, *caseID, payload); err != nil {
				return err
			}
		}
		if err := writeAudit(ctx, tx, caller, "alert."+in.Decision, "alert", alertID); err != nil {
			return err
		}
		out = ReviewResult{
			AlertID: alertID, Status: newStatus, Version: newVersion, CaseID: caseID,
			Actions: allowedAlertActions(newStatus),
		}
		return nil
	})
	return out, err
}

// ListCases returns cases in scope.
func (s *Service) ListCases(ctx context.Context, caller Caller, status, cursor string, limit int) (CasePage, error) {
	schoolID, err := caller.school()
	if err != nil {
		return CasePage{}, err
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	args := []any{caller.TenantID}
	where := []string{"c.tenant_id = $1"}
	if caller.Scope != "platform" && caller.Scope != "district" {
		args = append(args, schoolID)
		where = append(where, fmt.Sprintf("c.school_id = $%d", len(args)))
	}
	if status != "" {
		if !oneOf(status, "self_help", "retest", "referred_org", "referred_medical", "serving", "follow_up", "closed") {
			return CasePage{}, apperr.Validation([]map[string]string{{"field": "status", "code": "invalid", "message": "未知个案状态"}})
		}
		args = append(args, status)
		where = append(where, fmt.Sprintf("c.status::text = $%d", len(args)))
	}
	if caller.Scope == "class" && len(caller.OrgIDs) > 0 {
		args = append(args, caller.OrgIDs)
		where = append(where, fmt.Sprintf("st.org_unit_id = ANY($%d::uuid[])", len(args)))
	}
	if cursor != "" {
		parsed, err := decodeCursor(cursor)
		if err != nil {
			return CasePage{}, apperr.Validation([]map[string]string{{"field": "cursor", "code": "invalid", "message": "cursor 无效"}})
		}
		args = append(args, parsed.CreatedAt, parsed.ID)
		where = append(where, fmt.Sprintf("(c.updated_at, c.id) < ($%d::timestamptz, $%d::uuid)", len(args)-1, len(args)))
	}
	args = append(args, limit+1)
	query := fmt.Sprintf(`
		SELECT c.id::text, c.student_id::text, st.name_masked, ou.name,
		       c.level::text, c.status::text, u.display_name, c.opened_at, c.version, c.alert_id::text,
		       c.updated_at
		FROM app.case_file c
		JOIN app.student st ON st.id = c.student_id
		JOIN app.org_unit ou ON ou.id = st.org_unit_id
		LEFT JOIN app.user_account u ON u.id = c.owner_user_id
		WHERE %s
		ORDER BY c.updated_at DESC, c.id DESC
		LIMIT $%d`, strings.Join(where, " AND "), len(args))

	page := CasePage{Limit: limit, Items: []Case{}}
	err = s.store.WithTenant(ctx, caller.TenantID, caller.Scope, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var item Case
			if err := rows.Scan(&item.ID, &item.StudentID, &item.StudentName, &item.ClassName,
				&item.Level, &item.Status, &item.OwnerName, &item.OpenedAt, &item.Version, &item.AlertID, &item.UpdatedAt); err != nil {
				return err
			}
			page.Items = append(page.Items, item)
		}
		return rows.Err()
	})
	if err != nil {
		return CasePage{}, err
	}
	if len(page.Items) > limit {
		page.HasMore = true
		page.Items = page.Items[:limit]
		last := page.Items[len(page.Items)-1]
		encoded := encodeCursor(Cursor{CreatedAt: last.UpdatedAt, ID: last.ID})
		page.NextCursor = &encoded
	}
	return page, nil
}

// GetCase returns case detail and writes an access audit row.
func (s *Service) GetCase(ctx context.Context, caller Caller, caseID string) (CaseDetail, error) {
	schoolID, err := caller.school()
	if err != nil {
		return CaseDetail{}, err
	}
	var out CaseDetail
	err = s.store.WithTenant(ctx, caller.TenantID, caller.Scope, func(tx pgx.Tx) error {
		query := `SELECT c.id::text, c.student_id::text, st.name_masked, ou.name,
		                 c.level::text, c.status::text, u.display_name, c.opened_at, c.updated_at, c.version, c.alert_id::text
		          FROM app.case_file c
		          JOIN app.student st ON st.id = c.student_id
		          JOIN app.org_unit ou ON ou.id = st.org_unit_id
		          LEFT JOIN app.user_account u ON u.id = c.owner_user_id
		          WHERE c.id = $2 AND c.tenant_id = $1`
		args := []any{caller.TenantID, caseID}
		if caller.Scope != "platform" && caller.Scope != "district" {
			query += " AND c.school_id = $3"
			args = append(args, schoolID)
		}
		if caller.Scope == "class" {
			args = append(args, caller.OrgIDs)
			query += fmt.Sprintf(" AND st.org_unit_id = ANY($%d::uuid[])", len(args))
		}
		err := tx.QueryRow(ctx, query, args...).Scan(
			&out.ID, &out.StudentID, &out.StudentName, &out.ClassName,
			&out.Level, &out.Status, &out.OwnerName, &out.OpenedAt, &out.UpdatedAt, &out.Version, &out.AlertID)
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.NotFound("个案不存在")
		}
		if err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			SELECT id::text, action_type, occurred_at, visibility
			FROM app.case_action WHERE case_id = $1 ORDER BY occurred_at ASC`, caseID)
		if err != nil {
			return err
		}
		defer rows.Close()
		out.Actions = []CaseAction{}
		for rows.Next() {
			var action CaseAction
			if err := rows.Scan(&action.ID, &action.ActionType, &action.OccurredAt, &action.Visibility); err != nil {
				return err
			}
			out.Actions = append(out.Actions, action)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		return writeAudit(ctx, tx, caller, "case.read", "case_file", caseID)
	})
	return out, err
}

// Transition applies a case state change.
func (s *Service) Transition(ctx context.Context, caller Caller, caseID string, ifMatch int, in TransitionInput) (TransitionResult, error) {
	schoolID, err := caller.school()
	if err != nil {
		return TransitionResult{}, err
	}
	var out TransitionResult
	err = s.store.WithTenant(ctx, caller.TenantID, caller.Scope, func(tx pgx.Tx) error {
		var status, alertID string
		var version int
		query := `SELECT c.status::text, c.version, c.alert_id::text FROM app.case_file c
		          JOIN app.student st ON st.id = c.student_id
		          WHERE c.id = $2 AND c.tenant_id = $1`
		args := []any{caller.TenantID, caseID}
		if caller.Scope != "platform" && caller.Scope != "district" {
			query += " AND c.school_id = $3"
			args = append(args, schoolID)
		}
		if caller.Scope == "class" {
			args = append(args, caller.OrgIDs)
			query += fmt.Sprintf(" AND st.org_unit_id = ANY($%d::uuid[])", len(args))
		}
		query += " FOR UPDATE"
		err := tx.QueryRow(ctx, query, args...).Scan(&status, &version, &alertID)
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.NotFound("个案不存在")
		}
		if err != nil {
			return err
		}
		if version != ifMatch {
			return apperr.ConflictVersion(version)
		}
		target, ok := caseTransitions[status][in.Action]
		if !ok {
			return apperr.New(409, "STATE_TRANSITION_INVALID", "当前状态不允许该操作").
				WithData(map[string]any{"current_status": status, "allowed_actions": allowedCaseActions(status)})
		}
		if in.ToStatus != "" && in.ToStatus != target {
			return apperr.New(409, "STATE_TRANSITION_INVALID", "to_status 与动作不匹配").
				WithData(map[string]any{"expected_status": target})
		}
		var newVersion int
		if err := tx.QueryRow(ctx, `
			UPDATE app.case_file
			SET status = $3::app.case_status, version = version + 1,
			    closed_at = CASE WHEN $3::app.case_status = 'closed' THEN now() ELSE NULL END,
			    closure_reason = CASE WHEN $3::app.case_status = 'closed' THEN $4 ELSE NULL END,
			    updated_at = now()
			WHERE id = $1 AND tenant_id = $2
			RETURNING version`, caseID, caller.TenantID, target, in.Reason).Scan(&newVersion); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO app.case_action (tenant_id, case_id, action_type, actor_id, visibility)
			VALUES ($1, $2, $3, $4, 'school')`, caller.TenantID, caseID, in.Action, uuidOrNil(caller.UserID)); err != nil {
			return err
		}
		payload, _ := json.Marshal(map[string]any{
			"case_id": caseID, "alert_id": alertID, "action": in.Action, "from": status, "to": target,
		})
		if _, err := tx.Exec(ctx, `
			INSERT INTO app.outbox_event (tenant_id, event_type, aggregate_type, aggregate_id, payload)
			VALUES ($1, 'case.transitioned', 'case_file', $2, $3)`, caller.TenantID, caseID, payload); err != nil {
			return err
		}
		if err := writeAudit(ctx, tx, caller, "case."+in.Action, "case_file", caseID); err != nil {
			return err
		}
		out = TransitionResult{CaseID: caseID, Status: target, Version: newVersion, Actions: allowedCaseActions(target)}
		return nil
	})
	return out, err
}

func (c Caller) school() (string, error) {
	if strings.TrimSpace(c.TenantID) == "" {
		return "", apperr.Forbidden("缺少租户上下文")
	}
	if c.Scope == "class" && len(c.OrgIDs) == 0 {
		return "", apperr.Forbidden("班级范围缺少组织上下文")
	}
	if strings.TrimSpace(c.SchoolID) != "" {
		return c.SchoolID, nil
	}
	return c.TenantID, nil
}

func ensureCase(ctx context.Context, tx pgx.Tx, caller Caller, schoolID, studentID, alertID, level string, in ReviewInput) (string, string, error) {
	status := map[string]string{
		"self_help":     "self_help",
		"refer_org":     "referred_org",
		"refer_medical": "referred_medical",
		"follow_up":     "follow_up",
	}[in.Disposition]
	owner := uuidOrNil(in.AssigneeID)
	if owner == nil {
		owner = uuidOrNil(caller.UserID)
	}
	var caseID string
	err := tx.QueryRow(ctx, `
		INSERT INTO app.case_file (tenant_id, school_id, student_id, alert_id, level, status, owner_user_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (alert_id) DO UPDATE SET updated_at = now()
		RETURNING id::text`, caller.TenantID, schoolID, studentID, alertID, level, status, owner).Scan(&caseID)
	return caseID, status, err
}

func writeAudit(ctx context.Context, tx pgx.Tx, caller Caller, action, resourceType, resourceID string) error {
	terminal := caller.Terminal
	if terminal == "" {
		terminal = "s3"
	}
	var reason any
	if caller.AccessReason != "" {
		reason = caller.AccessReason
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO app.audit_log
		  (tenant_id, actor_id, actor_role, terminal, action, resource_type, resource_id, trace_id, access_reason)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		caller.TenantID, uuidOrNil(caller.UserID), caller.Role, terminal,
		action, resourceType, resourceID, caller.TraceID, reason)
	return err
}

var caseTransitions = map[string]map[string]string{
	"self_help":        {"submit_retest": "retest", "refer_org": "referred_org"},
	"retest":           {"refer_org": "referred_org", "close": "closed"},
	"referred_org":     {"start_serving": "serving"},
	"referred_medical": {"start_serving": "serving"},
	"serving":          {"start_follow_up": "follow_up", "refer_medical": "referred_medical"},
	"follow_up":        {"close": "closed"},
	"closed":           {"reopen": "serving"},
}

func allowedCaseActions(status string) []string {
	actions := make([]string, 0, 2)
	for action := range caseTransitions[status] {
		actions = append(actions, action)
	}
	return actions
}

func allowedAlertActions(status string) []string {
	switch status {
	case "pending_review", "escalated":
		return []string{"exclude", "confirm", "escalate"}
	case "excluded":
		return []string{"reopen"}
	case "confirmed":
		return []string{"close"}
	default:
		return []string{}
	}
}

func encodeCursor(cursor Cursor) string {
	raw, _ := json.Marshal(cursor)
	return base64.RawURLEncoding.EncodeToString(raw)
}

func decodeCursor(value string) (Cursor, error) {
	raw, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return Cursor{}, err
	}
	var cursor Cursor
	if err := json.Unmarshal(raw, &cursor); err != nil {
		return Cursor{}, err
	}
	if cursor.ID == "" || cursor.CreatedAt.IsZero() {
		return Cursor{}, fmt.Errorf("incomplete cursor")
	}
	return cursor, nil
}

func uuidOrNil(value string) any {
	value = strings.TrimSpace(value)
	if uuidPattern.MatchString(value) {
		return value
	}
	return nil
}

func oneOf(value string, allowed ...string) bool {
	for _, item := range allowed {
		if value == item {
			return true
		}
	}
	return false
}

var _ = time.Time{}
