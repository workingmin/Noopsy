export type DataSource = "api" | "demo";

export type ApiEnvelope<T> = {
  code: string;
  message: string;
  data: T;
  trace_id?: string;
};

export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  readonly traceId?: string;
  readonly details?: unknown;

  constructor(
    message: string,
    options: { status?: number; code?: string; traceId?: string; details?: unknown } = {},
  ) {
    super(message);
    this.name = "ApiError";
    this.status = options.status ?? 0;
    this.code = options.code ?? "NETWORK_ERROR";
    this.traceId = options.traceId;
    this.details = options.details;
  }
}

export type ClassCodeLoginInput = {
  school_code: string;
  class_code: string;
  student_name: string;
  task_id?: string;
};

export type ClassCodeLoginResult = {
  session_token: string;
  expires_at: string;
  student: { id: string; display_name: string; class_name: string };
  task: { id: string; status: string; deadline: string } | null;
};

export type SessionInfo = {
  terminal: string;
  terminal_name: string;
  source: string;
  subject: string;
  display_name: string;
  tenant_id: string;
  org_ids: string[];
  role: string;
  role_name: string;
  scope: string;
  amr: string[];
  issued_at: string;
  expires_at: string;
  permissions: string[];
};

export type StudentMe = {
  id: string;
  display_name: string;
  class_name: string | null;
  role: string;
  scope: string;
  tenant_id: string;
  org_ids: string[];
  expires_at: string;
  source: string;
};

export type InstrumentSummary = {
  id: string;
  code: string;
  name: string;
  version: string;
  item_count: number;
};

export type TaskProgress = {
  status: string;
  submitted_at: string | null;
};

export type AssessmentTask = {
  id: string;
  title: string;
  status: string;
  start_at: string;
  end_at: string;
  class_name?: string;
  instrument: InstrumentSummary;
  progress: TaskProgress;
};

export type AssessmentOption = {
  value: number;
  label: string;
};

export type AssessmentItem = {
  id: string;
  seq: number;
  dimension: string;
  stem: string;
  options: AssessmentOption[];
  reverse_scored: boolean;
  weight: number;
};

export type AssessmentTaskDetail = AssessmentTask & {
  items: AssessmentItem[];
};

export type AssessmentSessionSummary = {
  id: string;
  task_id: string;
  task_title: string;
  status: string;
  started_at: string;
  submitted_at: string | null;
  duration_seconds: number | null;
  instrument: InstrumentSummary;
};

export type AssessmentSessionDetail = AssessmentSessionSummary & {
  items: AssessmentItem[];
  answers: Record<string, unknown>;
  answered: number;
  total: number;
};

export type SaveAnswersResult = {
  saved: number;
  answered: number;
  total: number;
  client_seq: number;
  saved_at: string;
};

export type SubmitResult = {
  session_id: string;
  status: string;
  result_id: string;
  result_url: string;
  estimated_ready_at: string;
  total_score: number;
  risk_level: string;
  alert_id: string | null;
  alert_level: string | null;
};

export type StudentConsent = {
  id: string;
  consent_type: string;
  status: string;
  policy_version: string;
  scope: Record<string, unknown>;
  granted_at: string | null;
  expires_at: string | null;
  active: boolean;
};

export type VideoSessionCreateInput = {
  conversation_id?: string;
  capture_mode: "off" | "on_device" | "clip_upload";
  consent_id?: string;
  client?: { platform?: string; app_version?: string; device_class?: string };
};

export type VideoSessionCreateResult = {
  video_session_id: string;
  conversation_id: string;
  render_mode: string;
  status: string;
  avatar: Record<string, unknown>;
  capture: Record<string, unknown>;
  ice: unknown;
};

export type VideoSessionClosure = {
  video_session_id: string;
  status: string;
  ended_at: string;
  duration_seconds: number;
  signal_count: number;
  signal_coverage: number;
  quality_avg: number | null;
  analysis_status: string;
  summary_url: string;
};

export type AssessmentResult = {
  session_id: string;
  status: string;
  total_score: number;
  dimension_scores: Record<string, number>;
  risk_level: string;
  validity: Record<string, unknown>;
  scored_at: string;
  alert_id: string | null;
  alert_level: string | null;
};

export type DemoSessionResult = {
  persona: string;
  session_token: string;
  expires_at: string;
  terminal: string;
  role: string;
  scope: string;
  display_name: string;
  tenant_id: string;
};

export type PageMeta = {
  limit: number;
  next_cursor: string | null;
  has_more: boolean;
  total?: number | null;
};

export type ListPage<T> = {
  items: T[];
  page: PageMeta;
};

