// Package identity resolves login subjects and their tenant context.
package identity

import (
	"context"
	"crypto/sha256"
	"strings"
	"time"

	"github.com/workingmin/noopsy/services/internal/platform/apperr"
	"github.com/workingmin/noopsy/services/internal/platform/store"
)

// Service resolves class-code logins.
type Service struct {
	store *store.Store
}

// New builds an identity service.
func New(st *store.Store) *Service { return &Service{store: st} }

// ClassCodeInput is the zero-registration login request.
type ClassCodeInput struct {
	SchoolCode  string
	ClassCode   string
	StudentName string
	TaskID      string
}

// ClassCodeResult is the resolved student and task.
type ClassCodeResult struct {
	TenantID       string
	OrgUnitID      string
	StudentID      string
	StudentUserID  string
	DisplayName    string
	ClassName      string
	TaskID         string
	TaskTitle      string
	TaskStatus     string
	TaskStartAt    time.Time
	TaskEndAt      time.Time
	InstrumentID   string
	InstrumentName string
	ItemCount      int
}

// ResolveClassCode matches school code + class code + student name hash.
func (s *Service) ResolveClassCode(ctx context.Context, in ClassCodeInput) (ClassCodeResult, error) {
	schoolCode := strings.TrimSpace(in.SchoolCode)
	classCode := strings.TrimSpace(in.ClassCode)
	name := strings.TrimSpace(in.StudentName)
	if schoolCode == "" || classCode == "" || name == "" {
		return ClassCodeResult{}, apperr.Validation([]map[string]string{
			{"field": "school_code", "code": "required", "message": "学校码必填"},
			{"field": "class_code", "code": "required", "message": "班级码必填"},
			{"field": "student_name", "code": "required", "message": "姓名必填"},
		})
	}
	hash := sha256.Sum256([]byte(name))

	rows, err := s.store.Pool().Query(ctx,
		`SELECT school_tenant_id, org_unit_id, student_id, coalesce(student_user_id::text, ''),
		        student_name, class_name, task_id, task_title, task_status::text,
		        task_start_at, task_end_at, instrument_id, instrument_name, item_count
		 FROM app.resolve_class_code($1, $2, $3)`,
		schoolCode, classCode, hash[:])
	if err != nil {
		return ClassCodeResult{}, err
	}
	defer rows.Close()

	var candidates []ClassCodeResult
	for rows.Next() {
		var out ClassCodeResult
		if err := rows.Scan(
			&out.TenantID, &out.OrgUnitID, &out.StudentID, &out.StudentUserID,
			&out.DisplayName, &out.ClassName, &out.TaskID, &out.TaskTitle, &out.TaskStatus,
			&out.TaskStartAt, &out.TaskEndAt, &out.InstrumentID, &out.InstrumentName, &out.ItemCount,
		); err != nil {
			return ClassCodeResult{}, err
		}
		candidates = append(candidates, out)
	}
	if err := rows.Err(); err != nil {
		return ClassCodeResult{}, err
	}
	if len(candidates) == 0 {
		return ClassCodeResult{}, apperr.NotFound("该班级下未找到学生，请联系班主任核对姓名")
	}
	if taskID := strings.TrimSpace(in.TaskID); taskID != "" {
		filtered := candidates[:0]
		for _, candidate := range candidates {
			if candidate.TaskID == taskID {
				filtered = append(filtered, candidate)
			}
		}
		candidates = filtered
		if len(candidates) == 0 {
			return ClassCodeResult{}, apperr.NotFound("测评任务与班级码不匹配")
		}
	}

	students := map[string]struct{}{}
	for _, candidate := range candidates {
		students[candidate.StudentID] = struct{}{}
	}
	if len(students) > 1 {
		return ClassCodeResult{}, apperr.New(409, "IDENTITY_AMBIGUOUS", "同名同班学生不唯一，请联系班主任核对名册")
	}

	result := candidates[0]
	now := time.Now()
	if now.Before(result.TaskStartAt) {
		return ClassCodeResult{}, apperr.New(409, "TASK_CLOSED", "测评尚未开始")
	}
	if now.After(result.TaskEndAt) {
		return ClassCodeResult{}, apperr.New(409, "TASK_CLOSED", "测评已结束")
	}
	result.DisplayName = name
	return result, nil
}
