-- v1.0 需求增补：虚拟人视频咨询、端侧视频特征与授权片段
-- 目标：PostgreSQL 16+
-- 说明：在 0001–0003 之后执行；只前进不回滚，可重复执行。
-- 边界：服务端不存原始视频流；multimodal_signal 只存端侧派生的时间窗特征。

BEGIN;

SET LOCAL search_path = app, public;

-- ---------------------------------------------------------------------------
-- 1. 授权类型扩展
-- ---------------------------------------------------------------------------

DO $$
DECLARE
  r record;
BEGIN
  FOR r IN
    SELECT conname
      FROM pg_constraint
     WHERE contypid = 'app.consent_type'::regtype::oid
       AND contype = 'c'
  LOOP
    EXECUTE format('ALTER DOMAIN app.consent_type DROP CONSTRAINT %I', r.conname);
  END LOOP;
END $$;

ALTER DOMAIN app.consent_type
  ADD CONSTRAINT consent_type_check
  CHECK (VALUE IN ('assessment', 'ai_dialog', 'counseling', 'data_export', 'video_capture', 'video_recording'));

ALTER TABLE app.student_consent
  ADD COLUMN IF NOT EXISTS scope jsonb NOT NULL DEFAULT '{}'::jsonb,
  ADD COLUMN IF NOT EXISTS expires_at timestamptz;

-- scope 示例：{"channels":["face","voice"],"purposes":["dialog"],"clip_upload":false,"retention_days":7}

-- ---------------------------------------------------------------------------
-- 2. 视频会话、派生信号与授权片段
-- ---------------------------------------------------------------------------

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_type
     WHERE typname = 'video_session_status'
       AND typnamespace = 'app'::regnamespace
  ) THEN
    EXECUTE $ddl$CREATE DOMAIN app.video_session_status AS text
      CHECK (VALUE IN ('active', 'ended', 'failed'))$ddl$;
  END IF;
END $$;

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_type
     WHERE typname = 'capture_mode'
       AND typnamespace = 'app'::regnamespace
  ) THEN
    EXECUTE $ddl$CREATE DOMAIN app.capture_mode AS text
      CHECK (VALUE IN ('off', 'on_device', 'clip_upload'))$ddl$;
  END IF;
END $$;

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_type
     WHERE typname = 'multimodal_channel'
       AND typnamespace = 'app'::regnamespace
  ) THEN
    EXECUTE $ddl$CREATE DOMAIN app.multimodal_channel AS text
      CHECK (VALUE IN ('face', 'voice', 'behavior'))$ddl$;
  END IF;
END $$;

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_type
     WHERE typname = 'session_clip_status'
       AND typnamespace = 'app'::regnamespace
  ) THEN
    EXECUTE $ddl$CREATE DOMAIN app.session_clip_status AS text
      CHECK (VALUE IN ('pending', 'uploaded', 'scanned', 'blocked', 'deleted'))$ddl$;
  END IF;
END $$;

DO $$
DECLARE
  r record;
BEGIN
  FOR r IN
    SELECT conname
      FROM pg_constraint
     WHERE contypid = 'app.session_clip_status'::regtype::oid
       AND contype = 'c'
  LOOP
    EXECUTE format('ALTER DOMAIN app.session_clip_status DROP CONSTRAINT %I', r.conname);
  END LOOP;
END $$;

ALTER DOMAIN app.session_clip_status
  ADD CONSTRAINT session_clip_status_check
  CHECK (VALUE IN ('pending', 'uploaded', 'scanned', 'blocked', 'deleted'));

DO $$
DECLARE
  r record;
BEGIN
  FOR r IN
    SELECT conname
      FROM pg_constraint
     WHERE contypid = 'app.approval_type'::regtype::oid
       AND contype = 'c'
  LOOP
    EXECUTE format('ALTER DOMAIN app.approval_type DROP CONSTRAINT %I', r.conname);
  END LOOP;
END $$;

ALTER DOMAIN app.approval_type
  ADD CONSTRAINT approval_type_check
  CHECK (VALUE IN ('export', 'break_glass', 'qualification', 'video_clip'));

