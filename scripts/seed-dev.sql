-- 开发与演示种子数据：区县 → 学校 → 班级、心理老师、学生、量表与进行中的测评任务。
-- 依赖 migrations/0001_init.sql、0002_class_code_lookup.sql、0003_v1_requirement_additions.sql 与 0004_video_consultation.sql。
-- 可重复执行；固定 UUID 便于联调与自动化测试。

BEGIN;

SET LOCAL search_path = app, public;

INSERT INTO app.tenant (id, parent_id, type, code, name, status, region_code)
VALUES
  ('11111111-1111-4111-8111-111111111111', NULL, 'district', '330106', '杭州市西湖区教育局', 'active', '330106'),
  ('22222222-2222-4222-8222-222222222222', '11111111-1111-4111-8111-111111111111', 'school', '3301060001', '杭州市示范中学', 'active', '330106')
ON CONFLICT (id) DO UPDATE SET
  parent_id = EXCLUDED.parent_id, name = EXCLUDED.name, status = EXCLUDED.status, region_code = EXCLUDED.region_code;

-- 视频灰度白名单：仅演示学校开启，其他租户默认关闭。
UPDATE app.tenant
SET settings = settings || '{"video":{"enabled":true}}'::jsonb
WHERE id = '22222222-2222-4222-8222-222222222222';

INSERT INTO app.org_unit (id, tenant_id, parent_id, type, code, name, stage, path, depth, sort_order, status)
VALUES
  ('33333333-3333-4333-8333-333333333331', '22222222-2222-4222-8222-222222222222', NULL, 'grade', 'G7', '七年级', '初中', '/G7', 1, 10, 'active'),
  ('33333333-3333-4333-8333-333333333332', '22222222-2222-4222-8222-222222222222', '33333333-3333-4333-8333-333333333331', 'class', 'G7C3', '七年三班', '初中', '/G7/G7C3', 2, 30, 'active')
ON CONFLICT (id) DO UPDATE SET
  parent_id = EXCLUDED.parent_id, name = EXCLUDED.name, path = EXCLUDED.path, depth = EXCLUDED.depth, status = EXCLUDED.status;

INSERT INTO app.user_account (id, tenant_id, login_name, display_name, status)
VALUES
  ('44444444-4444-4444-8444-444444444441', '22222222-2222-4222-8222-222222222222', 'wang.psy', '王老师', 'active'),
  ('44444444-4444-4444-8444-444444444442', '22222222-2222-4222-8222-222222222222', 'lin.xiaoman', '林小满', 'active'),
  ('44444444-4444-4444-8444-444444444443', '22222222-2222-4222-8222-222222222222', 'chen.consult', '陈咨询师', 'active')
ON CONFLICT (id) DO UPDATE SET display_name = EXCLUDED.display_name, status = EXCLUDED.status;

INSERT INTO app.user_role (id, tenant_id, user_id, role_id, org_unit_id, data_scope, status)
VALUES
  (
    '44444444-4444-4444-8444-444444444451',
    '22222222-2222-4222-8222-222222222222',
    '44444444-4444-4444-8444-444444444441',
    (SELECT id FROM app.role WHERE tenant_id IS NULL AND code = 'psy_teacher'),
    NULL, 'school', 'active'
  ),
  (
    '44444444-4444-4444-8444-444444444453',
    '22222222-2222-4222-8222-222222222222',
    '44444444-4444-4444-8444-444444444443',
    (SELECT id FROM app.role WHERE tenant_id IS NULL AND code = 'counselor'),
    NULL, 'self', 'active'
  )
ON CONFLICT (id) DO NOTHING;

INSERT INTO app.student
  (id, tenant_id, school_id, org_unit_id, user_id, student_no_hash, name_hash, name_enc, name_masked, gender)
