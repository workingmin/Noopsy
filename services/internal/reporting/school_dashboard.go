// Package reporting implements read-only aggregates for staff dashboards.
package reporting

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/workingmin/noopsy/services/internal/platform/apperr"
	"github.com/workingmin/noopsy/services/internal/platform/store"
)

// Caller scopes a dashboard query to a school or a set of classes.
type Caller struct {
	TenantID string
	SchoolID string
	Scope    string
	OrgIDs   []string
}

// Totals is the headline completion summary.
type Totals struct {
	Students       int     `json:"students"`
	Targets        int     `json:"targets"`
	Submitted      int     `json:"submitted"`
	InProgress     int     `json:"in_progress"`
	Pending        int     `json:"pending"`
	CompletionRate float64 `json:"completion_rate"`
	AlertsPending  int     `json:"alerts_pending"`
	AlertsOverdue  int     `json:"alerts_overdue"`
}

// TaskRow is one assessment task's progress.
type TaskRow struct {
	ID             string    `json:"id"`
	Title          string    `json:"title"`
	Status         string    `json:"status"`
	StartAt        time.Time `json:"start_at"`
	EndAt          time.Time `json:"end_at"`
	Targets        int       `json:"targets"`
	Submitted      int       `json:"submitted"`
	CompletionRate float64   `json:"completion_rate"`
}

// SchoolDashboard is the S3 school-level overview.
type SchoolDashboard struct {
	GeneratedAt time.Time      `json:"generated_at"`
	SchoolID    string         `json:"school_id"`
	Totals      Totals         `json:"totals"`
	RiskLevels  map[string]int `json:"risk_levels"`
	AlertLevels map[string]int `json:"alert_levels"`
	Tasks       []TaskRow      `json:"tasks"`
}

// Service builds dashboard aggregates.
type Service struct {
	store *store.Store
}

// New builds a reporting service.
func New(st *store.Store) *Service { return &Service{store: st} }