export type StaffAlertSummary = {
  id: string;
  student_id: string;
  student_name: string;
  class_name: string;
  source: string;
  level: string;
  status: string;
  score: number | null;
  sla_due_at: string;
  created_at: string;
  version: number;
  case_id: string | null;
  overdue: boolean;
};

export type StaffAlertEvent = {
  id: string;
  action: string;
  from_status: string | null;
  to_status: string;
  note?: string;
  actor_name: string | null;
  created_at: string;
};

export type StaffAlertDetail = StaffAlertSummary & {
  reasons: Array<Record<string, unknown>>;
  events: StaffAlertEvent[];
  case: { id: string; status: string; level: string; owner_name: string | null; version: number } | null;
};

export type AlertReviewInput = {
  decision: "exclude" | "confirm" | "escalate";
  disposition?: "self_help" | "refer_org" | "refer_medical" | "follow_up";
  reason: string;
  evidence_refs?: string[];
  assignee_id?: string;
};

export type AlertReviewResult = {
  alert_id: string;
  status: string;
  version: number;
  case_id: string | null;
  allowed_actions: string[];
};

export type StaffCaseSummary = {
  id: string;
  student_id: string;
  student_name: string;
  class_name: string;
  level: string;
  status: string;
  owner_name: string | null;
  opened_at: string;
  updated_at: string;
  version: number;
  alert_id: string;
};

export type StaffCaseAction = {
  id: string;
  action_type: string;
  occurred_at: string;
  visibility: string;
};

export type StaffCaseDetail = StaffCaseSummary & {
  actions: StaffCaseAction[];
};

export type CaseTransitionInput = {
  action: string;
  to_status: string;
  reason: string;
};

export type CaseTransitionResult = {
  case_id: string;
  status: string;
  version: number;
  allowed_actions: string[];
};

export type SchoolDashboard = {
  generated_at: string;
  school_id: string;
  totals: {
    students: number;
    targets: number;
    submitted: number;
    in_progress: number;
    pending: number;
    completion_rate: number;
    alerts_pending: number;
    alerts_overdue: number;
  };
  risk_levels: Record<string, number>;
  alert_levels: Record<string, number>;
  tasks: Array<{
    id: string;
    title: string;
    status: string;
    start_at: string;
    end_at: string;
    targets: number;
    submitted: number;
    completion_rate: number;
  }>;
};

const API_BASE = (import.meta.env.VITE_API_BASE as string | undefined) ?? "/api/v1";
const DEMO_KEY = (import.meta.env.VITE_DEMO_KEY as string | undefined) ?? "dev-demo-key";

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers);
  headers.set("Accept", "application/json");
  if (init.body !== undefined && !(init.body instanceof FormData)) {
    headers.set("Content-Type", "application/json");
  }

  let response: Response;
  try {
    response = await fetch(`${API_BASE}${path}`, {
      credentials: "include",
      ...init,
      headers,
    });
  } catch (error) {
    throw new ApiError("网络连接失败，请稍后重试", { details: error });
  }

  const text = await response.text();
  let envelope: ApiEnvelope<T> | null = null;
  if (text) {
    try {
      envelope = JSON.parse(text) as ApiEnvelope<T>;
    } catch {
      throw new ApiError("服务返回了无法解析的内容", {
        status: response.status,
        code: "INVALID_RESPONSE",
      });
    }
  }

  if (!response.ok || !envelope || envelope.code !== "OK") {
    throw new ApiError(envelope?.message || `请求失败（HTTP ${response.status}）`, {
      status: response.status,
      code: envelope?.code ?? "HTTP_ERROR",
      traceId: envelope?.trace_id,
      details: envelope?.data,
    });
  }

  return envelope.data;
}

function jsonBody(value: unknown): string {
  return JSON.stringify(value);
}