VALUES
  ('55555555-5555-4555-8555-555555555551', '22222222-2222-4222-8222-222222222222', '22222222-2222-4222-8222-222222222222',
   '33333333-3333-4333-8333-333333333332', '44444444-4444-4444-8444-444444444442',
   sha256(convert_to('2026070301', 'UTF8')), sha256(convert_to('林小满', 'UTF8')), convert_to('林小满', 'UTF8'), '林*', 'female'),
  ('55555555-5555-4555-8555-555555555552', '22222222-2222-4222-8222-222222222222', '22222222-2222-4222-8222-222222222222',
   '33333333-3333-4333-8333-333333333332', NULL,
   sha256(convert_to('2026070302', 'UTF8')), sha256(convert_to('陈一诺', 'UTF8')), convert_to('陈一诺', 'UTF8'), '陈*', 'male'),
  ('55555555-5555-4555-8555-555555555553', '22222222-2222-4222-8222-222222222222', '22222222-2222-4222-8222-222222222222',
   '33333333-3333-4333-8333-333333333332', NULL,
   sha256(convert_to('2026070303', 'UTF8')), sha256(convert_to('周可欣', 'UTF8')), convert_to('周可欣', 'UTF8'), '周*', 'female')
ON CONFLICT (id) DO UPDATE SET
  org_unit_id = EXCLUDED.org_unit_id, user_id = EXCLUDED.user_id, name_hash = EXCLUDED.name_hash,
  name_enc = EXCLUDED.name_enc, name_masked = EXCLUDED.name_masked, status = 'active', deleted_at = NULL;

INSERT INTO app.instrument
  (id, tenant_id, code, name, version, stage_scope, item_count, dimensions, scoring_rule, status, category, domains)
VALUES (
  '66666666-6666-4666-8666-666666666661', NULL, 'TAP-YOUTH-8', '青少年心理状态快速筛查（演示）', '1.0',
  ARRAY['初中', '高中'], 8,
  '[{"key":"mood","name":"情绪"},{"key":"sleep","name":"睡眠"},{"key":"stress","name":"压力"}]'::jsonb,
  '{"method":"sum","bands":[{"min":0,"max":7,"level":"green"},{"min":8,"max":15,"level":"yellow"},{"min":16,"max":23,"level":"orange"},{"min":24,"max":32,"level":"red"}],"validity":{"min_duration_seconds":45,"max_identical_ratio":0.9}}'::jsonb,
  'active', 'emotion', ARRAY['emotion', 'sleep', 'stress']
)
ON CONFLICT (id) DO UPDATE SET
  name = EXCLUDED.name, item_count = EXCLUDED.item_count, dimensions = EXCLUDED.dimensions,
  scoring_rule = EXCLUDED.scoring_rule, status = EXCLUDED.status,
  category = EXCLUDED.category, domains = EXCLUDED.domains;