CREATE TABLE IF NOT EXISTS app.video_session (
  id                    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id             uuid NOT NULL REFERENCES app.tenant(id),
  conversation_id       uuid NOT NULL REFERENCES app.ai_conversation(id),
  student_id            uuid NOT NULL REFERENCES app.student(id),
  consent_id            uuid REFERENCES app.student_consent(id),
  render_mode           text NOT NULL DEFAULT 'client_avatar',
  capture_mode          app.capture_mode NOT NULL DEFAULT 'off',
  status                app.video_session_status NOT NULL DEFAULT 'active',
  client_platform       text,
  avatar_model_version  text,
  vision_model_version  text,
  quality               jsonb NOT NULL DEFAULT '{}'::jsonb,
  analysis_status       text NOT NULL DEFAULT 'pending',
  analysis_result       jsonb,
  analysis_model        text,
  analysis_model_version text,
  analysis_confidence   numeric(4,3),
  analysis_completed_at timestamptz,
  started_at            timestamptz NOT NULL DEFAULT now(),
  ended_at              timestamptz,
  created_at            timestamptz NOT NULL DEFAULT now(),
  updated_at            timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT ck_video_render_mode CHECK (render_mode IN ('client_avatar')),
  CONSTRAINT ck_video_analysis_status CHECK (analysis_status IN ('pending', 'processing', 'ready', 'failed')),
  CONSTRAINT ck_video_session_time CHECK (ended_at IS NULL OR ended_at >= started_at)
);

CREATE INDEX IF NOT EXISTS idx_video_session_student_time
  ON app.video_session (tenant_id, student_id, started_at DESC);
CREATE INDEX IF NOT EXISTS idx_video_session_conversation
  ON app.video_session (conversation_id);
CREATE INDEX IF NOT EXISTS idx_video_session_analysis
  ON app.video_session (status, analysis_status, started_at);

ALTER TABLE app.video_session
  ADD COLUMN IF NOT EXISTS analysis_result jsonb,
  ADD COLUMN IF NOT EXISTS analysis_model text,
  ADD COLUMN IF NOT EXISTS analysis_model_version text,
  ADD COLUMN IF NOT EXISTS analysis_confidence numeric(4,3),
  ADD COLUMN IF NOT EXISTS analysis_completed_at timestamptz;

DROP TRIGGER IF EXISTS trg_touch_updated_at ON app.video_session;
CREATE TRIGGER trg_touch_updated_at
  BEFORE UPDATE ON app.video_session
  FOR EACH ROW EXECUTE FUNCTION app.touch_updated_at();

CREATE TABLE IF NOT EXISTS app.multimodal_signal (
  id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id         uuid NOT NULL REFERENCES app.tenant(id),
  video_session_id  uuid NOT NULL REFERENCES app.video_session(id) ON DELETE CASCADE,
  channel           app.multimodal_channel NOT NULL,
  feature_code      text NOT NULL,
  window_start      timestamptz NOT NULL,
  window_end        timestamptz NOT NULL,
  value_num         numeric(10,4),
  value_text        text,
  confidence        numeric(5,4),
  quality           numeric(5,4),
  model_name        text,
  model_version     text,
  on_device         boolean NOT NULL DEFAULT true,
  raw_uploaded      boolean NOT NULL DEFAULT false,
  created_at        timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT uq_signal_window UNIQUE (video_session_id, channel, feature_code, window_start),
  CONSTRAINT ck_signal_window CHECK (window_end > window_start),
  CONSTRAINT ck_signal_value CHECK (value_num IS NOT NULL OR value_text IS NOT NULL),
  CONSTRAINT ck_signal_confidence CHECK (confidence IS NULL OR (confidence >= 0 AND confidence <= 1)),
  CONSTRAINT ck_signal_quality CHECK (quality IS NULL OR (quality >= 0 AND quality <= 1)),
  CONSTRAINT ck_signal_feature CHECK (feature_code IN (
    'expression_valence', 'expression_arousal', 'gaze_off_ratio',
    'head_pose_variance', 'engagement_score', 'response_latency_ms',
    'answer_latency_ms', 'answer_revision_count', 'touch_path_entropy',
    'voice_energy', 'voice_pause_ratio'
  )),
  CONSTRAINT ck_signal_raw_uploaded CHECK (raw_uploaded = false)
);

