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

const API_BASE = (import.meta.env.VITE_API_BASE as string | undefined) ?? "/api/v1";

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
  session: () => request<SessionInfo>("/auth/session"),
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
};