INSERT INTO app.instrument_item (id, instrument_id, seq, dimension, stem, options, reverse_scored, weight)
VALUES
  ('77777777-7777-4777-8777-777777777701', '66666666-6666-4666-8666-666666666661', 1, 'mood', '最近两周，你感到心情低落的频率是？',
   '[{"value":0,"label":"从不"},{"value":1,"label":"偶尔"},{"value":2,"label":"经常"},{"value":3,"label":"几乎每天"}]', false, 1),
  ('77777777-7777-4777-8777-777777777702', '66666666-6666-4666-8666-666666666661', 2, 'mood', '最近两周，你对平时喜欢的事情失去兴趣的频率是？',
   '[{"value":0,"label":"从不"},{"value":1,"label":"偶尔"},{"value":2,"label":"经常"},{"value":3,"label":"几乎每天"}]', false, 1),
  ('77777777-7777-4777-8777-777777777703', '66666666-6666-4666-8666-666666666661', 3, 'sleep', '最近两周，你入睡困难的频率是？',
   '[{"value":0,"label":"从不"},{"value":1,"label":"偶尔"},{"value":2,"label":"经常"},{"value":3,"label":"几乎每天"}]', false, 1),
  ('77777777-7777-4777-8777-777777777704', '66666666-6666-4666-8666-666666666661', 4, 'sleep', '最近两周，你白天感到疲倦或精力不足的频率是？',
   '[{"value":0,"label":"从不"},{"value":1,"label":"偶尔"},{"value":2,"label":"经常"},{"value":3,"label":"几乎每天"}]', false, 1),
  ('77777777-7777-4777-8777-777777777705', '66666666-6666-4666-8666-666666666661', 5, 'stress', '最近两周，你感到学习压力难以承受的频率是？',
   '[{"value":0,"label":"从不"},{"value":1,"label":"偶尔"},{"value":2,"label":"经常"},{"value":3,"label":"几乎每天"}]', false, 1),
  ('77777777-7777-4777-8777-777777777706', '66666666-6666-4666-8666-666666666661', 6, 'stress', '最近两周，你因担心而难以集中注意力的频率是？',
   '[{"value":0,"label":"从不"},{"value":1,"label":"偶尔"},{"value":2,"label":"经常"},{"value":3,"label":"几乎每天"}]', false, 1),
  ('77777777-7777-4777-8777-777777777707', '66666666-6666-4666-8666-666666666661', 7, 'mood', '最近两周，你感到孤独或没有人可以倾诉的频率是？',
   '[{"value":0,"label":"从不"},{"value":1,"label":"偶尔"},{"value":2,"label":"经常"},{"value":3,"label":"几乎每天"}]', false, 1),
  ('77777777-7777-4777-8777-777777777708', '66666666-6666-4666-8666-666666666661', 8, 'stress', '最近两周，你能够较好地应对困难的频率是？',
   '[{"value":0,"label":"几乎每天"},{"value":1,"label":"经常"},{"value":2,"label":"偶尔"},{"value":3,"label":"从不"}]', true, 1)
ON CONFLICT (id) DO UPDATE SET
  dimension = EXCLUDED.dimension, stem = EXCLUDED.stem, options = EXCLUDED.options,
  reverse_scored = EXCLUDED.reverse_scored, weight = EXCLUDED.weight;

INSERT INTO app.assessment_task
  (id, tenant_id, school_id, instrument_id, title, scope, start_at, end_at, status)
VALUES (
  '88888888-8888-4888-8888-888888888881',
  '22222222-2222-4222-8222-222222222222',
  '22222222-2222-4222-8222-222222222222',
  '66666666-6666-4666-8666-666666666661',
  '2026 年秋季学期心理状态普查',
  '{"class_code":"7-3-2026","class_name":"七年三班","org_unit_id":"33333333-3333-4333-8333-333333333332"}'::jsonb,
  now() - interval '2 hours', now() + interval '7 days', 'in_progress'
)
ON CONFLICT (id) DO UPDATE SET
  title = EXCLUDED.title, scope = EXCLUDED.scope, start_at = EXCLUDED.start_at,
  end_at = EXCLUDED.end_at, status = EXCLUDED.status;

INSERT INTO app.assessment_task_target (id, tenant_id, task_id, student_id, org_unit_id, status)
VALUES
  ('99999999-9999-4999-8999-999999999991', '22222222-2222-4222-8222-222222222222', '88888888-8888-4888-8888-888888888881', '55555555-5555-4555-8555-555555555551', '33333333-3333-4333-8333-333333333332', 'pending'),
  ('99999999-9999-4999-8999-999999999992', '22222222-2222-4222-8222-222222222222', '88888888-8888-4888-8888-888888888881', '55555555-5555-4555-8555-555555555552', '33333333-3333-4333-8333-333333333332', 'pending'),
  ('99999999-9999-4999-8999-999999999993', '22222222-2222-4222-8222-222222222222', '88888888-8888-4888-8888-888888888881', '55555555-5555-4555-8555-555555555553', '33333333-3333-4333-8333-333333333332', 'pending')
ON CONFLICT (task_id, student_id) DO UPDATE SET org_unit_id = EXCLUDED.org_unit_id;

-- 视频咨询演示：发布物、会话与视频采集授权（合成数据，仅限 dev/test）
INSERT INTO app.ai_release
  (id, capability_key, version, prompt_ref, status, canary_percent, published_at)
