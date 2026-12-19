-- v1.0 需求增补：信箱运营、六板块量表、短视频资产、档案完整性、语音能力
-- 目标：PostgreSQL 16+
-- 说明：在 0001/0002 之后执行；只前进不回滚，可重复执行。

BEGIN;

SET LOCAL search_path = app, public;

-- ---------------------------------------------------------------------------
-- 1. 枚举扩展
-- ---------------------------------------------------------------------------

DO $$
DECLARE
  r record;
BEGIN
  FOR r IN
    SELECT conname
      FROM pg_constraint
     WHERE contypid = 'app.letter_status'::regtype::oid
       AND contype = 'c'
  LOOP
    EXECUTE format('ALTER DOMAIN app.letter_status DROP CONSTRAINT %I', r.conname);
  END LOOP;
END $$;

ALTER DOMAIN app.letter_status
  ADD CONSTRAINT letter_status_check
  CHECK (VALUE IN ('submitted', 'assigned', 'in_progress', 'replied', 'closed', 'escalated'));

DO $$
DECLARE
  r record;
BEGIN
  FOR r IN
    SELECT conname
      FROM pg_constraint
     WHERE contypid = 'app.content_type'::regtype::oid
       AND contype = 'c'
  LOOP
    EXECUTE format('ALTER DOMAIN app.content_type DROP CONSTRAINT %I', r.conname);
  END LOOP;
END $$;

ALTER DOMAIN app.content_type
  ADD CONSTRAINT content_type_check
  CHECK (VALUE IN ('article', 'course', 'exercise', 'script', 'resource', 'video'));

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1
      FROM pg_type
     WHERE typname = 'instrument_category'
       AND typnamespace = 'app'::regnamespace
  ) THEN
    EXECUTE $ddl$CREATE DOMAIN app.instrument_category AS text
      CHECK (VALUE IN ('personality', 'character', 'behavior', 'ability', 'emotion', 'pathology'))$ddl$;
  END IF;
END $$;

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1
      FROM pg_type
     WHERE typname = 'transcode_status'
       AND typnamespace = 'app'::regnamespace
  ) THEN
    EXECUTE $ddl$CREATE DOMAIN app.transcode_status AS text
      CHECK (VALUE IN ('pending', 'processing', 'ready', 'failed'))$ddl$;
  END IF;
END $$;

-- ---------------------------------------------------------------------------
-- 2. 六板块量表与限时
-- ---------------------------------------------------------------------------

ALTER TABLE app.instrument
  ADD COLUMN IF NOT EXISTS category app.instrument_category,
  ADD COLUMN IF NOT EXISTS domains text[] NOT NULL DEFAULT '{}';

-- 历史量表 category 为空时由运营在 S6 补录，不阻塞上线。

CREATE INDEX IF NOT EXISTS idx_instrument_category
  ON app.instrument (tenant_id, category, status);

CREATE INDEX IF NOT EXISTS idx_instrument_domains
  ON app.instrument USING gin (domains);

ALTER TABLE app.instrument_item
  ADD COLUMN IF NOT EXISTS time_limit_sec integer;

ALTER TABLE app.instrument_item
  DROP CONSTRAINT IF EXISTS ck_item_time_limit;

ALTER TABLE app.instrument_item
  ADD CONSTRAINT ck_item_time_limit
  CHECK (time_limit_sec IS NULL OR time_limit_sec > 0);

-- ---------------------------------------------------------------------------
-- 3. 数据中心完整性、信箱运营与数字人配置
-- ---------------------------------------------------------------------------

ALTER TABLE app.student_profile
  ADD COLUMN IF NOT EXISTS avatar_config jsonb NOT NULL DEFAULT '{}'::jsonb;

ALTER TABLE app.student_event
  ADD COLUMN IF NOT EXISTS source_version text,
  ADD COLUMN IF NOT EXISTS payload_hash bytea;

ALTER TABLE app.anonymous_letter
  ADD COLUMN IF NOT EXISTS assignee_id uuid REFERENCES app.user_account(id),
  ADD COLUMN IF NOT EXISTS first_reply_due_at timestamptz,
  ADD COLUMN IF NOT EXISTS last_reply_at timestamptz,
  ADD COLUMN IF NOT EXISTS closed_at timestamptz;

CREATE INDEX IF NOT EXISTS idx_letter_assignee
  ON app.anonymous_letter (tenant_id, school_id, assignee_id, status, created_at DESC);

-- ---------------------------------------------------------------------------
-- 4. 短视频资产与转码状态
-- ---------------------------------------------------------------------------

ALTER TABLE app.content_asset
  ADD COLUMN IF NOT EXISTS cover_key text,
  ADD COLUMN IF NOT EXISTS width integer,
  ADD COLUMN IF NOT EXISTS height integer,
  ADD COLUMN IF NOT EXISTS transcript text,
  ADD COLUMN IF NOT EXISTS subtitle_key text,
  ADD COLUMN IF NOT EXISTS manifest_key text,
  ADD COLUMN IF NOT EXISTS transcode_status app.transcode_status NOT NULL DEFAULT 'ready';

CREATE INDEX IF NOT EXISTS idx_asset_transcode
  ON app.content_asset (transcode_status);

ALTER TABLE app.content_asset
  DROP CONSTRAINT IF EXISTS ck_asset_dimensions;

ALTER TABLE app.content_asset
  ADD CONSTRAINT ck_asset_dimensions
  CHECK (
    (width IS NULL OR width > 0)
    AND (height IS NULL OR height > 0)
  );

ALTER TABLE app.content_asset
  DROP CONSTRAINT IF EXISTS ck_asset_video_manifest;

ALTER TABLE app.content_asset
  ADD CONSTRAINT ck_asset_video_manifest
  CHECK (
    mime NOT LIKE 'video/%'
    OR transcode_status <> 'ready'
    OR manifest_key IS NOT NULL
  );

-- 视频资产插入时须显式设置 transcode_status = 'pending'，或直接提供 manifest_key。

-- ---------------------------------------------------------------------------
-- 5. 语音消息与 ASR/TTS 能力键
-- ---------------------------------------------------------------------------

ALTER TABLE app.ai_message
  ADD COLUMN IF NOT EXISTS modality text NOT NULL DEFAULT 'text',
  ADD COLUMN IF NOT EXISTS audio_ref text,
  ADD COLUMN IF NOT EXISTS audio_duration_ms integer;

ALTER TABLE app.ai_message
  DROP CONSTRAINT IF EXISTS ck_ai_message_modality;

ALTER TABLE app.ai_message
  ADD CONSTRAINT ck_ai_message_modality
  CHECK (modality IN ('text', 'voice'));

ALTER TABLE app.ai_message
  DROP CONSTRAINT IF EXISTS ck_ai_message_audio_duration;

ALTER TABLE app.ai_message
  ADD CONSTRAINT ck_ai_message_audio_duration
  CHECK (audio_duration_ms IS NULL OR audio_duration_ms > 0);

INSERT INTO app.ai_capability (key, name) VALUES
  ('speech.asr', '语音转写'),
  ('speech.tts', '语音合成')
ON CONFLICT (key) DO NOTHING;

-- 能力登记后仍需在 S6 创建并灰度 speech.asr / speech.tts 发布物才会生效。

COMMIT;
