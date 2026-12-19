// Package authz maps roles to permissions and enforces coarse data scopes.
package authz

import (
	"net/http"
	"sort"

	"github.com/workingmin/noopsy/services/internal/platform/authn"
	"github.com/workingmin/noopsy/services/internal/platform/httpx"
)

// Role is a system role seeded by migrations/0001_init.sql.
type Role struct {
	Code        string   `json:"code"`
	Name        string   `json:"name"`
	Scope       string   `json:"scope"`
	Permissions []string `json:"permissions"`
}

var roles = map[string]Role{
	"student": {
		Code: "student", Name: "学生", Scope: "self",
		Permissions: []string{"assessment.take", "report.read.self", "ai.use", "program.learn", "mood.write", "content.read", "help.create"},
	},
	"class_monitor": {
		Code: "class_monitor", Name: "心理委员", Scope: "class",
		Permissions: []string{"assessment.take", "report.read.self", "ai.use", "content.read", "help.create", "alert.read.class"},
	},
	"guardian": {
		Code: "guardian", Name: "家长/监护人", Scope: "self",
		Permissions: []string{"consent.sign", "consent.revoke", "binding.manage", "report.read.guardian", "course.learn", "appointment.create", "message.use", "content.read"},
	},
	"head_teacher": {
		Code: "head_teacher", Name: "班主任", Scope: "class",
		Permissions: []string{"class.dashboard.read", "alert.read.class", "report.read.student", "message.use", "help.create", "video.read.staff"},
	},
	"psy_teacher": {
		Code: "psy_teacher", Name: "心理老师", Scope: "school",
		Permissions: []string{"assessment.manage", "assessment.read", "report.read.student", "alert.read.school", "alert.review", "case.manage", "case.read.school", "letter.reply", "message.use", "export.request", "video.read.staff"},
	},
	"school_leader": {
		Code: "school_leader", Name: "校领导", Scope: "school",
		Permissions: []string{"school.dashboard.read", "alert.read.school", "case.read.school", "export.approve", "video.read.staff"},
	},
	"school_admin": {
		Code: "school_admin", Name: "学校信息管理员", Scope: "school",
		Permissions: []string{"org.manage", "user.manage", "role.manage", "gateway.manage", "audit.read.school"},
	},
	"district_admin": {
		Code: "district_admin", Name: "区县管理员", Scope: "district",
		Permissions: []string{"district.dashboard.read", "comparison.read", "org.manage", "submission.manage", "supervision.manage", "export.request", "export.approve", "audit.read.district"},
	},
	"district_viewer": {
		Code: "district_viewer", Name: "区县观察员", Scope: "district",
		Permissions: []string{"district.dashboard.read", "comparison.read"},
	},
	"counselor": {
		Code: "counselor", Name: "咨询师", Scope: "self",
		Permissions: []string{"order.accept", "session.manage", "note.write", "followup.manage", "qualification.submit", "video.read.case"},
	},
	"org_admin": {
		Code: "org_admin", Name: "机构管理员", Scope: "org",
		Permissions: []string{"order.read.org", "counselor.manage", "complaint.respond", "qualification.submit", "video.read.case"},
	},
	"ops": {
		Code: "ops", Name: "平台运营", Scope: "platform",
		Permissions: []string{"tenant.manage", "content.manage", "notification.manage", "quality.manage", "audit.read.platform"},
	},
	"duty": {
		Code: "duty", Name: "值守坐席", Scope: "platform",
		Permissions: []string{"duty.queue.read", "alert.ack", "alert.escalate", "duty.manage"},
	},
	"content_admin": {
		Code: "content_admin", Name: "内容运营", Scope: "platform",
		Permissions: []string{"content.manage", "audit.read.platform"},
	},
	"model_ops": {
		Code: "model_ops", Name: "模型运营", Scope: "platform",
		Permissions: []string{"ai.manage", "ai.usage.read"},
	},
	"sys_admin": {
		Code: "sys_admin", Name: "系统管理员", Scope: "platform",
		Permissions: []string{"platform.admin", "tenant.manage", "audit.read.platform"},
	},
}

var scopeRank = map[string]int{
	"self":     1,
	"class":    2,
	"school":   3,
	"district": 4,
	"org":      5,
	"tenant":   6,
	"platform": 7,
}

// Lookup returns a role by code.
func Lookup(code string) (Role, bool) {
	role, ok := roles[code]
	if !ok {
		return Role{}, false
	}
	perms := make([]string, len(role.Permissions))
	copy(perms, role.Permissions)
	sort.Strings(perms)
	role.Permissions = perms
	return role, true
}

// All returns every role, sorted by code.
func All() []Role {
	out := make([]Role, 0, len(roles))
	for code := range roles {
		role, _ := Lookup(code)
		out = append(out, role)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out
}

// Permissions returns the sorted permission codes of a role.
func Permissions(role string) []string {
	if r, ok := Lookup(role); ok {
		return r.Permissions
	}
	return nil
}

// Allowed reports whether the role holds a permission.
func Allowed(role, permission string) bool {
	r, ok := roles[role]
	if !ok {
		return false
	}
	for _, p := range r.Permissions {
		if p == permission {
			return true
		}
	}
	return false
}

// ScopeCovers reports whether the granted scope is at least the required scope.
// Row-level security remains authoritative; this only gates coarse access.
func ScopeCovers(granted, required string) bool {
	return scopeRank[granted] >= scopeRank[required] && scopeRank[required] > 0
}

// RequireAny rejects sessions that hold none of the given permissions.
func RequireAny(permissions ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			session, ok := authn.SessionFrom(r.Context())
			if !ok {
				httpx.WriteError(w, r, http.StatusUnauthorized, "UNAUTHENTICATED", "请先登录")
				return
			}
			for _, permission := range permissions {
				if Allowed(session.Claims.Role, permission) {
					next.ServeHTTP(w, r)
					return
				}
			}
			httpx.WriteErrorData(w, r, http.StatusForbidden, "FORBIDDEN", "当前角色无此功能权限",
				map[string]any{"required": permissions, "role": session.Claims.Role})
		})
	}
}