CREATE INDEX IF NOT EXISTS idx_signal_session_time
  ON app.multimodal_signal (video_session_id, window_start);
CREATE INDEX IF NOT EXISTS idx_signal_tenant_time
  ON app.multimodal_signal (tenant_id, created_at DESC);

CREATE TABLE IF NOT EXISTS app.session_clip (
  id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id        uuid NOT NULL REFERENCES app.tenant(id),
  video_session_id uuid NOT NULL REFERENCES app.video_session(id) ON DELETE CASCADE,
  consent_id       uuid NOT NULL REFERENCES app.student_consent(id),
  purpose          text NOT NULL,
  object_key       text NOT NULL,
  duration_seconds integer NOT NULL,
  content_type     text NOT NULL DEFAULT 'video/mp4',
  byte_size        bigint,
  sha256           bytea,
  status           app.session_clip_status NOT NULL DEFAULT 'pending',
  retention_until  timestamptz NOT NULL DEFAULT (now() + interval '7 days'),
  upload_expires_at timestamptz,
  uploaded_at      timestamptz,
  scanned_at       timestamptz,
  created_at       timestamptz NOT NULL DEFAULT now(),
  deleted_at       timestamptz,
  CONSTRAINT uq_clip_object UNIQUE (object_key),
  CONSTRAINT ck_clip_purpose CHECK (purpose IN ('risk_review', 'quality_review', 'student_review')),
  CONSTRAINT ck_clip_duration CHECK (duration_seconds BETWEEN 5 AND 60),
  CONSTRAINT ck_clip_content_type CHECK (content_type IN ('video/mp4', 'video/quicktime')),
  CONSTRAINT ck_clip_size CHECK (byte_size IS NULL OR byte_size > 0),
  CONSTRAINT ck_clip_retention CHECK (
    retention_until > created_at
    AND retention_until <= created_at + interval '30 days'
  )
);

ALTER TABLE app.session_clip
  ADD COLUMN IF NOT EXISTS content_type text NOT NULL DEFAULT 'video/mp4',
  ADD COLUMN IF NOT EXISTS upload_expires_at timestamptz,
  ADD COLUMN IF NOT EXISTS uploaded_at timestamptz,
  ADD COLUMN IF NOT EXISTS scanned_at timestamptz;