export const api = {
  session: (terminal?: string) =>
    request<SessionInfo>("/auth/session", terminal ? { headers: { "X-Terminal": terminal } } : {}),
  demoLogin: (persona: string, demoKey = DEMO_KEY) =>
    request<DemoSessionResult>("/auth/demo-sessions", {
      method: "POST",
      headers: { "X-Demo-Key": demoKey },
      body: jsonBody({ persona }),
    }),
  loginWithClassCode: (input: ClassCodeLoginInput) =>
    request<ClassCodeLoginResult>("/auth/class-code/sessions", {
      method: "POST",
      body: jsonBody(input),
    }),
  logout: () => request<null>("/auth/session", { method: "DELETE" }),
  studentMe: () => request<StudentMe>("/student/me"),
  listAssessmentTasks: () =>
    request<{ items: AssessmentTask[] }>("/student/assessment-tasks"),
  getAssessmentTask: (taskId: string) =>
    request<AssessmentTaskDetail>(`/student/assessment-tasks/${taskId}`),
  startAssessmentSession: (taskId: string) =>
    request<AssessmentSessionSummary>(`/student/assessment-tasks/${taskId}/sessions`, {
      method: "POST",
    }),
  getAssessmentSession: (sessionId: string) =>
    request<AssessmentSessionDetail>(`/student/assessment-sessions/${sessionId}`),
  saveAnswers: (
    sessionId: string,
    answers: Array<{ item_id: string; value: unknown }>,
    clientSeq: number,
  ) =>
    request<SaveAnswersResult>(`/student/assessment-sessions/${sessionId}/answers`, {
      method: "PATCH",
      body: jsonBody({ answers, client_seq: clientSeq }),
    }),
  submitAssessment: (
    sessionId: string,
    input: { submitted_at: string; duration_seconds: number; client_seq: number },
  ) =>
    request<SubmitResult>(`/student/assessment-sessions/${sessionId}/submissions`, {
      method: "POST",
      headers: { "Idempotency-Key": crypto.randomUUID() },
      body: jsonBody(input),
    }),
  getAssessmentResult: (sessionId: string) =>
    request<AssessmentResult>(`/student/assessment-sessions/${sessionId}/result`),
  listStudentConsents: (params: { consentType?: string; activeOnly?: boolean } = {}) => {
    const query = new URLSearchParams();
    if (params.consentType) query.set("consent_type", params.consentType);
    if (params.activeOnly) query.set("active_only", "true");
    const suffix = query.size > 0 ? `?${query.toString()}` : "";
    return request<{ items: StudentConsent[] }>(`/student/consents${suffix}`);
  },
  createVideoSession: (input: VideoSessionCreateInput) =>
    request<VideoSessionCreateResult>("/student/ai/video-sessions", {
      method: "POST",
      headers: { "Idempotency-Key": crypto.randomUUID() },
      body: jsonBody(input),
    }),
  closeVideoSession: (sessionId: string) =>
    request<VideoSessionClosure>(`/student/ai/video-sessions/${sessionId}/closures`, {
      method: "POST",
      headers: { "Idempotency-Key": crypto.randomUUID() },
      body: jsonBody({}),
    }),
  listStaffAlerts: (params: { status?: string; level?: string; limit?: number; cursor?: string } = {}) => {
    const query = new URLSearchParams();
    if (params.status) query.set("status", params.status);
    if (params.level) query.set("level", params.level);
    if (params.limit) query.set("limit", String(params.limit));
    if (params.cursor) query.set("cursor", params.cursor);
    const suffix = query.size > 0 ? `?${query.toString()}` : "";
    return request<ListPage<StaffAlertSummary>>(`/staff/alerts${suffix}`);
  },
  getStaffAlert: (id: string) => request<StaffAlertDetail>(`/staff/alerts/${id}`),
  reviewStaffAlert: (id: string, input: AlertReviewInput, version: number) =>
    request<AlertReviewResult>(`/staff/alerts/${id}/reviews`, {
      method: "POST",
      headers: {
        "If-Match": String(version),
        "Idempotency-Key": crypto.randomUUID(),
      },
      body: jsonBody(input),
    }),
  listStaffCases: (params: { status?: string; limit?: number; cursor?: string } = {}) => {
    const query = new URLSearchParams();
    if (params.status) query.set("status", params.status);
    if (params.limit) query.set("limit", String(params.limit));
    if (params.cursor) query.set("cursor", params.cursor);
    const suffix = query.size > 0 ? `?${query.toString()}` : "";
    return request<ListPage<StaffCaseSummary>>(`/staff/cases${suffix}`);
  },
  getStaffCase: (id: string) => request<StaffCaseDetail>(`/staff/cases/${id}`),
  transitionStaffCase: (id: string, input: CaseTransitionInput, version: number) =>
    request<CaseTransitionResult>(`/staff/cases/${id}/transitions`, {
      method: "POST",
      headers: {
        "If-Match": String(version),
        "Idempotency-Key": crypto.randomUUID(),
      },
      body: jsonBody(input),
    }),
  getSchoolDashboard: () => request<SchoolDashboard>("/staff/dashboard/school"),
  listSchoolAlerts: (params: { status?: string; limit?: number; cursor?: string } = {}) => {
    const query = new URLSearchParams();
    if (params.status) query.set("status", params.status);
    if (params.limit) query.set("limit", String(params.limit));
    if (params.cursor) query.set("cursor", params.cursor);
    const suffix = query.size > 0 ? `?${query.toString()}` : "";
    return request<ListPage<StaffAlertSummary>>(`/school/alerts${suffix}`);
  },
  getSchoolConsoleDashboard: () => request<SchoolDashboard>("/school/dashboard"),
};
