// Package api wires the HTTP routes of cmd/api.
package api

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/workingmin/noopsy/services/internal/platform/authn"
	"github.com/workingmin/noopsy/services/internal/platform/authz"
	"github.com/workingmin/noopsy/services/internal/platform/config"
	"github.com/workingmin/noopsy/services/internal/platform/httpx"
	"github.com/workingmin/noopsy/services/internal/platform/migrate"
	"github.com/workingmin/noopsy/services/internal/platform/store"
	"github.com/workingmin/noopsy/services/internal/storage"
)

// Deps are the runtime dependencies of the API router.
type Deps struct {
	Config        config.API
	Log           *slog.Logger
	Signer        *authn.Signer
	Auth          *authn.Middleware
	Store         *store.Store
	Migrations    []migrate.Migration
	MigrationsErr error
	Storage       storage.Signer
	Playback      storage.Getter
	Started       time.Time
}

var cst = time.FixedZone("CST", 8*60*60)

// New builds the full handler chain.
func New(d Deps) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", d.health)
	mux.HandleFunc("GET /readyz", d.ready)
	mux.HandleFunc("GET /api/v1/meta/version", d.metaVersion)
	mux.HandleFunc("GET /api/v1/meta/enums", d.metaEnums)
	mux.HandleFunc("POST /api/v1/auth/dev-sessions", d.devSession)
	mux.HandleFunc("POST /api/v1/auth/demo-sessions", d.demoSession)
	mux.HandleFunc("POST /api/v1/auth/class-code/sessions", d.classCodeSession)

	mux.Handle("GET /api/v1/auth/session", authn.RequireSession(http.HandlerFunc(d.sessionInfo)))
	mux.Handle("DELETE /api/v1/auth/session", http.HandlerFunc(d.logout))
	mux.Handle("GET /api/v1/meta/permissions", authn.RequireSession(http.HandlerFunc(d.permissions)))

	mux.Handle("GET /api/v1/student/me", authn.RequireSession(http.HandlerFunc(d.studentMe)))
	mux.Handle("GET /api/v1/student/consents", authn.RequireSession(http.HandlerFunc(d.studentConsents)))
	mux.Handle("GET /api/v1/student/assessment-tasks", authn.RequireSession(
		authz.RequireAny("assessment.take")(http.HandlerFunc(d.studentAssessmentTasks)),
	))
	mux.Handle("GET /api/v1/student/assessment-tasks/{taskId}", authn.RequireSession(
		authz.RequireAny("assessment.take")(http.HandlerFunc(d.studentAssessmentTask)),
	))
	mux.Handle("POST /api/v1/student/assessment-tasks/{taskId}/sessions", authn.RequireSession(
		authz.RequireAny("assessment.take")(http.HandlerFunc(d.studentStartAssessmentSession)),
	))
	mux.Handle("GET /api/v1/student/assessment-sessions/{sessionId}", authn.RequireSession(
		authz.RequireAny("assessment.take")(http.HandlerFunc(d.studentAssessmentSession)),
	))
	mux.Handle("PATCH /api/v1/student/assessment-sessions/{sessionId}/answers", authn.RequireSession(
		authz.RequireAny("assessment.take")(http.HandlerFunc(d.studentSaveAnswers)),
	))
	mux.Handle("POST /api/v1/student/assessment-sessions/{sessionId}/submissions", authn.RequireSession(
		authz.RequireAny("assessment.take")(http.HandlerFunc(d.studentSubmitAssessment)),
	))
	mux.Handle("GET /api/v1/student/assessment-sessions/{sessionId}/result", authn.RequireSession(
		authz.RequireAny("assessment.take", "report.read.self")(http.HandlerFunc(d.studentAssessmentResult)),
	))
	mux.Handle("GET /api/v1/student/ai/video-sessions", authn.RequireSession(
		authz.RequireAny("ai.use")(http.HandlerFunc(d.studentVideoSessions)),
	))
	mux.Handle("POST /api/v1/student/ai/video-sessions", authn.RequireSession(
		authz.RequireAny("ai.use")(http.HandlerFunc(d.studentCreateVideoSession)),
	))
	mux.Handle("GET /api/v1/student/ai/video-sessions/{id}", authn.RequireSession(
		authz.RequireAny("ai.use")(http.HandlerFunc(d.studentVideoSession)),
	))
	mux.Handle("POST /api/v1/student/ai/video-sessions/{id}/signals", authn.RequireSession(
		authz.RequireAny("ai.use")(http.HandlerFunc(d.studentVideoSignals)),
	))
	mux.Handle("POST /api/v1/student/ai/video-sessions/{id}/closures", authn.RequireSession(
		authz.RequireAny("ai.use")(http.HandlerFunc(d.studentVideoSessionClosure)),
	))
	mux.Handle("GET /api/v1/student/ai/video-sessions/{id}/summary", authn.RequireSession(
		authz.RequireAny("ai.use")(http.HandlerFunc(d.studentVideoSessionSummary)),
	))
	mux.Handle("POST /api/v1/student/ai/video-sessions/{id}/clips", authn.RequireSession(
		authz.RequireAny("ai.use")(http.HandlerFunc(d.studentCreateVideoClip)),
	))
	mux.Handle("POST /api/v1/student/ai/video-sessions/{id}/clips/{clipId}/completion", authn.RequireSession(
		authz.RequireAny("ai.use")(http.HandlerFunc(d.studentCompleteVideoClip)),
	))
	mux.HandleFunc("POST /callbacks/v1/object-storage/video-clips", d.storageVideoClipCallback)

	mux.Handle("GET /api/v1/staff/alerts", authn.RequireSession(
		authz.RequireAny("alert.read.school", "alert.read.class")(http.HandlerFunc(d.staffAlertList)),
	))
	mux.Handle("GET /api/v1/staff/alerts/{id}", authn.RequireSession(
		authz.RequireAny("alert.read.school", "alert.read.class")(http.HandlerFunc(d.staffAlertDetail)),
	))
	mux.Handle("POST /api/v1/staff/alerts/{id}/reviews", authn.RequireSession(
		authz.RequireAny("alert.review")(http.HandlerFunc(d.staffAlertReview)),
	))
	mux.Handle("GET /api/v1/staff/cases", authn.RequireSession(
		authz.RequireAny("case.read.school", "alert.read.class")(http.HandlerFunc(d.staffCaseList)),
	))
	mux.Handle("GET /api/v1/staff/cases/{id}", authn.RequireSession(
		authz.RequireAny("case.read.school", "alert.read.class")(http.HandlerFunc(d.staffCaseDetail)),
	))
	mux.Handle("POST /api/v1/staff/cases/{id}/transitions", authn.RequireSession(
		authz.RequireAny("case.manage")(http.HandlerFunc(d.staffCaseTransition)),
	))
	mux.Handle("GET /api/v1/staff/dashboard/school", authn.RequireSession(
		authz.RequireAny("school.dashboard.read", "class.dashboard.read", "assessment.manage", "alert.read.school")(http.HandlerFunc(d.staffDashboardSchool)),
	))
	mux.Handle("GET /api/v1/staff/students/{studentId}/video-sessions", authn.RequireSession(
		authz.RequireAny("video.read.staff")(http.HandlerFunc(d.staffStudentVideoSessions)),
	))
	mux.Handle("GET /api/v1/staff/video-sessions/{id}/signals", authn.RequireSession(
		authz.RequireAny("video.read.staff")(http.HandlerFunc(d.staffVideoSignals)),
	))
	mux.Handle("GET /api/v1/counselor/video-sessions/{id}/signals", authn.RequireSession(
		authz.RequireAny("video.read.case")(http.HandlerFunc(d.counselorVideoSignals)),
	))
	mux.Handle("GET /api/v1/staff/video-clips/{clipId}/playback", authn.RequireSession(
		authz.RequireAny("video.read.staff")(http.HandlerFunc(d.staffVideoClipPlayback)),
	))

	mux.Handle("GET /api/v1/school/alerts", authn.RequireSession(
		authz.RequireAny("alert.read.school")(http.HandlerFunc(d.staffAlertList)),
	))
	mux.Handle("GET /api/v1/school/dashboard", authn.RequireSession(
		authz.RequireAny("school.dashboard.read")(http.HandlerFunc(d.staffDashboardSchool)),
	))
	mux.Handle("GET /api/v1/counselor/video-clips/{clipId}/playback", authn.RequireSession(
		authz.RequireAny("video.read.case")(http.HandlerFunc(d.counselorVideoClipPlayback)),
	))

	mux.HandleFunc("/", notFound)

	return httpx.Chain(mux,
		httpx.RequestID,
		httpx.Recover(d.Log),
		httpx.AccessLog(d.Log),
		httpx.SecurityHeaders,
		httpx.CORS(d.Config.AllowedOrigins),
		httpx.BodyLimit(d.Config.MaxBodyBytes),
		d.Auth.Authenticate,
	)
}

func notFound(w http.ResponseWriter, r *http.Request) {
	httpx.WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "接口不存在")
}