ALTER TABLE app.session_clip ALTER COLUMN status SET DEFAULT 'pending';

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
     WHERE conrelid = 'app.session_clip'::regclass
       AND conname = 'ck_clip_content_type'
  ) THEN
    ALTER TABLE app.session_clip
      ADD CONSTRAINT ck_clip_content_type
      CHECK (content_type IN ('video/mp4', 'video/quicktime'));
  END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_clip_session
  ON app.session_clip (video_session_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_clip_retention
  ON app.session_clip (status, retention_until);

-- ---------------------------------------------------------------------------
-- 3. 租户隔离
-- ---------------------------------------------------------------------------

ALTER TABLE app.video_session ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON app.video_session;
CREATE POLICY tenant_isolation ON app.video_session
  USING (app.can_access_tenant(tenant_id))
  WITH CHECK (app.can_access_tenant(tenant_id));

ALTER TABLE app.multimodal_signal ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON app.multimodal_signal;
CREATE POLICY tenant_isolation ON app.multimodal_signal
  USING (app.can_access_tenant(tenant_id))
  WITH CHECK (app.can_access_tenant(tenant_id));

ALTER TABLE app.session_clip ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON app.session_clip;
CREATE POLICY tenant_isolation ON app.session_clip
  USING (app.can_access_tenant(tenant_id))
  WITH CHECK (app.can_access_tenant(tenant_id));

-- ---------------------------------------------------------------------------
-- 4. 多模态分析能力键
-- ---------------------------------------------------------------------------

INSERT INTO app.ai_capability (key, name) VALUES
  ('multimodal.session.analyze', '视频会话多模态摘要')
ON CONFLICT (key) DO NOTHING;

-- 能力登记后仍需在 S6 创建并灰度 multimodal.session.analyze 发布物才会生效。

-- ---------------------------------------------------------------------------
-- 5. 视频读取权限（S3 / S5）
-- ---------------------------------------------------------------------------

INSERT INTO app.permission (code, name, domain, description) VALUES
  ('video.read.staff', '查看视频会话', 'F3', '班级或学校范围内的视频会话与聚合信号'),
  ('video.read.case', '查看个案视频信号', 'F3', '个案授权范围内的视频信号摘要')
ON CONFLICT (code) DO NOTHING;

INSERT INTO app.role_permission (role_id, permission_code)
SELECT r.id, granted.permission_code
FROM (
  VALUES
    ('head_teacher', 'video.read.staff'),
    ('psy_teacher', 'video.read.staff'),
    ('school_leader', 'video.read.staff'),
    ('counselor', 'video.read.case'),
    ('org_admin', 'video.read.case')
) AS granted(role_code, permission_code)
JOIN app.role r ON r.tenant_id IS NULL AND r.code = granted.role_code
ON CONFLICT DO NOTHING;

-- ---------------------------------------------------------------------------
-- 6. 片段到期清理（worker 跨租户扫描，SECURITY DEFINER 绕过 RLS）
-- ---------------------------------------------------------------------------

CREATE OR REPLACE FUNCTION app.list_expired_clips(max_rows integer)
RETURNS TABLE (clip_id uuid, tenant_id uuid, object_key text, status text)
LANGUAGE sql SECURITY DEFINER SET search_path = app, pg_temp AS $$
  SELECT c.id, c.tenant_id, c.object_key, c.status::text
  FROM app.session_clip c
  WHERE c.status <> 'deleted'
    AND c.retention_until <= now()
  ORDER BY c.retention_until
  LIMIT greatest(max_rows, 0)
$$;

CREATE OR REPLACE FUNCTION app.purge_clip(target_tenant uuid, target_clip uuid)
RETURNS boolean
LANGUAGE plpgsql SECURITY DEFINER SET search_path = app, pg_temp AS $$
DECLARE
  changed boolean;
BEGIN
  UPDATE app.session_clip
     SET status = 'deleted', deleted_at = now()
   WHERE id = target_clip
     AND tenant_id = target_tenant
     AND status <> 'deleted';
  changed := FOUND;
  IF changed THEN
    INSERT INTO app.audit_log (tenant_id, actor_role, terminal, action, resource_type, resource_id)
    VALUES (target_tenant, 'system', 'worker', 'video.clip.purged', 'session_clip', target_clip);
  END IF;
  RETURN changed;
END $$;

-- 待分析会话：仅当租户已启用且存在 active 发布物（含灰度比例）时返回。
CREATE OR REPLACE FUNCTION app.list_pending_analyses(max_rows integer)
RETURNS TABLE (session_id uuid, tenant_id uuid)
LANGUAGE sql SECURITY DEFINER SET search_path = app, pg_temp AS $$
  SELECT vs.id, vs.tenant_id
  FROM app.video_session vs
  JOIN app.tenant_ai_policy p
    ON p.tenant_id = vs.tenant_id
   AND p.capability_key = 'multimodal.session.analyze'
   AND p.enabled
  JOIN app.ai_capability cap
    ON cap.key = p.capability_key
   AND cap.status = 'active'
  WHERE vs.status = 'ended'
    AND vs.analysis_status = 'pending'
    AND EXISTS (
      SELECT 1 FROM app.ai_release r
      WHERE r.capability_key = p.capability_key
        AND r.status = 'active'
        AND r.published_at IS NOT NULL
        AND abs(hashtext(vs.id::text)) % 100 < r.canary_percent
    )
  ORDER BY vs.ended_at
  LIMIT greatest(max_rows, 0)
$$;

COMMIT;
