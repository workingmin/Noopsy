-- Noopsy TAP 心理援助系统 · 初始化迁移
-- 目标：PostgreSQL 16+
-- 内容：Schema、枚举域、业务表、索引、分区、触发器、RLS、基础字典
-- 说明：本脚本面向空库执行；生产环境请以 noopsy_owner 身份运行。

BEGIN;

CREATE SCHEMA IF NOT EXISTS app;
SET LOCAL search_path = app, public;

-- ---------------------------------------------------------------------------
-- 1. 枚举域
-- ---------------------------------------------------------------------------

CREATE DOMAIN app.tenant_type AS text
  CHECK (VALUE IN ('platform', 'district', 'school', 'provider'));
CREATE DOMAIN app.tenant_status AS text
  CHECK (VALUE IN ('active', 'suspended', 'closed'));
CREATE DOMAIN app.org_type AS text
  CHECK (VALUE IN ('district', 'school', 'grade', 'class'));
CREATE DOMAIN app.org_status AS text
  CHECK (VALUE IN ('active', 'inactive'));
CREATE DOMAIN app.account_status AS text
  CHECK (VALUE IN ('invited', 'active', 'disabled', 'locked'));
CREATE DOMAIN app.user_role_status AS text
  CHECK (VALUE IN ('active', 'inactive'));
CREATE DOMAIN app.data_scope AS text
  CHECK (VALUE IN ('self', 'class', 'school', 'district', 'org', 'tenant', 'platform'));
CREATE DOMAIN app.student_status AS text
  CHECK (VALUE IN ('active', 'transferred', 'graduated', 'archived'));
CREATE DOMAIN app.gender_type AS text
  CHECK (VALUE IN ('male', 'female', 'unknown'));
CREATE DOMAIN app.binding_status AS text
  CHECK (VALUE IN ('pending', 'verified', 'rejected', 'revoked'));
CREATE DOMAIN app.consent_type AS text
  CHECK (VALUE IN ('assessment', 'ai_dialog', 'counseling', 'data_export'));
CREATE DOMAIN app.consent_status AS text
  CHECK (VALUE IN ('pending', 'signed', 'revoked', 'expired'));
CREATE DOMAIN app.instrument_status AS text
  CHECK (VALUE IN ('draft', 'active', 'retired'));
CREATE DOMAIN app.task_status AS text
  CHECK (VALUE IN ('draft', 'scheduled', 'in_progress', 'closed', 'cancelled'));
CREATE DOMAIN app.target_status AS text
  CHECK (VALUE IN ('pending', 'in_progress', 'submitted', 'absent'));
CREATE DOMAIN app.session_status AS text
  CHECK (VALUE IN ('in_progress', 'submitted', 'scoring', 'scored', 'abandoned'));
CREATE DOMAIN app.risk_level AS text
  CHECK (VALUE IN ('green', 'yellow', 'orange', 'red'));
CREATE DOMAIN app.alert_source AS text
  CHECK (VALUE IN ('assessment', 'dialog', 'teacher_report', 'help_request', 'absence', 'letter'));
CREATE DOMAIN app.alert_level AS text
  CHECK (VALUE IN ('yellow', 'orange', 'red'));
CREATE DOMAIN app.alert_status AS text
  CHECK (VALUE IN ('pending_review', 'excluded', 'confirmed', 'escalated', 'closed'));
CREATE DOMAIN app.case_status AS text
  CHECK (VALUE IN ('self_help', 'retest', 'referred_org', 'referred_medical', 'serving', 'follow_up', 'closed'));
CREATE DOMAIN app.referral_target AS text
  CHECK (VALUE IN ('org', 'medical'));
CREATE DOMAIN app.referral_status AS text
  CHECK (VALUE IN ('created', 'accepted', 'serving', 'closed', 'rejected'));
CREATE DOMAIN app.crisis_status AS text
  CHECK (VALUE IN ('reported', 'acknowledged', 'handling', 'closed'));
CREATE DOMAIN app.letter_status AS text
  CHECK (VALUE IN ('submitted', 'replied', 'closed', 'escalated'));
CREATE DOMAIN app.provider_status AS text
  CHECK (VALUE IN ('pending', 'active', 'suspended'));
CREATE DOMAIN app.counselor_status AS text
  CHECK (VALUE IN ('pending', 'active', 'suspended', 'retired'));
CREATE DOMAIN app.qualification_status AS text
  CHECK (VALUE IN ('pending', 'approved', 'rejected', 'expired'));
CREATE DOMAIN app.order_status AS text
  CHECK (VALUE IN ('pending_dispatch', 'dispatched', 'pending_first_visit', 'in_service', 'no_show', 'closed', 'follow_up', 'archived', 'referred_medical', 'cancelled'));
CREATE DOMAIN app.order_priority AS text
  CHECK (VALUE IN ('normal', 'high', 'urgent'));
CREATE DOMAIN app.appointment_status AS text
  CHECK (VALUE IN ('booked', 'confirmed', 'completed', 'cancelled', 'no_show'));
CREATE DOMAIN app.service_session_status AS text
  CHECK (VALUE IN ('in_progress', 'completed', 'cancelled'));
CREATE DOMAIN app.attendance_status AS text
  CHECK (VALUE IN ('attended', 'no_show', 'late', 'cancelled'));
CREATE DOMAIN app.content_type AS text
  CHECK (VALUE IN ('article', 'course', 'exercise', 'script', 'resource'));
CREATE DOMAIN app.content_status AS text
  CHECK (VALUE IN ('draft', 'reviewing', 'approved', 'published', 'offline'));
CREATE DOMAIN app.release_status AS text
  CHECK (VALUE IN ('frozen', 'published', 'deprecated'));
CREATE DOMAIN app.review_result AS text
  CHECK (VALUE IN ('approved', 'rejected', 'needs_changes'));
CREATE DOMAIN app.notification_status AS text
  CHECK (VALUE IN ('queued', 'sending', 'sent', 'failed', 'read', 'cancelled'));
CREATE DOMAIN app.delivery_status AS text
  CHECK (VALUE IN ('pending', 'sent', 'delivered', 'failed', 'bounced'));
CREATE DOMAIN app.thread_status AS text
  CHECK (VALUE IN ('open', 'closed', 'archived'));
CREATE DOMAIN app.ai_conversation_status AS text
  CHECK (VALUE IN ('active', 'closed', 'handed_off', 'expired'));
CREATE DOMAIN app.ai_capability_status AS text
  CHECK (VALUE IN ('active', 'deprecated'));
CREATE DOMAIN app.ai_release_status AS text
  CHECK (VALUE IN ('draft', 'evaluating', 'canary', 'active', 'deprecated', 'rolled_back'));
CREATE DOMAIN app.export_status AS text
  CHECK (VALUE IN ('queued', 'running', 'succeeded', 'failed', 'expired'));
CREATE DOMAIN app.approval_type AS text
  CHECK (VALUE IN ('export', 'break_glass', 'qualification'));
CREATE DOMAIN app.approval_status AS text
  CHECK (VALUE IN ('pending', 'approved', 'rejected', 'expired'));
CREATE DOMAIN app.integration_status AS text
  CHECK (VALUE IN ('active', 'disabled', 'error'));
CREATE DOMAIN app.sync_status AS text
  CHECK (VALUE IN ('queued', 'running', 'succeeded', 'failed'));
CREATE DOMAIN app.outbox_status AS text
  CHECK (VALUE IN ('pending', 'published', 'failed'));
CREATE DOMAIN app.help_status AS text
  CHECK (VALUE IN ('submitted', 'acknowledged', 'handling', 'closed'));
CREATE DOMAIN app.key_status AS text
  CHECK (VALUE IN ('active', 'rotating', 'retired'));
CREATE DOMAIN app.submission_status AS text
  CHECK (VALUE IN ('draft', 'submitted', 'accepted', 'returned'));
CREATE DOMAIN app.supervision_task_status AS text
  CHECK (VALUE IN ('open', 'urged', 'closed'));
CREATE DOMAIN app.policy_task_status AS text
  CHECK (VALUE IN ('draft', 'published', 'closed'));

-- ---------------------------------------------------------------------------
-- 2. 租户与身份
-- ---------------------------------------------------------------------------

CREATE TABLE app.tenant (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  parent_id     uuid REFERENCES app.tenant(id),
  type          app.tenant_type NOT NULL,
  code          text NOT NULL,
  name          text NOT NULL,
  status        app.tenant_status NOT NULL DEFAULT 'active',
  region_code   text,
  timezone      text NOT NULL DEFAULT 'Asia/Shanghai',
  settings      jsonb NOT NULL DEFAULT '{}'::jsonb,
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now(),
  deleted_at    timestamptz,
  CONSTRAINT ck_tenant_parent CHECK (type = 'platform' AND parent_id IS NULL OR type <> 'platform')
);
CREATE UNIQUE INDEX uq_tenant_type_code ON app.tenant (type, code) WHERE deleted_at IS NULL;
CREATE INDEX idx_tenant_parent ON app.tenant (parent_id);

CREATE TABLE app.tenant_key (
  id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id       uuid NOT NULL REFERENCES app.tenant(id),
  purpose         text NOT NULL,
  algorithm       text NOT NULL,
  public_key      text,
  private_key_ref text NOT NULL,
  status          app.key_status NOT NULL DEFAULT 'active',
  valid_from      timestamptz NOT NULL DEFAULT now(),
  valid_to        timestamptz,
  created_at      timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT ck_key_purpose CHECK (purpose IN ('school_envelope', 'district_envelope', 'field_encryption')),
  CONSTRAINT ck_key_algorithm CHECK (algorithm IN ('SM2', 'SM4', 'AES-256-GCM')),
  CONSTRAINT ck_key_window CHECK (valid_to IS NULL OR valid_to > valid_from)
);
CREATE INDEX idx_tenant_key_active ON app.tenant_key (tenant_id, purpose, status);

CREATE TABLE app.org_unit (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id     uuid NOT NULL REFERENCES app.tenant(id),
  parent_id     uuid REFERENCES app.org_unit(id),
  type          app.org_type NOT NULL,
  code          text NOT NULL,
  name          text NOT NULL,
  stage         text,
  path          text NOT NULL,
  depth         integer NOT NULL DEFAULT 0,
  sort_order    integer NOT NULL DEFAULT 0,
  status        app.org_status NOT NULL DEFAULT 'active',
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_org_code UNIQUE (tenant_id, code),
  CONSTRAINT ck_org_path CHECK (path LIKE '/%')
);
CREATE INDEX idx_org_parent ON app.org_unit (tenant_id, parent_id);
CREATE INDEX idx_org_path ON app.org_unit (tenant_id, path text_pattern_ops);

CREATE TABLE app.user_account (
  id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id       uuid NOT NULL REFERENCES app.tenant(id),
  login_name      text,
  phone_hash      bytea,
  phone_enc       bytea,
  password_hash   text,
  display_name    text NOT NULL,
  status          app.account_status NOT NULL DEFAULT 'invited',
  mfa_enabled     boolean NOT NULL DEFAULT false,
  last_login_at   timestamptz,
  failed_attempts integer NOT NULL DEFAULT 0,
  locked_until    timestamptz,
  created_at      timestamptz NOT NULL DEFAULT now(),
  updated_at      timestamptz NOT NULL DEFAULT now(),
  deleted_at      timestamptz
);
CREATE UNIQUE INDEX uq_user_phone ON app.user_account (tenant_id, phone_hash)
  WHERE phone_hash IS NOT NULL AND deleted_at IS NULL;