VALUES (
  'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaa1',
  'dialog.companion', '2026.12-demo', 'demo/dialog.companion', 'active', 100, now()
)
ON CONFLICT (capability_key, version) DO UPDATE SET
  status = 'active', canary_percent = 100, published_at = now();

-- 多模态会话分析发布物：规则引擎起步，后续切换到 L1 网关模型版本。
INSERT INTO app.ai_release
  (capability_key, version, prompt_ref, model_policy, status, canary_percent, published_at)
VALUES (
  'multimodal.session.analyze', '2026.12-demo', 'demo/multimodal.session.analyze',
  '{"engine":"rules"}'::jsonb, 'active', 100, now()
)
ON CONFLICT (capability_key, version) DO UPDATE SET
  status = 'active', canary_percent = 100, published_at = now();

INSERT INTO app.tenant_ai_policy (tenant_id, capability_key, daily_quota, enabled)
VALUES ('22222222-2222-4222-8222-222222222222', 'multimodal.session.analyze', 500, true)
ON CONFLICT (tenant_id, capability_key) DO UPDATE SET
  enabled = true, daily_quota = EXCLUDED.daily_quota;

INSERT INTO app.ai_conversation
  (id, tenant_id, user_id, terminal, scene, capability_key, release_id, status)
VALUES (
  'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaa2',
  '22222222-2222-4222-8222-222222222222',
  '44444444-4444-4444-8444-444444444442',
  's1', 'ai_video', 'dialog.companion',
  (SELECT id FROM app.ai_release WHERE capability_key = 'dialog.companion' AND version = '2026.12-demo'),
  'active'
)
ON CONFLICT (id) DO UPDATE SET status = 'active', release_id = EXCLUDED.release_id;

INSERT INTO app.student_consent
  (id, tenant_id, student_id, guardian_user_id, consent_type, policy_version, status, granted_at, expires_at, evidence, scope)
VALUES (
  'bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbb1',
  '22222222-2222-4222-8222-222222222222',
  '55555555-5555-4555-8555-555555555551',
  NULL, 'video_capture', '2026.12-demo', 'signed', now(), now() + interval '1 year',
  '{"method":"demo","actor":"self"}'::jsonb,
  '{"channels":["face","voice","behavior"],"purposes":["dialog"],"clip_upload":false,"retention_days":7}'::jsonb
)
ON CONFLICT (id) DO UPDATE SET
  status = 'signed', revoked_at = NULL, granted_at = now(),
  expires_at = now() + interval '1 year', scope = EXCLUDED.scope;

INSERT INTO app.student_consent
  (id, tenant_id, student_id, guardian_user_id, consent_type, policy_version, status, granted_at, expires_at, evidence, scope)
VALUES
  (
    'bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbb3',
    '22222222-2222-4222-8222-222222222222',
    '55555555-5555-4555-8555-555555555552',
    NULL, 'video_capture', '2026.12-demo', 'signed', now(), now() + interval '1 year',
    '{"method":"demo","actor":"self"}'::jsonb,
    '{"channels":["face","behavior"],"purposes":["dialog"],"clip_upload":false,"retention_days":7}'::jsonb
  ),
  (
    'bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbb4',
    '22222222-2222-4222-8222-222222222222',
    '55555555-5555-4555-8555-555555555553',
    NULL, 'video_capture', '2026.12-demo', 'signed', now(), now() + interval '1 year',
    '{"method":"demo","actor":"self"}'::jsonb,
    '{"channels":["face","behavior"],"purposes":["dialog"],"clip_upload":false,"retention_days":7}'::jsonb
  )
ON CONFLICT (id) DO UPDATE SET
  status = 'signed', revoked_at = NULL, granted_at = now(),
  expires_at = now() + interval '1 year', scope = EXCLUDED.scope;

INSERT INTO app.student_consent
  (id, tenant_id, student_id, guardian_user_id, consent_type, policy_version, status, granted_at, expires_at, evidence, scope)