// School returns completion, risk and alert aggregates for the caller's scope.
func (s *Service) School(ctx context.Context, caller Caller) (SchoolDashboard, error) {
	schoolID := strings.TrimSpace(caller.SchoolID)
	if schoolID == "" {
		schoolID = strings.TrimSpace(caller.TenantID)
	}
	if strings.TrimSpace(caller.TenantID) == "" || schoolID == "" {
		return SchoolDashboard{}, apperr.Forbidden("缺少学校上下文")
	}
	if caller.Scope == "class" && len(caller.OrgIDs) == 0 {
		return SchoolDashboard{}, apperr.Forbidden("班级范围缺少组织上下文")
	}

	out := SchoolDashboard{
		GeneratedAt: time.Now(),
		SchoolID:    schoolID,
		RiskLevels:  map[string]int{"green": 0, "yellow": 0, "orange": 0, "red": 0},
		AlertLevels: map[string]int{"yellow": 0, "orange": 0, "red": 0},
		Tasks:       []TaskRow{},
	}

	orgFilter := caller.Scope == "class" && len(caller.OrgIDs) > 0
	args := []any{caller.TenantID, schoolID}
	orgClause := ""
	if orgFilter {
		args = append(args, caller.OrgIDs)
		orgClause = fmt.Sprintf(" AND tt.org_unit_id = ANY($%d::uuid[])", len(args))
	}

	err := s.store.WithTenant(ctx, caller.TenantID, caller.Scope, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, fmt.Sprintf(`
			SELECT count(DISTINCT tt.student_id), count(*),
			       count(*) FILTER (WHERE tt.status = 'submitted'),
			       count(*) FILTER (WHERE tt.status = 'in_progress'),
			       count(*) FILTER (WHERE tt.status = 'pending')
			FROM app.assessment_task_target tt
			JOIN app.assessment_task t ON t.id = tt.task_id
			WHERE t.tenant_id = $1 AND t.school_id = $2
			  AND t.status IN ('scheduled', 'in_progress', 'closed')%s`, orgClause), args...).
			Scan(&out.Totals.Students, &out.Totals.Targets, &out.Totals.Submitted,
				&out.Totals.InProgress, &out.Totals.Pending); err != nil {
			return err
		}
		if out.Totals.Targets > 0 {
			out.Totals.CompletionRate = round4(float64(out.Totals.Submitted) / float64(out.Totals.Targets))
		}

		riskArgs := []any{caller.TenantID, schoolID}
		riskOrgClause := ""
		if orgFilter {
			riskArgs = append(riskArgs, caller.OrgIDs)
			riskOrgClause = fmt.Sprintf(" AND st.org_unit_id = ANY($%d::uuid[])", len(riskArgs))
		}
		rows, err := tx.Query(ctx, fmt.Sprintf(`
			SELECT risk_level::text, count(*) FROM (
			  SELECT DISTINCT ON (s.student_id) r.risk_level
			  FROM app.assessment_result r
			  JOIN app.assessment_session s ON s.id = r.session_id
			  JOIN app.assessment_task t ON t.id = s.task_id
			  JOIN app.student st ON st.id = s.student_id
			  WHERE r.tenant_id = $1 AND t.school_id = $2%s
			  ORDER BY s.student_id, r.scored_at DESC
			) latest GROUP BY 1`, riskOrgClause), riskArgs...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var level string
			var count int
			if err := rows.Scan(&level, &count); err != nil {
				return err
			}
			out.RiskLevels[level] = count
		}
		if err := rows.Err(); err != nil {
			return err
		}

		if err := tx.QueryRow(ctx, `
			SELECT count(*), count(*) FILTER (WHERE sla_due_at < now())
			FROM app.alert
			WHERE tenant_id = $1 AND school_id = $2 AND status IN ('pending_review', 'escalated')`,
			caller.TenantID, schoolID).Scan(&out.Totals.AlertsPending, &out.Totals.AlertsOverdue); err != nil {
			return err
		}
		alertRows, err := tx.Query(ctx, `
			SELECT level::text, count(*)
			FROM app.alert
			WHERE tenant_id = $1 AND school_id = $2 AND status IN ('pending_review', 'escalated')
			GROUP BY 1`, caller.TenantID, schoolID)
		if err != nil {
			return err
		}
		defer alertRows.Close()
		for alertRows.Next() {
			var level string
			var count int
			if err := alertRows.Scan(&level, &count); err != nil {
				return err
			}
			out.AlertLevels[level] = count
		}
		if err := alertRows.Err(); err != nil {
			return err
		}

		taskArgs := []any{caller.TenantID, schoolID}
		taskOrgClause := ""
		if orgFilter {
			taskArgs = append(taskArgs, caller.OrgIDs)
			taskOrgClause = fmt.Sprintf(" AND tt.org_unit_id = ANY($%d::uuid[])", len(taskArgs))
		}
		taskRows, err := tx.Query(ctx, fmt.Sprintf(`
			SELECT t.id::text, t.title, t.status::text, t.start_at, t.end_at,
			       count(*) AS targets, count(*) FILTER (WHERE tt.status = 'submitted') AS submitted
			FROM app.assessment_task t
			JOIN app.assessment_task_target tt ON tt.task_id = t.id
			WHERE t.tenant_id = $1 AND t.school_id = $2%s
			GROUP BY t.id
			ORDER BY t.start_at DESC
			LIMIT 10`, taskOrgClause), taskArgs...)
		if err != nil {
			return err
		}
		defer taskRows.Close()
		for taskRows.Next() {
			var item TaskRow
			if err := taskRows.Scan(&item.ID, &item.Title, &item.Status, &item.StartAt, &item.EndAt,
				&item.Targets, &item.Submitted); err != nil {
				return err
			}
			if item.Targets > 0 {
				item.CompletionRate = round4(float64(item.Submitted) / float64(item.Targets))
			}
			out.Tasks = append(out.Tasks, item)
		}
		return taskRows.Err()
	})
	return out, err
}

func round4(value float64) float64 {
	return float64(int(value*10000+0.5)) / 10000
}