CREATE UNIQUE INDEX uq_user_login ON app.user_account (tenant_id, login_name)
  WHERE login_name IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX idx_user_tenant_status ON app.user_account (tenant_id, status);

CREATE TABLE app.role (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   uuid REFERENCES app.tenant(id),
  code        text NOT NULL,
  name        text NOT NULL,
  scope_type  app.data_scope NOT NULL,
  is_system   boolean NOT NULL DEFAULT false,
  description text,
  created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX uq_role_system_code ON app.role (code) WHERE tenant_id IS NULL;
CREATE UNIQUE INDEX uq_role_tenant_code ON app.role (tenant_id, code) WHERE tenant_id IS NOT NULL;

CREATE TABLE app.permission (
  code        text PRIMARY KEY,
  name        text NOT NULL,
  domain      text NOT NULL,
  description text
);

CREATE TABLE app.role_permission (
  role_id          uuid NOT NULL REFERENCES app.role(id) ON DELETE CASCADE,
  permission_code  text NOT NULL REFERENCES app.permission(code) ON DELETE CASCADE,
  PRIMARY KEY (role_id, permission_code)
);

CREATE TABLE app.user_identity (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   uuid NOT NULL REFERENCES app.tenant(id),
  user_id     uuid NOT NULL REFERENCES app.user_account(id) ON DELETE CASCADE,
  provider    text NOT NULL,
  external_id text NOT NULL,
  union_id    text,
  meta        jsonb NOT NULL DEFAULT '{}'::jsonb,
  created_at  timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_identity_provider UNIQUE (provider, external_id)
);
CREATE INDEX idx_identity_user ON app.user_identity (user_id);

CREATE TABLE app.user_role (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   uuid NOT NULL REFERENCES app.tenant(id),
  user_id     uuid NOT NULL REFERENCES app.user_account(id) ON DELETE CASCADE,
  role_id     uuid NOT NULL REFERENCES app.role(id),
  org_unit_id uuid REFERENCES app.org_unit(id),
  data_scope  app.data_scope NOT NULL,
  status      app.user_role_status NOT NULL DEFAULT 'active',
  valid_from  timestamptz NOT NULL DEFAULT now(),
  valid_to    timestamptz,
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX uq_user_role_active ON app.user_role
  (user_id, role_id, coalesce(org_unit_id, '00000000-0000-0000-0000-000000000000'::uuid))
  WHERE status = 'active';
CREATE INDEX idx_user_role_user ON app.user_role (tenant_id, user_id, status);

CREATE TABLE app.student (
  id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id       uuid NOT NULL REFERENCES app.tenant(id),
  school_id       uuid NOT NULL REFERENCES app.tenant(id),
  org_unit_id     uuid NOT NULL REFERENCES app.org_unit(id),
  user_id         uuid REFERENCES app.user_account(id),
  student_no_hash bytea,
  student_no_enc  bytea,
  name_hash       bytea,
  name_enc        bytea NOT NULL,
  name_masked     text NOT NULL,
  gender          app.gender_type NOT NULL DEFAULT 'unknown',
  birth_date      date,
  enrollment_year integer,
  status          app.student_status NOT NULL DEFAULT 'active',
  created_at      timestamptz NOT NULL DEFAULT now(),
  updated_at      timestamptz NOT NULL DEFAULT now(),
  deleted_at      timestamptz
);
CREATE UNIQUE INDEX uq_student_no ON app.student (tenant_id, student_no_hash)
  WHERE student_no_hash IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX idx_student_org ON app.student (tenant_id, org_unit_id, status);
CREATE INDEX idx_student_name ON app.student (tenant_id, name_hash);

CREATE TABLE app.staff_profile (
  id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id        uuid NOT NULL REFERENCES app.tenant(id),
  school_id        uuid NOT NULL REFERENCES app.tenant(id),
  user_id          uuid NOT NULL REFERENCES app.user_account(id),
  employee_no_hash bytea,
  title            text,
  subjects         text[] NOT NULL DEFAULT '{}',
  status           app.account_status NOT NULL DEFAULT 'active',
  created_at       timestamptz NOT NULL DEFAULT now(),
  updated_at       timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_staff_user UNIQUE (user_id)
);
CREATE INDEX idx_staff_school ON app.staff_profile (tenant_id, school_id);

CREATE TABLE app.guardian_binding (
  id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id         uuid NOT NULL REFERENCES app.tenant(id),
  student_id        uuid NOT NULL REFERENCES app.student(id),
  guardian_user_id  uuid NOT NULL REFERENCES app.user_account(id),
  relation          text NOT NULL,
  status            app.binding_status NOT NULL DEFAULT 'pending',
  verified_by       uuid REFERENCES app.user_account(id),
  verified_at       timestamptz,
  invite_code_hash  bytea,
  created_at        timestamptz NOT NULL DEFAULT now(),
  updated_at        timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX uq_binding_active ON app.guardian_binding (student_id, guardian_user_id)
  WHERE status IN ('pending', 'verified');
CREATE INDEX idx_binding_guardian ON app.guardian_binding (guardian_user_id, status);

CREATE TABLE app.student_consent (
  id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id         uuid NOT NULL REFERENCES app.tenant(id),
  student_id        uuid NOT NULL REFERENCES app.student(id),
  guardian_user_id  uuid REFERENCES app.user_account(id),
  consent_type      app.consent_type NOT NULL,
  policy_version    text NOT NULL,
  status            app.consent_status NOT NULL DEFAULT 'pending',
  granted_at        timestamptz,
  revoked_at        timestamptz,
  evidence          jsonb NOT NULL DEFAULT '{}'::jsonb,
  created_at        timestamptz NOT NULL DEFAULT now(),
  updated_at        timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_consent_student ON app.student_consent (student_id, consent_type, status);

-- ---------------------------------------------------------------------------
-- 3. 测评与档案
-- ---------------------------------------------------------------------------

CREATE TABLE app.instrument (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id    uuid REFERENCES app.tenant(id),
  code         text NOT NULL,
  name         text NOT NULL,
  version      text NOT NULL,
  stage_scope  text[] NOT NULL DEFAULT '{}',
  item_count   integer NOT NULL DEFAULT 0,
  dimensions   jsonb NOT NULL DEFAULT '[]'::jsonb,
  scoring_rule jsonb NOT NULL DEFAULT '{}'::jsonb,
  norm         jsonb NOT NULL DEFAULT '{}'::jsonb,
  status       app.instrument_status NOT NULL DEFAULT 'draft',
  created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX uq_instrument_code_version ON app.instrument (coalesce(tenant_id, '00000000-0000-0000-0000-000000000000'::uuid), code, version);

CREATE TABLE app.instrument_item (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  instrument_id  uuid NOT NULL REFERENCES app.instrument(id) ON DELETE CASCADE,
  seq            integer NOT NULL,
  dimension      text NOT NULL,
  stem           text NOT NULL,
  options        jsonb NOT NULL DEFAULT '[]'::jsonb,
  reverse_scored boolean NOT NULL DEFAULT false,
  weight         numeric(6,3) NOT NULL DEFAULT 1,
  CONSTRAINT uq_item_seq UNIQUE (instrument_id, seq)
);

CREATE TABLE app.assessment_task (
  id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id       uuid NOT NULL REFERENCES app.tenant(id),
  school_id       uuid NOT NULL REFERENCES app.tenant(id),
  instrument_id   uuid NOT NULL REFERENCES app.instrument(id),
  title           text NOT NULL,
  scope           jsonb NOT NULL DEFAULT '{}'::jsonb,
  start_at        timestamptz NOT NULL,
  end_at          timestamptz NOT NULL,
  status          app.task_status NOT NULL DEFAULT 'draft',
  reminder_policy jsonb NOT NULL DEFAULT '{}'::jsonb,
  created_by      uuid REFERENCES app.user_account(id),
  created_at      timestamptz NOT NULL DEFAULT now(),
  updated_at      timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT ck_task_window CHECK (end_at > start_at)
);
CREATE INDEX idx_task_school_status ON app.assessment_task (tenant_id, school_id, status, start_at DESC);

CREATE TABLE app.assessment_task_target (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id      uuid NOT NULL REFERENCES app.tenant(id),
  task_id        uuid NOT NULL REFERENCES app.assessment_task(id) ON DELETE CASCADE,
  student_id     uuid NOT NULL REFERENCES app.student(id),
  org_unit_id    uuid NOT NULL REFERENCES app.org_unit(id),
  status         app.target_status NOT NULL DEFAULT 'pending',
  first_opened_at timestamptz,
  submitted_at   timestamptz,
  CONSTRAINT uq_task_target UNIQUE (task_id, student_id)
);
CREATE INDEX idx_task_target_progress ON app.assessment_task_target (task_id, status);

CREATE TABLE app.assessment_session (
  id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id          uuid NOT NULL REFERENCES app.tenant(id),
  task_id            uuid NOT NULL REFERENCES app.assessment_task(id),
  student_id         uuid NOT NULL REFERENCES app.student(id),
  status             app.session_status NOT NULL DEFAULT 'in_progress',
  started_at         timestamptz NOT NULL DEFAULT now(),
  submitted_at       timestamptz,
  duration_seconds   integer,
  validity           jsonb NOT NULL DEFAULT '{}'::jsonb,
  device_fingerprint text,
  ip_hash            bytea,
  version            integer NOT NULL DEFAULT 1,
  created_at         timestamptz NOT NULL DEFAULT now(),
  updated_at         timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_session_task_student UNIQUE (task_id, student_id)
);
CREATE INDEX idx_session_student ON app.assessment_session (tenant_id, student_id, created_at DESC);

CREATE TABLE app.assessment_answer (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   uuid NOT NULL REFERENCES app.tenant(id),
  session_id  uuid NOT NULL REFERENCES app.assessment_session(id) ON DELETE CASCADE,
  item_id     uuid NOT NULL REFERENCES app.instrument_item(id),
  raw_value   jsonb NOT NULL,
  score       numeric(8,3),
  answered_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_answer_item UNIQUE (session_id, item_id)
);

CREATE TABLE app.assessment_result (
  id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id        uuid NOT NULL REFERENCES app.tenant(id),
  session_id       uuid NOT NULL REFERENCES app.assessment_session(id),
  instrument_id    uuid NOT NULL REFERENCES app.instrument(id),
  total_score      numeric(8,2),
  dimension_scores jsonb NOT NULL DEFAULT '{}'::jsonb,
  risk_level       app.risk_level NOT NULL,
  validity         jsonb NOT NULL DEFAULT '{}'::jsonb,
  scoring_version  text NOT NULL,
  scored_at        timestamptz NOT NULL DEFAULT now(),
  created_at       timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_result_session UNIQUE (session_id)
);
CREATE INDEX idx_result_risk ON app.assessment_result (tenant_id, risk_level, scored_at DESC);

CREATE TABLE app.student_profile (
  id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id         uuid NOT NULL REFERENCES app.tenant(id),
  student_id        uuid NOT NULL REFERENCES app.student(id),
  risk_level        app.risk_level NOT NULL DEFAULT 'green',
  risk_updated_at   timestamptz,
  tags              text[] NOT NULL DEFAULT '{}',
  summary_enc       bytea,
  summary_dek_id    text,
  last_assessment_at timestamptz,
  updated_at        timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_profile_student UNIQUE (student_id)
);
CREATE INDEX idx_profile_risk ON app.student_profile (tenant_id, risk_level);

CREATE TABLE app.student_event (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id     uuid NOT NULL REFERENCES app.tenant(id),
  student_id    uuid NOT NULL REFERENCES app.student(id),
  event_type    text NOT NULL,
  ref_type      text NOT NULL,
  ref_id        uuid,
  occurred_at   timestamptz NOT NULL,
  visible_roles text[] NOT NULL DEFAULT '{}',
  summary       text,
  created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_event_student_time ON app.student_event (student_id, occurred_at DESC);
CREATE INDEX idx_event_tenant_time ON app.student_event (tenant_id, occurred_at DESC);

CREATE TABLE app.report (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id      uuid NOT NULL REFERENCES app.tenant(id),
  subject_type   text NOT NULL,
  subject_id     uuid NOT NULL,
  audience       text NOT NULL,
  version        integer NOT NULL DEFAULT 1,
  content        jsonb NOT NULL,
  ai_release_id  uuid,
  status         text NOT NULL DEFAULT 'ready',
  generated_at   timestamptz NOT NULL DEFAULT now(),
  expires_at     timestamptz,
  created_at     timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT ck_report_audience CHECK (audience IN ('student', 'guardian', 'staff', 'district'))
);
CREATE INDEX idx_report_subject ON app.report (subject_type, subject_id, audience, version DESC);

-- ---------------------------------------------------------------------------
-- 4. 预警与个案
-- ---------------------------------------------------------------------------

CREATE TABLE app.alert_rule (
  id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id  uuid REFERENCES app.tenant(id),
  code       text NOT NULL,
  name       text NOT NULL,
  source     app.alert_source NOT NULL,
  level      app.alert_level NOT NULL,
  condition  jsonb NOT NULL DEFAULT '{}'::jsonb,
  priority   integer NOT NULL DEFAULT 100,
  status     text NOT NULL DEFAULT 'active',
  version    integer NOT NULL DEFAULT 1,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX uq_alert_rule_code ON app.alert_rule (coalesce(tenant_id, '00000000-0000-0000-0000-000000000000'::uuid), code);

CREATE TABLE app.alert (
  id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id         uuid NOT NULL REFERENCES app.tenant(id),
  school_id         uuid NOT NULL REFERENCES app.tenant(id),
  student_id        uuid REFERENCES app.student(id),
  source            app.alert_source NOT NULL,
  rule_id           uuid REFERENCES app.alert_rule(id),
  level             app.alert_level NOT NULL,
  status            app.alert_status NOT NULL DEFAULT 'pending_review',
  assignee_id       uuid REFERENCES app.user_account(id),
  reviewed_at       timestamptz,
  score             numeric(6,2),
  reasons           jsonb NOT NULL DEFAULT '[]'::jsonb,
  first_detected_at timestamptz NOT NULL DEFAULT now(),
  sla_due_at        timestamptz NOT NULL,
  current_case_id   uuid,
  dedup_key         text,
  version           integer NOT NULL DEFAULT 1,
  created_at        timestamptz NOT NULL DEFAULT now(),
  updated_at        timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX uq_alert_active_dedup ON app.alert (tenant_id, dedup_key)
  WHERE dedup_key IS NOT NULL AND status IN ('pending_review', 'confirmed', 'escalated');
CREATE INDEX idx_alert_queue ON app.alert (tenant_id, level, status, sla_due_at);
CREATE INDEX idx_alert_assignee ON app.alert (tenant_id, assignee_id, status)
  WHERE assignee_id IS NOT NULL;
CREATE INDEX idx_alert_school ON app.alert (tenant_id, school_id, created_at DESC);
CREATE INDEX idx_alert_student ON app.alert (student_id, created_at DESC);

CREATE TABLE app.alert_event (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   uuid NOT NULL REFERENCES app.tenant(id),
  alert_id    uuid NOT NULL REFERENCES app.alert(id),
  from_status text,
  to_status   text NOT NULL,
  action      text NOT NULL,
  actor_id    uuid REFERENCES app.user_account(id),
  note        text,
  created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_alert_event_alert ON app.alert_event (alert_id, created_at);

CREATE TABLE app.help_request (
  id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id          uuid NOT NULL REFERENCES app.tenant(id),
  school_id          uuid NOT NULL REFERENCES app.tenant(id),
  student_id         uuid REFERENCES app.student(id),
  alert_id           uuid REFERENCES app.alert(id),
  source             text NOT NULL,
  scene              text NOT NULL,
  message_enc        bytea,
  message_dek_id     text,
  contact_preference text,
  location_hint      text,
  anonymous          boolean NOT NULL DEFAULT false,
  status             app.help_status NOT NULL DEFAULT 'submitted',
  created_at         timestamptz NOT NULL DEFAULT now(),
  updated_at         timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_help_alert UNIQUE (alert_id)
);
CREATE INDEX idx_help_school_status ON app.help_request (tenant_id, school_id, status, created_at DESC);

CREATE TABLE app.teacher_report (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id      uuid NOT NULL REFERENCES app.tenant(id),
  school_id      uuid NOT NULL REFERENCES app.tenant(id),
  student_id     uuid REFERENCES app.student(id),
  reporter_id    uuid NOT NULL REFERENCES app.user_account(id),
  category       text NOT NULL,
  content_enc    bytea NOT NULL,
  content_dek_id text NOT NULL,
  attachments    jsonb NOT NULL DEFAULT '[]'::jsonb,
  status         text NOT NULL DEFAULT 'submitted',
  alert_id       uuid REFERENCES app.alert(id),
  created_at     timestamptz NOT NULL DEFAULT now(),
  updated_at     timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT ck_teacher_report_status CHECK (status IN ('submitted', 'acknowledged', 'closed'))
);
CREATE INDEX idx_teacher_report_school ON app.teacher_report (tenant_id, school_id, status, created_at DESC);
CREATE INDEX idx_teacher_report_reporter ON app.teacher_report (reporter_id, created_at DESC);

CREATE TABLE app.case_file (
  id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id       uuid NOT NULL REFERENCES app.tenant(id),
  school_id       uuid NOT NULL REFERENCES app.tenant(id),
  student_id      uuid NOT NULL REFERENCES app.student(id),
  alert_id        uuid NOT NULL REFERENCES app.alert(id),
  level           app.alert_level NOT NULL,
  status          app.case_status NOT NULL,
  owner_user_id   uuid REFERENCES app.user_account(id),
  opened_at       timestamptz NOT NULL DEFAULT now(),
  closed_at       timestamptz,
  closure_reason  text,
  confidentiality text NOT NULL DEFAULT 'standard',
  version         integer NOT NULL DEFAULT 1,
  created_at      timestamptz NOT NULL DEFAULT now(),
  updated_at      timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_case_alert UNIQUE (alert_id),
  CONSTRAINT ck_case_confidentiality CHECK (confidentiality IN ('standard', 'restricted'))
);
CREATE INDEX idx_case_school_status ON app.case_file (tenant_id, school_id, status, updated_at DESC);
CREATE INDEX idx_case_student ON app.case_file (student_id, opened_at DESC);

CREATE TABLE app.case_action (
  id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id       uuid NOT NULL REFERENCES app.tenant(id),
  case_id         uuid NOT NULL REFERENCES app.case_file(id),
  action_type     text NOT NULL,
  actor_id        uuid REFERENCES app.user_account(id),
  occurred_at     timestamptz NOT NULL DEFAULT now(),
  content_enc     bytea,
  content_dek_id  text,
  attachments     jsonb NOT NULL DEFAULT '[]'::jsonb,
  visibility      text NOT NULL DEFAULT 'school',
  created_at      timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT ck_action_visibility CHECK (visibility IN ('school', 'district', 'platform'))
);
CREATE INDEX idx_case_action_case ON app.case_action (case_id, occurred_at);

CREATE TABLE app.case_meeting (
  id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id        uuid NOT NULL REFERENCES app.tenant(id),
  case_id          uuid NOT NULL REFERENCES app.case_file(id),
  scheduled_at     timestamptz NOT NULL,
  participants     jsonb NOT NULL DEFAULT '[]'::jsonb,
  conclusion_enc   bytea,
  conclusion_dek_id text,
  status           text NOT NULL DEFAULT 'scheduled',
  created_by       uuid REFERENCES app.user_account(id),
  created_at       timestamptz NOT NULL DEFAULT now(),
  updated_at       timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT ck_meeting_status CHECK (status IN ('scheduled', 'completed', 'cancelled'))
);
CREATE INDEX idx_meeting_case ON app.case_meeting (case_id, scheduled_at DESC);

CREATE TABLE app.case_referral (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id      uuid NOT NULL REFERENCES app.tenant(id),
  case_id        uuid NOT NULL REFERENCES app.case_file(id),
  target_type    app.referral_target NOT NULL,
  org_id         uuid,
  reason         text NOT NULL,
  urgency        app.order_priority NOT NULL DEFAULT 'normal',
  consent_id     uuid REFERENCES app.student_consent(id),
  status         app.referral_status NOT NULL DEFAULT 'created',
  external_ref   text,
  feedback_enc   bytea,
  feedback_dek_id text,
  created_at     timestamptz NOT NULL DEFAULT now(),
  updated_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_referral_case ON app.case_referral (case_id, created_at DESC);

CREATE TABLE app.crisis_event (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id      uuid NOT NULL REFERENCES app.tenant(id),
  district_id    uuid NOT NULL REFERENCES app.tenant(id),
  school_id      uuid NOT NULL REFERENCES app.tenant(id),
  case_id        uuid REFERENCES app.case_file(id),
  level          app.alert_level NOT NULL,
  occurred_at    timestamptz NOT NULL,
  reported_at    timestamptz,
  status         app.crisis_status NOT NULL DEFAULT 'reported',
  summary_enc    bytea,
  summary_dek_id text,
  report_to      jsonb NOT NULL DEFAULT '[]'::jsonb,
  created_at     timestamptz NOT NULL DEFAULT now(),
  updated_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_crisis_district_time ON app.crisis_event (district_id, occurred_at DESC);
CREATE INDEX idx_crisis_school_time ON app.crisis_event (tenant_id, school_id, occurred_at DESC);

CREATE TABLE app.duty_roster (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id      uuid NOT NULL REFERENCES app.tenant(id),
  roster_date    date NOT NULL,
  shift          text NOT NULL,
  user_id        uuid NOT NULL REFERENCES app.user_account(id),
  phone_enc      bytea,
  backup_user_id uuid REFERENCES app.user_account(id),
  created_at     timestamptz NOT NULL DEFAULT now(),
  updated_at     timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_roster_slot UNIQUE (tenant_id, roster_date, shift, user_id)
);

CREATE TABLE app.duty_escalation (
  id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id          uuid NOT NULL REFERENCES app.tenant(id),
  alert_id           uuid NOT NULL REFERENCES app.alert(id),
  level              app.alert_level NOT NULL,
  notified_user_id   uuid REFERENCES app.user_account(id),
  channel            text NOT NULL,
  sent_at            timestamptz,
  acknowledged_at    timestamptz,
  created_at         timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_escalation_alert ON app.duty_escalation (alert_id, created_at);

CREATE TABLE app.break_glass_grant (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id      uuid NOT NULL REFERENCES app.tenant(id),
  subject_type   text NOT NULL,
  subject_id     uuid NOT NULL,
  requester_id   uuid NOT NULL REFERENCES app.user_account(id),
  approver1_id   uuid NOT NULL REFERENCES app.user_account(id),
  approver2_id   uuid NOT NULL REFERENCES app.user_account(id),
  reason         text NOT NULL,
  scope          jsonb NOT NULL DEFAULT '{}'::jsonb,
  expires_at     timestamptz NOT NULL,
  status         app.approval_status NOT NULL DEFAULT 'pending',
  created_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_glass_subject ON app.break_glass_grant (subject_type, subject_id, status);

CREATE TABLE app.anonymous_letter (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id      uuid NOT NULL REFERENCES app.tenant(id),
  school_id      uuid NOT NULL REFERENCES app.tenant(id),
  student_id     uuid REFERENCES app.student(id),
  pseudonym      text NOT NULL,
  content_enc    bytea NOT NULL,
  content_dek_id text NOT NULL,
  risk_level     app.alert_level NOT NULL DEFAULT 'yellow',
  status         app.letter_status NOT NULL DEFAULT 'submitted',
  break_glass    boolean NOT NULL DEFAULT false,
  approval_id    uuid,
  created_at     timestamptz NOT NULL DEFAULT now(),
  updated_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_letter_school_status ON app.anonymous_letter (tenant_id, school_id, status, created_at DESC);

CREATE TABLE app.letter_reply (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id      uuid NOT NULL REFERENCES app.tenant(id),
  letter_id      uuid NOT NULL REFERENCES app.anonymous_letter(id) ON DELETE CASCADE,
  author_id      uuid NOT NULL REFERENCES app.user_account(id),
  content_enc    bytea NOT NULL,
  content_dek_id text NOT NULL,
  created_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_letter_reply_letter ON app.letter_reply (letter_id, created_at);

-- ---------------------------------------------------------------------------
-- 5. 咨询与履约
-- ---------------------------------------------------------------------------

CREATE TABLE app.provider_org (
  id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id        uuid NOT NULL REFERENCES app.tenant(id),
  name             text NOT NULL,
  credit_code      text NOT NULL,
  license_no       text,
  service_regions  text[] NOT NULL DEFAULT '{}',
  status           app.provider_status NOT NULL DEFAULT 'pending',
  contract_no      text,
  created_at       timestamptz NOT NULL DEFAULT now(),
  updated_at       timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_provider_credit UNIQUE (credit_code)
);

CREATE TABLE app.counselor (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id    uuid NOT NULL REFERENCES app.tenant(id),
  org_id       uuid NOT NULL REFERENCES app.provider_org(id),
  user_id      uuid NOT NULL REFERENCES app.user_account(id),
  name_enc     bytea NOT NULL,
  name_masked  text NOT NULL,
  cert_no_hash bytea,
  cert_type    text,
  specialties  text[] NOT NULL DEFAULT '{}',
  service_mode text[] NOT NULL DEFAULT '{}',
  status       app.counselor_status NOT NULL DEFAULT 'pending',
  rating       numeric(3,2),
  created_at   timestamptz NOT NULL DEFAULT now(),
  updated_at   timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_counselor_user UNIQUE (user_id)
);
CREATE INDEX idx_counselor_org ON app.counselor (tenant_id, org_id, status);

CREATE TABLE app.counselor_qualification (
  id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id         uuid NOT NULL REFERENCES app.tenant(id),
  counselor_id      uuid NOT NULL REFERENCES app.counselor(id),
  qualification_type text NOT NULL,
  cert_no_enc       bytea,
  issued_by         text,
  valid_from        date,
  valid_to          date,
  file_id           uuid,
  status            app.qualification_status NOT NULL DEFAULT 'pending',
  reviewed_by       uuid REFERENCES app.user_account(id),
  reviewed_at       timestamptz,
  created_at        timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_qualification_expiry ON app.counselor_qualification (status, valid_to);

CREATE TABLE app.counselor_availability (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id    uuid NOT NULL REFERENCES app.tenant(id),
  counselor_id uuid NOT NULL REFERENCES app.counselor(id),
  weekday      smallint NOT NULL,
  start_time   time NOT NULL,
  end_time     time NOT NULL,
  mode         text NOT NULL,
  capacity     integer NOT NULL DEFAULT 1,
  created_at   timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT ck_availability_weekday CHECK (weekday BETWEEN 1 AND 7),
  CONSTRAINT ck_availability_time CHECK (end_time > start_time)
);
CREATE INDEX idx_availability_counselor ON app.counselor_availability (counselor_id, weekday);

CREATE TABLE app.service_order (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id     uuid NOT NULL REFERENCES app.tenant(id),
  school_id     uuid NOT NULL REFERENCES app.tenant(id),
  case_id       uuid NOT NULL REFERENCES app.case_file(id),
  student_id    uuid NOT NULL REFERENCES app.student(id),
  org_id        uuid REFERENCES app.provider_org(id),
  counselor_id  uuid REFERENCES app.counselor(id),
  source        text NOT NULL DEFAULT 'manual',
  problem_type  text[] NOT NULL DEFAULT '{}',
  student_snapshot jsonb NOT NULL DEFAULT '{}'::jsonb,
  match_evidence jsonb NOT NULL DEFAULT '{}'::jsonb,
  risk_level    app.risk_level NOT NULL,
  status        app.order_status NOT NULL DEFAULT 'pending_dispatch',
  priority      app.order_priority NOT NULL DEFAULT 'normal',
  sla_due_at    timestamptz NOT NULL,
  accepted_at   timestamptz,
  closed_at     timestamptz,
  version       integer NOT NULL DEFAULT 1,
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_order_case UNIQUE (case_id),
  CONSTRAINT ck_order_source CHECK (source IN ('smart_match', 'manual', 'parent_booking'))
);
CREATE INDEX idx_order_queue ON app.service_order (status, priority, sla_due_at)
  WHERE status IN ('pending_dispatch', 'dispatched');
CREATE INDEX idx_order_org ON app.service_order (tenant_id, org_id, created_at DESC);

CREATE TABLE app.appointment (
  id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id        uuid NOT NULL REFERENCES app.tenant(id),
  order_id         uuid NOT NULL REFERENCES app.service_order(id),
  counselor_id     uuid NOT NULL REFERENCES app.counselor(id),
  scheduled_at     timestamptz NOT NULL,
  duration_minutes integer NOT NULL DEFAULT 50,
  mode             text NOT NULL,
  location         text,
  status           app.appointment_status NOT NULL DEFAULT 'booked',
  reschedule_count integer NOT NULL DEFAULT 0,
  created_at       timestamptz NOT NULL DEFAULT now(),
  updated_at       timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_appointment_counselor_time ON app.appointment (counselor_id, scheduled_at);
CREATE INDEX idx_appointment_order ON app.appointment (order_id, scheduled_at DESC);

CREATE TABLE app.service_session (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id      uuid NOT NULL REFERENCES app.tenant(id),
  order_id       uuid NOT NULL REFERENCES app.service_order(id),
  appointment_id uuid REFERENCES app.appointment(id),
  counselor_id   uuid NOT NULL REFERENCES app.counselor(id),
  seq            integer NOT NULL,
  started_at     timestamptz NOT NULL,
  ended_at       timestamptz,
  status         app.service_session_status NOT NULL DEFAULT 'in_progress',
  attendance     app.attendance_status,
  summary_enc    bytea,
  summary_dek_id text,
  created_at     timestamptz NOT NULL DEFAULT now(),
  updated_at     timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_session_seq UNIQUE (order_id, seq)
);
CREATE INDEX idx_service_session_order ON app.service_session (order_id, started_at DESC);

CREATE TABLE app.session_note (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id      uuid NOT NULL REFERENCES app.tenant(id),
  session_id     uuid NOT NULL REFERENCES app.service_session(id),
  author_id      uuid NOT NULL REFERENCES app.user_account(id),
  note_type      text NOT NULL,
  content_cipher bytea NOT NULL,
  content_dek_id text NOT NULL,
  content_hash   bytea NOT NULL,
  risk_level     app.alert_level,
  locked_at      timestamptz NOT NULL DEFAULT now(),
  created_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_note_session ON app.session_note (session_id, created_at);

CREATE TABLE app.follow_up (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id      uuid NOT NULL REFERENCES app.tenant(id),
  order_id       uuid NOT NULL REFERENCES app.service_order(id),
  session_id     uuid REFERENCES app.service_session(id),
  due_at         timestamptz NOT NULL,
  method         text NOT NULL,
  status         text NOT NULL DEFAULT 'pending',
  result         text,
  note_enc       bytea,
  note_dek_id    text,
  completed_at   timestamptz,
  created_at     timestamptz NOT NULL DEFAULT now(),
  updated_at     timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT ck_followup_status CHECK (status IN ('pending', 'completed', 'missed'))
);
CREATE INDEX idx_followup_due ON app.follow_up (status, due_at);

CREATE TABLE app.complaint (
  id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id         uuid NOT NULL REFERENCES app.tenant(id),
  order_id          uuid REFERENCES app.service_order(id),
  source            text NOT NULL,
  category          text NOT NULL,
  content_enc       bytea NOT NULL,
  content_dek_id    text NOT NULL,
  status            text NOT NULL DEFAULT 'open',
  sla_due_at        timestamptz NOT NULL,
  resolution_enc    bytea,
  resolution_dek_id text,
  created_at        timestamptz NOT NULL DEFAULT now(),
  updated_at        timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT ck_complaint_status CHECK (status IN ('open', 'responding', 'resolved', 'closed'))
);
CREATE INDEX idx_complaint_status ON app.complaint (status, sla_due_at);

CREATE TABLE app.supervision_record (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id      uuid NOT NULL REFERENCES app.tenant(id),
  counselor_id   uuid NOT NULL REFERENCES app.counselor(id),
  supervisor_id  uuid NOT NULL REFERENCES app.user_account(id),
  session_id     uuid REFERENCES app.service_session(id),
  content_enc    bytea,
  content_dek_id text,
  status         text NOT NULL DEFAULT 'scheduled',
  occurred_at    timestamptz NOT NULL,
  created_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_supervision_counselor ON app.supervision_record (counselor_id, occurred_at DESC);

CREATE TABLE app.service_metering (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id    uuid NOT NULL REFERENCES app.tenant(id),
  order_id     uuid NOT NULL REFERENCES app.service_order(id),
  session_id   uuid REFERENCES app.service_session(id),
  org_id       uuid NOT NULL REFERENCES app.provider_org(id),
  counselor_id uuid NOT NULL REFERENCES app.counselor(id),
  minutes      integer NOT NULL DEFAULT 0,
  modality     text NOT NULL,
  billable     boolean NOT NULL DEFAULT false,
  recorded_at  timestamptz NOT NULL DEFAULT now(),
  created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_metering_tenant_time ON app.service_metering (tenant_id, recorded_at DESC);
CREATE INDEX idx_metering_org_time ON app.service_metering (org_id, recorded_at DESC);

-- ---------------------------------------------------------------------------
-- 6. 内容与知识
-- ---------------------------------------------------------------------------

CREATE TABLE app.content (
  id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id          uuid REFERENCES app.tenant(id),
  type               app.content_type NOT NULL,
  title              text NOT NULL,
  summary            text,
  tags               text[] NOT NULL DEFAULT '{}',
  age_min            integer NOT NULL DEFAULT 12,
  age_max            integer NOT NULL DEFAULT 18,
  scene              text,
  status             app.content_status NOT NULL DEFAULT 'draft',
  current_release_id uuid,
  created_by         uuid REFERENCES app.user_account(id),
  created_at         timestamptz NOT NULL DEFAULT now(),
  updated_at         timestamptz NOT NULL DEFAULT now(),
  deleted_at         timestamptz,
  CONSTRAINT ck_content_age CHECK (age_max >= age_min)
);
CREATE INDEX idx_content_status_type ON app.content (status, type, age_min, age_max);
CREATE INDEX idx_content_tags ON app.content USING gin (tags);
CREATE INDEX idx_content_tenant ON app.content (tenant_id, status);

CREATE TABLE app.content_release (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   uuid REFERENCES app.tenant(id),
  content_id  uuid NOT NULL REFERENCES app.content(id) ON DELETE CASCADE,
  version     text NOT NULL,
  body_ref    text NOT NULL,
  body_hash   bytea NOT NULL,
  status      app.release_status NOT NULL DEFAULT 'frozen',
  review_id   uuid,
  published_at timestamptz,
  published_by uuid REFERENCES app.user_account(id),
  created_at  timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_release_version UNIQUE (content_id, version)
);

CREATE TABLE app.content_review (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   uuid REFERENCES app.tenant(id),
  content_id  uuid NOT NULL REFERENCES app.content(id),
  release_id  uuid NOT NULL REFERENCES app.content_release(id),
  reviewer_id uuid NOT NULL REFERENCES app.user_account(id),
  result      app.review_result NOT NULL,
  comments    text,
  risk_flags  text[] NOT NULL DEFAULT '{}',
  reviewed_at timestamptz NOT NULL DEFAULT now(),
  created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_review_release ON app.content_review (release_id, reviewed_at DESC);

CREATE TABLE app.content_asset (
  id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id        uuid NOT NULL REFERENCES app.tenant(id),
  content_id       uuid NOT NULL REFERENCES app.content(id) ON DELETE CASCADE,
  kind             text NOT NULL,
  object_key       text NOT NULL,
  mime             text NOT NULL,
  size_bytes       bigint NOT NULL DEFAULT 0,
  duration_seconds integer,
  created_at       timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_asset_content ON app.content_asset (content_id);

CREATE TABLE app.resource_directory (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id     uuid NOT NULL REFERENCES app.tenant(id),
  district_id   uuid NOT NULL REFERENCES app.tenant(id),
  type          text NOT NULL,
  name          text NOT NULL,
  address       text,
  phone         text,
  green_channel boolean NOT NULL DEFAULT false,
  service_hours text,
  location      jsonb NOT NULL DEFAULT '{}'::jsonb,
  status        text NOT NULL DEFAULT 'active',
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT ck_resource_type CHECK (type IN ('hospital', 'hotline', 'org', 'clinic'))
);
CREATE INDEX idx_resource_region ON app.resource_directory (district_id, type, status);

CREATE TABLE app.course_enrollment (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id    uuid NOT NULL REFERENCES app.tenant(id),
  user_id      uuid NOT NULL REFERENCES app.user_account(id),
  content_id   uuid NOT NULL REFERENCES app.content(id),
  role         text NOT NULL,
  progress     numeric(5,2) NOT NULL DEFAULT 0,
  status       text NOT NULL DEFAULT 'in_progress',
  started_at   timestamptz NOT NULL DEFAULT now(),
  completed_at timestamptz,
  created_at   timestamptz NOT NULL DEFAULT now(),
  updated_at   timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_enrollment_user_content UNIQUE (user_id, content_id),
  CONSTRAINT ck_enrollment_progress CHECK (progress BETWEEN 0 AND 100)
);
CREATE INDEX idx_enrollment_content ON app.course_enrollment (content_id, status);

CREATE TABLE app.mood_entry (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   uuid NOT NULL REFERENCES app.tenant(id),
  student_id  uuid NOT NULL REFERENCES app.student(id),
  mood        smallint NOT NULL,
  tags        text[] NOT NULL DEFAULT '{}',
  note_enc    bytea,
  note_dek_id text,
  recorded_at timestamptz NOT NULL DEFAULT now(),
  created_at  timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT ck_mood_score CHECK (mood BETWEEN 1 AND 5)
);
CREATE INDEX idx_mood_student_time ON app.mood_entry (student_id, recorded_at DESC);

CREATE TABLE app.program_checkin (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id      uuid NOT NULL REFERENCES app.tenant(id),
  enrollment_id  uuid NOT NULL REFERENCES app.course_enrollment(id) ON DELETE CASCADE,
  student_id     uuid NOT NULL REFERENCES app.student(id),
  checkin_date   date NOT NULL,
  content        jsonb NOT NULL DEFAULT '{}'::jsonb,
  note_enc       bytea,
  note_dek_id    text,
  created_at     timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_checkin_day UNIQUE (enrollment_id, checkin_date)
);
CREATE INDEX idx_checkin_student_time ON app.program_checkin (student_id, checkin_date DESC);

-- ---------------------------------------------------------------------------
-- 7. 通知、消息与 AI
-- ---------------------------------------------------------------------------

CREATE TABLE app.notification_template (
  id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id  uuid REFERENCES app.tenant(id),
  code       text NOT NULL,
  channel    text NOT NULL,
  title_tpl  text NOT NULL,
  body_tpl   text NOT NULL,
  severity   text NOT NULL DEFAULT 'normal',
  status     text NOT NULL DEFAULT 'active',
  version    integer NOT NULL DEFAULT 1,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT ck_template_channel CHECK (channel IN ('inapp', 'sms', 'voice', 'wechat', 'email')),
  CONSTRAINT ck_template_severity CHECK (severity IN ('normal', 'important', 'urgent'))
);
CREATE UNIQUE INDEX uq_template_code_channel ON app.notification_template
  (coalesce(tenant_id, '00000000-0000-0000-0000-000000000000'::uuid), code, channel);

CREATE TABLE app.notification (
  id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id         uuid NOT NULL REFERENCES app.tenant(id),
  recipient_user_id uuid NOT NULL REFERENCES app.user_account(id),
  template_code     text NOT NULL,
  severity          text NOT NULL DEFAULT 'normal',
  channels          text[] NOT NULL DEFAULT '{}',
  payload           jsonb NOT NULL DEFAULT '{}'::jsonb,
  status            app.notification_status NOT NULL DEFAULT 'queued',
  scheduled_at      timestamptz,
  sent_at           timestamptz,
  read_at           timestamptz,
  dedup_key         text,
  created_at        timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT ck_notification_severity CHECK (severity IN ('normal', 'important', 'urgent'))
);
CREATE INDEX idx_notification_inbox ON app.notification (recipient_user_id, status, created_at DESC);
CREATE UNIQUE INDEX uq_notification_dedup ON app.notification (tenant_id, dedup_key)
  WHERE dedup_key IS NOT NULL;

CREATE TABLE app.notification_delivery (
  id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id        uuid NOT NULL REFERENCES app.tenant(id),
  notification_id  uuid NOT NULL REFERENCES app.notification(id) ON DELETE CASCADE,
  channel          text NOT NULL,
  provider_msg_id  text,
  status           app.delivery_status NOT NULL DEFAULT 'pending',
  attempt          integer NOT NULL DEFAULT 1,
  error_code       text,
  sent_at          timestamptz,
  delivered_at     timestamptz,
  created_at       timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_delivery_notification ON app.notification_delivery (notification_id, channel);
CREATE INDEX idx_delivery_retry ON app.notification_delivery (status, attempt)
  WHERE status IN ('pending', 'failed');

CREATE TABLE app.message_thread (
  id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id        uuid NOT NULL REFERENCES app.tenant(id),
  school_id        uuid NOT NULL REFERENCES app.tenant(id),
  student_id       uuid NOT NULL REFERENCES app.student(id),
  type             text NOT NULL,
  subject          text,
  status           app.thread_status NOT NULL DEFAULT 'open',
  last_message_at  timestamptz,
  created_at       timestamptz NOT NULL DEFAULT now(),
  updated_at       timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT ck_thread_type CHECK (type IN ('home_school', 'guardian'))
);
CREATE INDEX idx_thread_school_time ON app.message_thread (tenant_id, school_id, last_message_at DESC);

CREATE TABLE app.message (
  id             uuid NOT NULL DEFAULT gen_random_uuid(),
  tenant_id      uuid NOT NULL REFERENCES app.tenant(id),
  thread_id      uuid NOT NULL REFERENCES app.message_thread(id),
  sender_id      uuid REFERENCES app.user_account(id),
  sender_role    text NOT NULL,
  content_enc    bytea NOT NULL,
  content_dek_id text NOT NULL,
  attachments    jsonb NOT NULL DEFAULT '[]'::jsonb,
  read_by        jsonb NOT NULL DEFAULT '[]'::jsonb,
  created_at     timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (id, created_at)
) PARTITION BY RANGE (created_at);
CREATE INDEX idx_message_thread_time ON app.message (thread_id, created_at DESC);

CREATE TABLE app.ai_capability (
  key           text PRIMARY KEY,
  name          text NOT NULL,
  input_schema  jsonb NOT NULL DEFAULT '{}'::jsonb,
  output_schema jsonb NOT NULL DEFAULT '{}'::jsonb,
  status        app.ai_capability_status NOT NULL DEFAULT 'active',
  created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE app.ai_release (
  id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  capability_key   text NOT NULL REFERENCES app.ai_capability(key),
  version          text NOT NULL,
  prompt_ref       text NOT NULL,
  model_policy     jsonb NOT NULL DEFAULT '{}'::jsonb,
  output_schema    jsonb NOT NULL DEFAULT '{}'::jsonb,
  safety_policy    jsonb NOT NULL DEFAULT '{}'::jsonb,
  eval_report      jsonb NOT NULL DEFAULT '{}'::jsonb,
  status           app.ai_release_status NOT NULL DEFAULT 'draft',
  canary_percent   integer NOT NULL DEFAULT 0,
  published_at     timestamptz,
  created_at       timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_ai_release_version UNIQUE (capability_key, version),
  CONSTRAINT ck_ai_canary CHECK (canary_percent BETWEEN 0 AND 100)
);

CREATE TABLE app.ai_conversation (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id      uuid NOT NULL REFERENCES app.tenant(id),
  user_id        uuid NOT NULL REFERENCES app.user_account(id),
  terminal       text NOT NULL,
  scene          text NOT NULL,
  capability_key text NOT NULL REFERENCES app.ai_capability(key),
  release_id     uuid NOT NULL REFERENCES app.ai_release(id),
  status         app.ai_conversation_status NOT NULL DEFAULT 'active',
  risk_level     app.risk_level,
  message_count  integer NOT NULL DEFAULT 0,
  started_at     timestamptz NOT NULL DEFAULT now(),
  ended_at       timestamptz,
  created_at     timestamptz NOT NULL DEFAULT now(),
  updated_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_ai_conv_user_time ON app.ai_conversation (tenant_id, user_id, created_at DESC);

CREATE TABLE app.ai_message (
  id              uuid NOT NULL DEFAULT gen_random_uuid(),
  tenant_id       uuid NOT NULL REFERENCES app.tenant(id),
  conversation_id uuid NOT NULL REFERENCES app.ai_conversation(id),
  seq             integer NOT NULL,
  role            text NOT NULL,
  content_enc     bytea NOT NULL,
  content_dek_id  text NOT NULL,
  risk_signal     jsonb NOT NULL DEFAULT '{}'::jsonb,
  tokens_in       integer NOT NULL DEFAULT 0,
  tokens_out      integer NOT NULL DEFAULT 0,
  latency_ms      integer,
  model_lane      text,
  created_at      timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (id, created_at),
  CONSTRAINT ck_ai_message_role CHECK (role IN ('user', 'assistant', 'system'))
) PARTITION BY RANGE (created_at);
CREATE INDEX idx_ai_message_conv_seq ON app.ai_message (conversation_id, seq);
CREATE INDEX idx_ai_message_tenant_time ON app.ai_message (tenant_id, created_at DESC);

CREATE TABLE app.ai_usage_daily (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id      uuid NOT NULL REFERENCES app.tenant(id),
  capability_key text NOT NULL REFERENCES app.ai_capability(key),
  release_id     uuid NOT NULL REFERENCES app.ai_release(id),
  day            date NOT NULL,
  calls          integer NOT NULL DEFAULT 0,
  tokens_in      bigint NOT NULL DEFAULT 0,
  tokens_out     bigint NOT NULL DEFAULT 0,
  cost           numeric(12,4) NOT NULL DEFAULT 0,
  failures       integer NOT NULL DEFAULT 0,
  created_at     timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_usage_day UNIQUE (tenant_id, capability_key, day)
);

CREATE TABLE app.tenant_ai_policy (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id      uuid NOT NULL REFERENCES app.tenant(id),
  capability_key text NOT NULL REFERENCES app.ai_capability(key),
  lane           text NOT NULL DEFAULT 'standard',
  daily_quota    integer NOT NULL DEFAULT 0,
  enabled        boolean NOT NULL DEFAULT true,
  updated_at     timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_tenant_ai_policy UNIQUE (tenant_id, capability_key),
  CONSTRAINT ck_ai_lane CHECK (lane IN ('fast', 'standard', 'economy'))
);

-- ---------------------------------------------------------------------------
-- 8. 运营、集成与审计
-- ---------------------------------------------------------------------------

CREATE TABLE app.metric_snapshot (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id    uuid NOT NULL REFERENCES app.tenant(id),
  scope_type   text NOT NULL,
  scope_id     uuid NOT NULL,
  metric_code  text NOT NULL,
  period_type  text NOT NULL,
  period_start date NOT NULL,
  value        numeric(14,4) NOT NULL,
  dimensions   jsonb NOT NULL DEFAULT '{}'::jsonb,
  computed_at  timestamptz NOT NULL DEFAULT now(),
  created_at   timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_metric_scope_period UNIQUE (tenant_id, scope_type, scope_id, metric_code, period_type, period_start)
);
CREATE INDEX idx_metric_lookup ON app.metric_snapshot (tenant_id, metric_code, period_start DESC);

CREATE TABLE app.approval_request (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id     uuid NOT NULL REFERENCES app.tenant(id),
  type          app.approval_type NOT NULL,
  subject_type  text NOT NULL,
  subject_id    uuid NOT NULL,
  requester_id  uuid NOT NULL REFERENCES app.user_account(id),
  approvers     jsonb NOT NULL DEFAULT '[]'::jsonb,
  status        app.approval_status NOT NULL DEFAULT 'pending',
  decided_at    timestamptz,
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_approval_status ON app.approval_request (tenant_id, type, status, created_at DESC);

CREATE TABLE app.report_export (
  id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id       uuid NOT NULL REFERENCES app.tenant(id),
  requester_id    uuid NOT NULL REFERENCES app.user_account(id),
  resource        text NOT NULL,
  scope           jsonb NOT NULL DEFAULT '{}'::jsonb,
  filters         jsonb NOT NULL DEFAULT '{}'::jsonb,
  format          text NOT NULL DEFAULT 'csv',
  status          app.export_status NOT NULL DEFAULT 'queued',
  approval_id     uuid REFERENCES app.approval_request(id),
  file_object_key text,
  row_count       bigint,
  expires_at      timestamptz,
  created_at      timestamptz NOT NULL DEFAULT now(),
  updated_at      timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT ck_export_format CHECK (format IN ('csv', 'xlsx', 'json')),
  CONSTRAINT ck_export_status CHECK (status IN ('queued', 'running', 'succeeded', 'failed', 'expired'))
);
CREATE INDEX idx_export_tenant_time ON app.report_export (tenant_id, created_at DESC);
CREATE INDEX idx_export_pending ON app.report_export (status) WHERE status IN ('queued', 'running');

CREATE TABLE app.audit_log (
  id            uuid NOT NULL DEFAULT gen_random_uuid(),
  tenant_id     uuid NOT NULL REFERENCES app.tenant(id),
  actor_id      uuid REFERENCES app.user_account(id),
  actor_role    text,
  terminal      text NOT NULL,
  action        text NOT NULL,
  resource_type text NOT NULL,
  resource_id   uuid,
  before_digest bytea,
  after_digest  bytea,
  ip_hash       bytea,
  ua            text,
  trace_id      text,
  access_reason text,
  created_at    timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (id, created_at)
) PARTITION BY RANGE (created_at);
CREATE INDEX idx_audit_tenant_time ON app.audit_log (tenant_id, created_at DESC);
CREATE INDEX idx_audit_actor_time ON app.audit_log (actor_id, created_at DESC);
CREATE INDEX idx_audit_resource ON app.audit_log (resource_type, resource_id, created_at DESC);

CREATE TABLE app.import_job (
  id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id       uuid NOT NULL REFERENCES app.tenant(id),
  job_type        text NOT NULL,
  file_object_key text,
  status          app.sync_status NOT NULL DEFAULT 'queued',
  stats           jsonb NOT NULL DEFAULT '{}'::jsonb,
  errors          jsonb NOT NULL DEFAULT '[]'::jsonb,
  requested_by    uuid REFERENCES app.user_account(id),
  created_at      timestamptz NOT NULL DEFAULT now(),
  finished_at     timestamptz,
  CONSTRAINT ck_import_type CHECK (job_type IN ('user_import', 'student_import', 'teacher_import', 'org_sync'))
);
CREATE INDEX idx_import_tenant_time ON app.import_job (tenant_id, created_at DESC);

CREATE TABLE app.submission (
  id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id       uuid NOT NULL REFERENCES app.tenant(id),
  district_id     uuid NOT NULL REFERENCES app.tenant(id),
  type            text NOT NULL,
  crisis_event_id uuid REFERENCES app.crisis_event(id),
  period_start    date,
  period_end      date,
  payload         jsonb NOT NULL DEFAULT '{}'::jsonb,
  status          app.submission_status NOT NULL DEFAULT 'draft',
  submitted_by    uuid REFERENCES app.user_account(id),
  submitted_at    timestamptz,
  reviewed_by     uuid REFERENCES app.user_account(id),
  reviewed_at     timestamptz,
  comment         text,
  created_at      timestamptz NOT NULL DEFAULT now(),
  updated_at      timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT ck_submission_type CHECK (type IN ('crisis_event', 'monthly_stats', 'special')),
  CONSTRAINT ck_submission_period CHECK (period_end IS NULL OR period_start IS NULL OR period_end >= period_start)
);
CREATE INDEX idx_submission_school ON app.submission (tenant_id, status, created_at DESC);
CREATE INDEX idx_submission_district ON app.submission (district_id, status, created_at DESC);

CREATE TABLE app.district_supervision (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   uuid NOT NULL REFERENCES app.tenant(id),
  school_id   uuid NOT NULL REFERENCES app.tenant(id),
  title       text NOT NULL,
  content     text,
  due_at      timestamptz NOT NULL,
  status      app.supervision_task_status NOT NULL DEFAULT 'open',
  created_by  uuid REFERENCES app.user_account(id),
  closed_at   timestamptz,
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_supervision_school_status ON app.district_supervision (school_id, status, due_at);
CREATE INDEX idx_supervision_district ON app.district_supervision (tenant_id, status, due_at);

CREATE TABLE app.policy_task (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   uuid NOT NULL REFERENCES app.tenant(id),
  title       text NOT NULL,
  description text,
  scope       jsonb NOT NULL DEFAULT '{}'::jsonb,
  due_at      timestamptz,
  status      app.policy_task_status NOT NULL DEFAULT 'draft',
  created_by  uuid REFERENCES app.user_account(id),
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_policy_task_district ON app.policy_task (tenant_id, status, created_at DESC);

CREATE TABLE app.quality_review (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id   uuid NOT NULL REFERENCES app.tenant(id),
  order_id    uuid REFERENCES app.service_order(id),
  session_id  uuid REFERENCES app.service_session(id),
  reviewer_id uuid NOT NULL REFERENCES app.user_account(id),
  review_type text NOT NULL,
  score       numeric(4,2),
  findings    text,
  status      text NOT NULL DEFAULT 'completed',
  created_at  timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT ck_quality_type CHECK (review_type IN ('sla', 'complaint', 'random', 'followup')),
  CONSTRAINT ck_quality_status CHECK (status IN ('pending', 'completed', 'void'))
);
CREATE INDEX idx_quality_tenant_time ON app.quality_review (tenant_id, created_at DESC);

CREATE TABLE app.integration_account (
  id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id  uuid NOT NULL REFERENCES app.tenant(id),
  provider   text NOT NULL,
  name       text NOT NULL,
  config     jsonb NOT NULL DEFAULT '{}'::jsonb,
  secret_ref text,
  status     app.integration_status NOT NULL DEFAULT 'active',
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_integration_provider UNIQUE (tenant_id, provider)
);

CREATE TABLE app.integration_sync_log (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id      uuid NOT NULL REFERENCES app.tenant(id),
  integration_id uuid NOT NULL REFERENCES app.integration_account(id),
  direction      text NOT NULL,
  resource       text NOT NULL,
  cursor         text,
  status         app.sync_status NOT NULL DEFAULT 'queued',
  stats          jsonb NOT NULL DEFAULT '{}'::jsonb,
  error_code     text,
  started_at     timestamptz,
  finished_at    timestamptz,
  created_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_sync_integration_time ON app.integration_sync_log (integration_id, created_at DESC);

CREATE TABLE app.outbox_event (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id      uuid NOT NULL REFERENCES app.tenant(id),
  event_type     text NOT NULL,
  aggregate_type text NOT NULL,
  aggregate_id   uuid NOT NULL,
  payload        jsonb NOT NULL DEFAULT '{}'::jsonb,
  status         app.outbox_status NOT NULL DEFAULT 'pending',
  attempts       integer NOT NULL DEFAULT 0,
  available_at   timestamptz NOT NULL DEFAULT now(),
  created_at     timestamptz NOT NULL DEFAULT now(),
  published_at   timestamptz
);
CREATE INDEX idx_outbox_pending ON app.outbox_event (status, available_at)
  WHERE status IN ('pending', 'failed');

-- ---------------------------------------------------------------------------
-- 9. 延迟外键（解决相互引用）
-- ---------------------------------------------------------------------------

ALTER TABLE app.alert
  ADD CONSTRAINT fk_alert_current_case FOREIGN KEY (current_case_id) REFERENCES app.case_file(id);
ALTER TABLE app.anonymous_letter
  ADD CONSTRAINT fk_letter_approval FOREIGN KEY (approval_id) REFERENCES app.break_glass_grant(id);
ALTER TABLE app.case_referral
  ADD CONSTRAINT fk_referral_org FOREIGN KEY (org_id) REFERENCES app.provider_org(id);
ALTER TABLE app.content_release
  ADD CONSTRAINT fk_release_review FOREIGN KEY (review_id) REFERENCES app.content_review(id);
ALTER TABLE app.content
  ADD CONSTRAINT fk_content_current_release FOREIGN KEY (current_release_id) REFERENCES app.content_release(id);
ALTER TABLE app.report
  ADD CONSTRAINT fk_report_ai_release FOREIGN KEY (ai_release_id) REFERENCES app.ai_release(id);

-- ---------------------------------------------------------------------------
-- 10. 分区
-- ---------------------------------------------------------------------------

DO $$
DECLARE
  m date;
  t text;
BEGIN
  FOREACH t IN ARRAY ARRAY['audit_log', 'ai_message', 'message'] LOOP
    FOR m IN SELECT generate_series(date '2026-12-01', date '2027-06-01', interval '1 month')::date LOOP
      EXECUTE format(
        'CREATE TABLE IF NOT EXISTS app.%I PARTITION OF app.%I FOR VALUES FROM (%L) TO (%L)',
        t || '_' || to_char(m, 'YYYYMM'), t, m, (m + interval '1 month')::date
      );
    END LOOP;
    EXECUTE format('CREATE TABLE IF NOT EXISTS app.%I PARTITION OF app.%I DEFAULT', t || '_default', t);
  END LOOP;
END $$;

-- ---------------------------------------------------------------------------
-- 11. 触发器
-- ---------------------------------------------------------------------------

CREATE FUNCTION app.touch_updated_at() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
END $$;

DO $$
DECLARE
  r record;
BEGIN
  FOR r IN
    SELECT c.oid::regclass AS tbl
    FROM pg_class c
    JOIN pg_namespace n ON n.oid = c.relnamespace
    WHERE n.nspname = 'app'
      AND c.relkind IN ('r', 'p')
      AND NOT c.relispartition
      AND EXISTS (
        SELECT 1 FROM information_schema.columns col
        WHERE col.table_schema = 'app'
          AND col.table_name = c.relname
          AND col.column_name = 'updated_at'
      )
  LOOP
    EXECUTE format('DROP TRIGGER IF EXISTS trg_touch_updated_at ON %s', r.tbl);
    EXECUTE format(
      'CREATE TRIGGER trg_touch_updated_at BEFORE UPDATE ON %s FOR EACH ROW EXECUTE FUNCTION app.touch_updated_at()',
      r.tbl
    );
  END LOOP;
END $$;

CREATE FUNCTION app.reject_mutation() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
  RAISE EXCEPTION 'append-only table: %', TG_TABLE_NAME USING ERRCODE = '55000';
END $$;

CREATE TRIGGER trg_append_only BEFORE UPDATE OR DELETE ON app.audit_log
  FOR EACH ROW EXECUTE FUNCTION app.reject_mutation();
CREATE TRIGGER trg_append_only BEFORE UPDATE OR DELETE ON app.alert_event
  FOR EACH ROW EXECUTE FUNCTION app.reject_mutation();
CREATE TRIGGER trg_append_only BEFORE UPDATE OR DELETE ON app.case_action
  FOR EACH ROW EXECUTE FUNCTION app.reject_mutation();
CREATE TRIGGER trg_append_only BEFORE UPDATE OR DELETE ON app.session_note
  FOR EACH ROW EXECUTE FUNCTION app.reject_mutation();
CREATE TRIGGER trg_append_only BEFORE UPDATE OR DELETE ON app.ai_message
  FOR EACH ROW EXECUTE FUNCTION app.reject_mutation();
CREATE TRIGGER trg_append_only BEFORE UPDATE OR DELETE ON app.message
  FOR EACH ROW EXECUTE FUNCTION app.reject_mutation();

-- ---------------------------------------------------------------------------
-- 12. 行级安全
-- ---------------------------------------------------------------------------

CREATE FUNCTION app.current_tenant() RETURNS uuid
LANGUAGE sql STABLE AS $$
  SELECT nullif(current_setting('app.tenant_id', true), '')::uuid
$$;

CREATE FUNCTION app.tenant_scope() RETURNS text
LANGUAGE sql STABLE AS $$
  SELECT coalesce(nullif(current_setting('app.tenant_scope', true), ''), 'self')
$$;

CREATE FUNCTION app.can_access_tenant(target uuid) RETURNS boolean
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = app, pg_temp AS $$
  SELECT target = app.current_tenant()
      OR (
        app.tenant_scope() = 'district'
        AND EXISTS (
          SELECT 1 FROM app.tenant ct
          WHERE ct.id = app.current_tenant() AND ct.type = 'district'
        )
        AND EXISTS (
          SELECT 1 FROM app.tenant t
          WHERE t.id = target AND t.parent_id = app.current_tenant()
        )
      )
$$;

ALTER TABLE app.tenant ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_self_or_child ON app.tenant
  USING (id = app.current_tenant() OR parent_id = app.current_tenant())
  WITH CHECK (id = app.current_tenant() OR parent_id = app.current_tenant());

DO $$
DECLARE
  r record;
BEGIN
  FOR r IN
    SELECT c.oid::regclass AS tbl
    FROM pg_class c
    JOIN pg_namespace n ON n.oid = c.relnamespace
    WHERE n.nspname = 'app'
      AND c.relkind IN ('r', 'p')
      AND NOT c.relispartition
      AND EXISTS (
        SELECT 1 FROM information_schema.columns col
        WHERE col.table_schema = 'app'
          AND col.table_name = c.relname
          AND col.column_name = 'tenant_id'
          AND col.is_nullable = 'NO'
      )
  LOOP
    EXECUTE format('ALTER TABLE %s ENABLE ROW LEVEL SECURITY', r.tbl);
    EXECUTE format('DROP POLICY IF EXISTS tenant_isolation ON %s', r.tbl);
    EXECUTE format(
      'CREATE POLICY tenant_isolation ON %s USING (app.can_access_tenant(tenant_id)) WITH CHECK (app.can_access_tenant(tenant_id))',
      r.tbl
    );
  END LOOP;
END $$;

ALTER TABLE app.instrument ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_or_global ON app.instrument
  USING (tenant_id IS NULL OR app.can_access_tenant(tenant_id))
  WITH CHECK (tenant_id IS NULL OR app.can_access_tenant(tenant_id));

ALTER TABLE app.role ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_or_global ON app.role
  USING (tenant_id IS NULL OR app.can_access_tenant(tenant_id))
  WITH CHECK (tenant_id IS NULL OR app.can_access_tenant(tenant_id));

ALTER TABLE app.alert_rule ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_or_global ON app.alert_rule
  USING (tenant_id IS NULL OR app.can_access_tenant(tenant_id))
  WITH CHECK (tenant_id IS NULL OR app.can_access_tenant(tenant_id));

ALTER TABLE app.content ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_or_global ON app.content
  USING (tenant_id IS NULL OR app.can_access_tenant(tenant_id))
  WITH CHECK (tenant_id IS NULL OR app.can_access_tenant(tenant_id));

ALTER TABLE app.content_release ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_or_global ON app.content_release
  USING (tenant_id IS NULL OR app.can_access_tenant(tenant_id))
  WITH CHECK (tenant_id IS NULL OR app.can_access_tenant(tenant_id));

ALTER TABLE app.content_review ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_or_global ON app.content_review
  USING (tenant_id IS NULL OR app.can_access_tenant(tenant_id))
  WITH CHECK (tenant_id IS NULL OR app.can_access_tenant(tenant_id));

ALTER TABLE app.notification_template ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_or_global ON app.notification_template
  USING (tenant_id IS NULL OR app.can_access_tenant(tenant_id))
  WITH CHECK (tenant_id IS NULL OR app.can_access_tenant(tenant_id));

-- 机构侧访问：订单与履约数据归属学校租户，机构按 org_id 读取与写入
CREATE POLICY provider_order_access ON app.service_order
  USING (EXISTS (
    SELECT 1 FROM app.provider_org po
    WHERE po.id = org_id AND po.tenant_id = app.current_tenant()
  ))
  WITH CHECK (EXISTS (
    SELECT 1 FROM app.provider_org po
    WHERE po.id = org_id AND po.tenant_id = app.current_tenant()
  ));

CREATE POLICY provider_access ON app.appointment
  USING (EXISTS (
    SELECT 1 FROM app.service_order o
    JOIN app.provider_org po ON po.id = o.org_id
    WHERE o.id = order_id AND po.tenant_id = app.current_tenant()
  ))
  WITH CHECK (EXISTS (
    SELECT 1 FROM app.service_order o
    JOIN app.provider_org po ON po.id = o.org_id
    WHERE o.id = order_id AND po.tenant_id = app.current_tenant()
  ));

CREATE POLICY provider_access ON app.service_session
  USING (EXISTS (
    SELECT 1 FROM app.service_order o
    JOIN app.provider_org po ON po.id = o.org_id
    WHERE o.id = order_id AND po.tenant_id = app.current_tenant()
  ))
  WITH CHECK (EXISTS (
    SELECT 1 FROM app.service_order o
    JOIN app.provider_org po ON po.id = o.org_id
    WHERE o.id = order_id AND po.tenant_id = app.current_tenant()
  ));

CREATE POLICY provider_access ON app.session_note
  USING (EXISTS (
    SELECT 1 FROM app.service_session s
    JOIN app.service_order o ON o.id = s.order_id
    JOIN app.provider_org po ON po.id = o.org_id
    WHERE s.id = session_id AND po.tenant_id = app.current_tenant()
  ))
  WITH CHECK (EXISTS (
    SELECT 1 FROM app.service_session s
    JOIN app.service_order o ON o.id = s.order_id
    JOIN app.provider_org po ON po.id = o.org_id
    WHERE s.id = session_id AND po.tenant_id = app.current_tenant()
  ));

CREATE POLICY provider_access ON app.follow_up
  USING (EXISTS (
    SELECT 1 FROM app.service_order o
    JOIN app.provider_org po ON po.id = o.org_id
    WHERE o.id = order_id AND po.tenant_id = app.current_tenant()
  ))
  WITH CHECK (EXISTS (
    SELECT 1 FROM app.service_order o
    JOIN app.provider_org po ON po.id = o.org_id
    WHERE o.id = order_id AND po.tenant_id = app.current_tenant()
  ));

CREATE POLICY provider_access ON app.complaint
  USING (EXISTS (
    SELECT 1 FROM app.service_order o
    JOIN app.provider_org po ON po.id = o.org_id
    WHERE o.id = order_id AND po.tenant_id = app.current_tenant()
  ))
  WITH CHECK (EXISTS (
    SELECT 1 FROM app.service_order o
    JOIN app.provider_org po ON po.id = o.org_id
    WHERE o.id = order_id AND po.tenant_id = app.current_tenant()
  ));

CREATE POLICY provider_access ON app.service_metering
  USING (EXISTS (
    SELECT 1 FROM app.provider_org po
    WHERE po.id = org_id AND po.tenant_id = app.current_tenant()
  ))
  WITH CHECK (EXISTS (
    SELECT 1 FROM app.provider_org po
    WHERE po.id = org_id AND po.tenant_id = app.current_tenant()
  ));

CREATE POLICY provider_access ON app.case_referral
  USING (EXISTS (
    SELECT 1 FROM app.provider_org po
    WHERE po.id = org_id AND po.tenant_id = app.current_tenant()
  ))
  WITH CHECK (EXISTS (
    SELECT 1 FROM app.provider_org po
    WHERE po.id = org_id AND po.tenant_id = app.current_tenant()
  ));

-- 机构与咨询师目录：教育租户可读活跃机构与可约时段，不暴露资质材料
CREATE POLICY directory_read ON app.provider_org
  FOR SELECT USING (status = 'active');

CREATE POLICY directory_read ON app.counselor
  FOR SELECT USING (status = 'active');

CREATE POLICY directory_read ON app.counselor_availability
  FOR SELECT USING (EXISTS (
    SELECT 1 FROM app.counselor c
    WHERE c.id = counselor_id AND c.status = 'active'
  ));

-- 学校读取区县督办，区县下发政策任务
CREATE POLICY school_supervision_access ON app.district_supervision
  USING (school_id = app.current_tenant())
  WITH CHECK (school_id = app.current_tenant());

CREATE POLICY district_task_read ON app.policy_task
  FOR SELECT USING (EXISTS (
    SELECT 1 FROM app.tenant t
    WHERE t.id = app.current_tenant()
      AND t.type = 'school'
      AND t.parent_id = policy_task.tenant_id
  ));

-- ---------------------------------------------------------------------------
-- 13. 基础字典
-- ---------------------------------------------------------------------------

INSERT INTO app.tenant (id, parent_id, type, code, name, status, region_code, timezone, settings)
VALUES (
  '00000000-0000-7000-8000-000000000001', NULL, 'platform', 'platform', 'TAP 平台', 'active', '000000', 'Asia/Shanghai',
  '{"brand":"TAP","default_locale":"zh-CN"}'::jsonb
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO app.permission (code, name, domain, description) VALUES
  ('assessment.take', '参加测评', 'F1', '学生作答与提交'),
  ('assessment.manage', '组织测评', 'F1', '创建任务、配置范围与催办'),
  ('assessment.read', '查看测评结果', 'F1', '按数据范围读取结果'),
  ('report.read.self', '查看本人报告', 'F1', '学生本人报告'),
  ('report.read.student', '查看学生报告', 'F1', '教师查看学生报告'),
  ('report.read.guardian', '查看子女报告', 'F1', '家长查看绑定子女报告'),
  ('alert.read.class', '查看班级预警', 'F2', '班主任范围'),
  ('alert.read.school', '查看全校预警', 'F2', '心理老师与校领导范围'),
  ('alert.review', '复核预警', 'F2', '排除、确认与升级'),
  ('alert.ack', '值守确认', 'F2', '值班坐席确认触达'),
  ('alert.escalate', '预警升级', 'F2', '人工升级与转派'),
  ('case.manage', '处置个案', 'F2', '状态流转与处置记录'),
  ('case.read.school', '查看全校个案', 'F2', '校领导与心理老师'),
  ('letter.reply', '回复匿名信箱', 'F2', '含破例审批校验'),
  ('help.create', '发起求助', 'F2', '一键求助与匿名入口'),
  ('ai.use', '使用 AI 对话', 'F3', '虚拟咨询师'),
  ('program.learn', '自助练习', 'F3', '练习包与打卡'),
  ('mood.write', '情绪日记', 'F3', '本人记录'),
  ('content.read', '阅读内容', 'F6', '科普、课程与资源'),
  ('content.manage', '内容运营', 'F6', '编辑、审核、发布与下线'),
  ('consent.sign', '签署授权', 'F1', '监护人授权'),
  ('consent.revoke', '撤回授权', 'F1', '撤回后即时生效'),
  ('binding.manage', '亲子绑定', 'F1', '绑定、解绑与审核'),
  ('course.learn', '家长课堂', 'F5', '课程学习'),
  ('appointment.create', '预约咨询', 'F4', '家长或学生预约'),
  ('message.use', '家校沟通', 'F5', '会话与消息'),
  ('class.dashboard.read', '班级看板', 'F5', '班级红黄绿概览'),
  ('school.dashboard.read', '校级驾驶舱', 'F7', '校级态势'),
  ('district.dashboard.read', '区域驾驶舱', 'F7', '区县态势与大屏'),
  ('comparison.read', '区域对比', 'F7', '校际与学段聚合对比'),
  ('org.manage', '组织管理', 'F7', '组织树与班级'),
  ('user.manage', '账号管理', 'F8', '导入、邀请与停用'),
  ('role.manage', '权限管理', 'F8', '角色与数据范围'),
  ('gateway.manage', '网关与密钥', 'F8', '私域网关与轮换'),
  ('audit.read.school', '校内审计', 'F8', '本校审计查询'),
  ('audit.read.district', '区级审计', 'F8', '辖区审计查询'),
  ('audit.read.platform', '平台审计', 'F8', '全平台审计查询'),
  ('submission.manage', '上报管理', 'F7', '危机事件与统计上报'),
  ('supervision.manage', '督办管理', 'F7', '督办、催办与闭环'),
  ('export.request', '申请导出', 'F8', '发起导出任务'),
  ('export.approve', '审批导出', 'F8', '审批与水印策略'),
  ('order.read.org', '机构订单', 'F4', '机构范围订单'),
  ('order.accept', '接单', 'F4', '咨询师接单与拒单'),
  ('session.manage', '履约管理', 'F4', '预约、履约与结案'),
  ('note.write', '咨询记录', 'F4', 'L4 记录写入'),
  ('followup.manage', '回访管理', 'F4', '结案回访'),
  ('complaint.respond', '投诉处理', 'F4', '答复与整改'),
  ('qualification.submit', '提交资质', 'F7', '咨询师资质材料'),
  ('qualification.review', '资质审核', 'F7', '机构与咨询师资质'),
  ('counselor.manage', '咨询师管理', 'F4', '机构内咨询师'),
  ('duty.queue.read', '值守队列', 'F2', '红色预警优先队列'),
  ('duty.manage', '排班管理', 'F2', '7×24 值守排班'),
  ('ai.manage', '模型运营', 'F7', '发布、灰度与回滚'),
  ('ai.usage.read', '模型用量', 'F7', 'token、成本与失败率'),
  ('quality.manage', '质控管理', 'F7', 'SLA 与抽查'),
  ('tenant.manage', '租户管理', 'F7', '开通、配置与暂停'),
  ('notification.manage', '通知模板', 'F8', '模板与通道配置'),
  ('platform.admin', '平台管理', 'F8', '平台级配置与应急')
ON CONFLICT (code) DO NOTHING;

INSERT INTO app.role (tenant_id, code, name, scope_type, is_system) VALUES
  (NULL, 'student', '学生', 'self', true),
  (NULL, 'class_monitor', '心理委员', 'class', true),
  (NULL, 'guardian', '家长/监护人', 'self', true),
  (NULL, 'head_teacher', '班主任', 'class', true),
  (NULL, 'psy_teacher', '心理老师', 'school', true),
  (NULL, 'school_leader', '校领导', 'school', true),
  (NULL, 'school_admin', '学校信息管理员', 'school', true),
  (NULL, 'district_admin', '区县管理员', 'district', true),
  (NULL, 'district_viewer', '区县观察员', 'district', true),
  (NULL, 'counselor', '咨询师', 'self', true),
  (NULL, 'org_admin', '机构管理员', 'org', true),
  (NULL, 'ops', '平台运营', 'platform', true),
  (NULL, 'duty', '值守坐席', 'platform', true),
  (NULL, 'content_admin', '内容运营', 'platform', true),
  (NULL, 'model_ops', '模型运营', 'platform', true),
  (NULL, 'sys_admin', '系统管理员', 'platform', true)
ON CONFLICT DO NOTHING;

INSERT INTO app.role_permission (role_id, permission_code)
SELECT r.id, m.permission_code
FROM (
  VALUES
    ('student', 'assessment.take'),
    ('student', 'report.read.self'),
    ('student', 'ai.use'),
    ('student', 'program.learn'),
    ('student', 'mood.write'),
    ('student', 'content.read'),
    ('student', 'help.create'),
    ('class_monitor', 'assessment.take'),
    ('class_monitor', 'report.read.self'),
    ('class_monitor', 'ai.use'),
    ('class_monitor', 'content.read'),
    ('class_monitor', 'help.create'),
    ('class_monitor', 'alert.read.class'),
    ('guardian', 'consent.sign'),
    ('guardian', 'consent.revoke'),
    ('guardian', 'binding.manage'),
    ('guardian', 'report.read.guardian'),
    ('guardian', 'course.learn'),
    ('guardian', 'appointment.create'),
    ('guardian', 'message.use'),
    ('guardian', 'content.read'),
    ('head_teacher', 'class.dashboard.read'),
    ('head_teacher', 'alert.read.class'),
    ('head_teacher', 'report.read.student'),
    ('head_teacher', 'message.use'),
    ('head_teacher', 'help.create'),
    ('psy_teacher', 'assessment.manage'),
    ('psy_teacher', 'assessment.read'),
    ('psy_teacher', 'report.read.student'),
    ('psy_teacher', 'alert.read.school'),
    ('psy_teacher', 'alert.review'),
    ('psy_teacher', 'case.manage'),
    ('psy_teacher', 'case.read.school'),
    ('psy_teacher', 'letter.reply'),
    ('psy_teacher', 'message.use'),
    ('psy_teacher', 'export.request'),
    ('school_leader', 'school.dashboard.read'),
    ('school_leader', 'alert.read.school'),
    ('school_leader', 'case.read.school'),
    ('school_leader', 'export.approve'),
    ('school_admin', 'org.manage'),
    ('school_admin', 'user.manage'),
    ('school_admin', 'role.manage'),
    ('school_admin', 'gateway.manage'),
    ('school_admin', 'audit.read.school'),
    ('district_admin', 'district.dashboard.read'),
    ('district_admin', 'comparison.read'),
    ('district_admin', 'org.manage'),
    ('district_admin', 'submission.manage'),
    ('district_admin', 'supervision.manage'),
    ('district_admin', 'export.request'),
    ('district_admin', 'export.approve'),
    ('district_admin', 'audit.read.district'),
    ('district_viewer', 'district.dashboard.read'),
    ('district_viewer', 'comparison.read'),
    ('counselor', 'order.accept'),
    ('counselor', 'session.manage'),
    ('counselor', 'note.write'),
    ('counselor', 'followup.manage'),
    ('counselor', 'qualification.submit'),
    ('org_admin', 'order.read.org'),
    ('org_admin', 'counselor.manage'),
    ('org_admin', 'complaint.respond'),
    ('org_admin', 'qualification.submit'),
    ('ops', 'tenant.manage'),
    ('ops', 'content.manage'),
    ('ops', 'notification.manage'),
    ('ops', 'quality.manage'),
    ('ops', 'audit.read.platform'),
    ('duty', 'duty.queue.read'),
    ('duty', 'alert.ack'),
    ('duty', 'alert.escalate'),
    ('duty', 'duty.manage'),
    ('content_admin', 'content.manage'),
    ('content_admin', 'audit.read.platform'),
    ('model_ops', 'ai.manage'),
    ('model_ops', 'ai.usage.read'),
    ('sys_admin', 'platform.admin'),
    ('sys_admin', 'tenant.manage'),
    ('sys_admin', 'audit.read.platform')
) AS m(role_code, permission_code)
JOIN app.role r ON r.code = m.role_code AND r.tenant_id IS NULL
ON CONFLICT DO NOTHING;

INSERT INTO app.ai_capability (key, name) VALUES
  ('dialog.companion', '虚拟咨询对话'),
  ('risk.detect.fast', '实时风险识别'),
  ('risk.detect.judge', '多轮风险研判'),
  ('case.summarize', '个案摘要'),
  ('report.explain', '报告解读'),
  ('parent.guide', '家长行动建议'),
  ('content.moderate', '内容审核'),
  ('assessment.interpret', '测评结果解释')
ON CONFLICT (key) DO NOTHING;

INSERT INTO app.alert_rule (tenant_id, code, name, source, level, condition, priority, status) VALUES
  (NULL, 'default_assessment_red', '测评红色阈值', 'assessment', 'red', '{"risk_level":"red"}'::jsonb, 10, 'active'),
  (NULL, 'default_dialog_high', '对话高风险', 'dialog', 'orange', '{"min_score":70}'::jsonb, 20, 'active'),
  (NULL, 'default_teacher_report', '教师上报', 'teacher_report', 'orange', '{}'::jsonb, 30, 'active'),
  (NULL, 'default_help_request', '一键求助', 'help_request', 'red', '{}'::jsonb, 5, 'active')
ON CONFLICT DO NOTHING;

COMMIT;