VALUES (
  'bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbb2',
  '22222222-2222-4222-8222-222222222222',
  '55555555-5555-4555-8555-555555555551',
  NULL, 'video_recording', '2026.12-demo', 'signed', now(), now() + interval '1 year',
  '{"method":"demo","actor":"guardian"}'::jsonb,
  '{"purposes":["risk_review","quality_review","student_review"],"max_seconds":60,"retention_days":7}'::jsonb
)
ON CONFLICT (id) DO UPDATE SET
  status = 'signed', revoked_at = NULL, granted_at = now(),
  expires_at = now() + interval '1 year', scope = EXCLUDED.scope;

-- 个案授权演示：机构、咨询师、个案与订单（合成数据，仅限 dev/test）
INSERT INTO app.provider_org (id, tenant_id, name, credit_code, status, service_regions)
VALUES (
  '77777777-7777-4777-8777-777777777771',
  '22222222-2222-4222-8222-222222222222',
  '示范心理服务机构', '91330000DEMO000001', 'active', ARRAY['330106']
)
ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, status = 'active';

INSERT INTO app.counselor
  (id, tenant_id, org_id, user_id, name_enc, name_masked, specialties, service_mode, status)
VALUES (
  '88888888-8888-4888-8888-888888888881',
  '22222222-2222-4222-8222-222222222222',
  '77777777-7777-4777-8777-777777777771',
  '44444444-4444-4444-8444-444444444443',
  convert_to('陈咨询师', 'UTF8'), '陈*',
  ARRAY['青少年情绪', '家庭沟通'], ARRAY['video', 'offline'], 'active'
)
ON CONFLICT (id) DO UPDATE SET org_id = EXCLUDED.org_id, status = 'active';

INSERT INTO app.alert
  (id, tenant_id, school_id, student_id, source, level, status, score, reasons, sla_due_at, dedup_key)
VALUES (
  'cccccccc-cccc-4ccc-8ccc-ccccccccccc1',
  '22222222-2222-4222-8222-222222222222',
  '22222222-2222-4222-8222-222222222222',
  '55555555-5555-4555-8555-555555555551',
  'assessment', 'yellow', 'confirmed', 62,
  '[{"code":"demo_case","message":"个案授权演示"}]'::jsonb,
  now() - interval '1 day', 'seed-counselor-video'
)
ON CONFLICT (id) DO UPDATE SET status = 'confirmed';

INSERT INTO app.case_file
  (id, tenant_id, school_id, student_id, alert_id, level, status, owner_user_id, confidentiality)
VALUES (
  'dddddddd-dddd-4ddd-8ddd-ddddddddddd1',
  '22222222-2222-4222-8222-222222222222',
  '22222222-2222-4222-8222-222222222222',
  '55555555-5555-4555-8555-555555555551',
  'cccccccc-cccc-4ccc-8ccc-ccccccccccc1',
  'yellow', 'serving', '44444444-4444-4444-8444-444444444441', 'standard'
)
ON CONFLICT (id) DO UPDATE SET status = 'serving';

UPDATE app.alert
SET current_case_id = 'dddddddd-dddd-4ddd-8ddd-ddddddddddd1'
WHERE id = 'cccccccc-cccc-4ccc-8ccc-ccccccccccc1';

INSERT INTO app.service_order
  (id, tenant_id, school_id, case_id, student_id, org_id, counselor_id,
   source, risk_level, status, priority, sla_due_at, accepted_at)
VALUES (
  'eeeeeeee-eeee-4eee-8eee-eeeeeeeeeee1',
  '22222222-2222-4222-8222-222222222222',
  '22222222-2222-4222-8222-222222222222',
  'dddddddd-dddd-4ddd-8ddd-ddddddddddd1',
  '55555555-5555-4555-8555-555555555551',
  '77777777-7777-4777-8777-777777777771',
  '88888888-8888-4888-8888-888888888881',
  'manual', 'yellow', 'in_service', 'normal', now() + interval '3 days', now()
)
ON CONFLICT (id) DO UPDATE SET status = 'in_service', counselor_id = EXCLUDED.counselor_id;

COMMIT;
