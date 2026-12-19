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
  ('44444444-4444-4444-8444-444444444443', '22222222-2222-4222-8222-222222222222', 'chen.consult', '陈咨询师', 'active'),
  ('44444444-4444-4444-8444-444444444444', '22222222-2222-4222-8222-222222222222', 'zhao.principal', '赵校长', 'active'),
  ('44444444-4444-4444-8444-444444444445', '22222222-2222-4222-8222-222222222222', 'li.headteacher', '李老师', 'active')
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
  ),
  (
    '44444444-4444-4444-8444-444444444454',
    '22222222-2222-4222-8222-222222222222',
    '44444444-4444-4444-8444-444444444444',
    (SELECT id FROM app.role WHERE tenant_id IS NULL AND code = 'school_leader'),
    NULL, 'school', 'active'
  ),
  (
    '44444444-4444-4444-8444-444444444455',
    '22222222-2222-4222-8222-222222222222',
    '44444444-4444-4444-8444-444444444445',
    (SELECT id FROM app.role WHERE tenant_id IS NULL AND code = 'head_teacher'),
    '33333333-3333-4333-8333-333333333332', 'class', 'active'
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
   sha256(convert_to('2026070303', 'UTF8')), sha256(convert_to('周可欣', 'UTF8')), convert_to('周可欣', 'UTF8'), '周*', 'female'),
  ('55555555-5555-4555-8555-555555555554', '22222222-2222-4222-8222-222222222222', '22222222-2222-4222-8222-222222222222',
   '33333333-3333-4333-8333-333333333332', NULL,
   sha256(convert_to('2026070304', 'UTF8')), sha256(convert_to('赵子墨', 'UTF8')), convert_to('赵子墨', 'UTF8'), '赵*', 'male'),
  ('55555555-5555-4555-8555-555555555555', '22222222-2222-4222-8222-222222222222', '22222222-2222-4222-8222-222222222222',
   '33333333-3333-4333-8333-333333333332', NULL,
   sha256(convert_to('2026070305', 'UTF8')), sha256(convert_to('孙雨桐', 'UTF8')), convert_to('孙雨桐', 'UTF8'), '孙*', 'female'),
  ('55555555-5555-4555-8555-555555555556', '22222222-2222-4222-8222-222222222222', '22222222-2222-4222-8222-222222222222',
   '33333333-3333-4333-8333-333333333332', NULL,
   sha256(convert_to('2026070306', 'UTF8')), sha256(convert_to('吴嘉禾', 'UTF8')), convert_to('吴嘉禾', 'UTF8'), '吴*', 'male'),
  ('55555555-5555-4555-8555-555555555557', '22222222-2222-4222-8222-222222222222', '22222222-2222-4222-8222-222222222222',
   '33333333-3333-4333-8333-333333333332', NULL,
   sha256(convert_to('2026070307', 'UTF8')), sha256(convert_to('李思远', 'UTF8')), convert_to('李思远', 'UTF8'), '李*', 'male'),
  ('55555555-5555-4555-8555-555555555558', '22222222-2222-4222-8222-222222222222', '22222222-2222-4222-8222-222222222222',
   '33333333-3333-4333-8333-333333333332', NULL,
   sha256(convert_to('2026070308', 'UTF8')), sha256(convert_to('郑安然', 'UTF8')), convert_to('郑安然', 'UTF8'), '郑*', 'female'),
  ('55555555-5555-4555-8555-555555555559', '22222222-2222-4222-8222-222222222222', '22222222-2222-4222-8222-222222222222',
   '33333333-3333-4333-8333-333333333332', NULL,
   sha256(convert_to('2026070309', 'UTF8')), sha256(convert_to('王梓涵', 'UTF8')), convert_to('王梓涵', 'UTF8'), '王*', 'female'),
  ('55555555-5555-4555-8555-55555555555a', '22222222-2222-4222-8222-222222222222', '22222222-2222-4222-8222-222222222222',
   '33333333-3333-4333-8333-333333333332', NULL,
   sha256(convert_to('2026070310', 'UTF8')), sha256(convert_to('刘星辰', 'UTF8')), convert_to('刘星辰', 'UTF8'), '刘*', 'male'),
  ('55555555-5555-4555-8555-55555555555b', '22222222-2222-4222-8222-222222222222', '22222222-2222-4222-8222-222222222222',
   '33333333-3333-4333-8333-333333333332', NULL,
   sha256(convert_to('2026070311', 'UTF8')), sha256(convert_to('何雨欣', 'UTF8')), convert_to('何雨欣', 'UTF8'), '何*', 'female'),
  ('55555555-5555-4555-8555-55555555555c', '22222222-2222-4222-8222-222222222222', '22222222-2222-4222-8222-222222222222',
   '33333333-3333-4333-8333-333333333332', NULL,
   sha256(convert_to('2026070312', 'UTF8')), sha256(convert_to('徐子涵', 'UTF8')), convert_to('徐子涵', 'UTF8'), '徐*', 'female')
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

INSERT INTO app.assessment_task_target
  (id, tenant_id, task_id, student_id, org_unit_id, status, submitted_at)
VALUES
  ('99999999-9999-4999-8999-999999999991', '22222222-2222-4222-8222-222222222222', '88888888-8888-4888-8888-888888888881', '55555555-5555-4555-8555-555555555551', '33333333-3333-4333-8333-333333333332', 'pending', NULL),
  ('99999999-9999-4999-8999-999999999992', '22222222-2222-4222-8222-222222222222', '88888888-8888-4888-8888-888888888881', '55555555-5555-4555-8555-555555555552', '33333333-3333-4333-8333-333333333332', 'submitted', now() - interval '3 days'),
  ('99999999-9999-4999-8999-999999999993', '22222222-2222-4222-8222-222222222222', '88888888-8888-4888-8888-888888888881', '55555555-5555-4555-8555-555555555553', '33333333-3333-4333-8333-333333333332', 'submitted', now() - interval '2 days'),
  ('99999999-9999-4999-8999-999999999994', '22222222-2222-4222-8222-222222222222', '88888888-8888-4888-8888-888888888881', '55555555-5555-4555-8555-555555555554', '33333333-3333-4333-8333-333333333332', 'submitted', now() - interval '2 days'),
  ('99999999-9999-4999-8999-999999999995', '22222222-2222-4222-8222-222222222222', '88888888-8888-4888-8888-888888888881', '55555555-5555-4555-8555-555555555555', '33333333-3333-4333-8333-333333333332', 'submitted', now() - interval '1 day'),
  ('99999999-9999-4999-8999-999999999996', '22222222-2222-4222-8222-222222222222', '88888888-8888-4888-8888-888888888881', '55555555-5555-4555-8555-555555555556', '33333333-3333-4333-8333-333333333332', 'submitted', now() - interval '1 day'),
  ('99999999-9999-4999-8999-999999999997', '22222222-2222-4222-8222-222222222222', '88888888-8888-4888-8888-888888888881', '55555555-5555-4555-8555-555555555557', '33333333-3333-4333-8333-333333333332', 'submitted', now() - interval '1 day'),
  ('99999999-9999-4999-8999-999999999998', '22222222-2222-4222-8222-222222222222', '88888888-8888-4888-8888-888888888881', '55555555-5555-4555-8555-555555555558', '33333333-3333-4333-8333-333333333332', 'in_progress', NULL),
  ('99999999-9999-4999-8999-999999999999', '22222222-2222-4222-8222-222222222222', '88888888-8888-4888-8888-888888888881', '55555555-5555-4555-8555-555555555559', '33333333-3333-4333-8333-333333333332', 'pending', NULL),
  ('99999999-9999-4999-8999-99999999999a', '22222222-2222-4222-8222-222222222222', '88888888-8888-4888-8888-888888888881', '55555555-5555-4555-8555-55555555555a', '33333333-3333-4333-8333-333333333332', 'pending', NULL),
  ('99999999-9999-4999-8999-99999999999b', '22222222-2222-4222-8222-222222222222', '88888888-8888-4888-8888-888888888881', '55555555-5555-4555-8555-55555555555b', '33333333-3333-4333-8333-333333333332', 'in_progress', NULL),
  ('99999999-9999-4999-8999-99999999999c', '22222222-2222-4222-8222-222222222222', '88888888-8888-4888-8888-888888888881', '55555555-5555-4555-8555-55555555555c', '33333333-3333-4333-8333-333333333332', 'pending', NULL)
ON CONFLICT (task_id, student_id) DO UPDATE SET
  org_unit_id = EXCLUDED.org_unit_id,
  status = EXCLUDED.status,
  submitted_at = EXCLUDED.submitted_at;

-- 已提交测评：除林小满外预置 6 份结果，保证 S3/S4a 首次打开就能看到风险分布。
INSERT INTO app.assessment_session
  (id, tenant_id, task_id, student_id, status, started_at, submitted_at, duration_seconds, validity)
VALUES
  ('acacacac-acac-4cac-8cac-acacacacac02', '22222222-2222-4222-8222-222222222222', '88888888-8888-4888-8888-888888888881', '55555555-5555-4555-8555-555555555552', 'scored', now() - interval '3 days 8 minutes', now() - interval '3 days', 480, '{"duration_ok":true}'::jsonb),
  ('acacacac-acac-4cac-8cac-acacacacac03', '22222222-2222-4222-8222-222222222222', '88888888-8888-4888-8888-888888888881', '55555555-5555-4555-8555-555555555553', 'scored', now() - interval '2 days 6 minutes', now() - interval '2 days', 360, '{"duration_ok":true}'::jsonb),
  ('acacacac-acac-4cac-8cac-acacacacac04', '22222222-2222-4222-8222-222222222222', '88888888-8888-4888-8888-888888888881', '55555555-5555-4555-8555-555555555554', 'scored', now() - interval '2 days 7 minutes', now() - interval '2 days', 420, '{"duration_ok":true}'::jsonb),
  ('acacacac-acac-4cac-8cac-acacacacac05', '22222222-2222-4222-8222-222222222222', '88888888-8888-4888-8888-888888888881', '55555555-5555-4555-8555-555555555555', 'scored', now() - interval '1 day 5 minutes', now() - interval '1 day', 300, '{"duration_ok":true}'::jsonb),
  ('acacacac-acac-4cac-8cac-acacacacac06', '22222222-2222-4222-8222-222222222222', '88888888-8888-4888-8888-888888888881', '55555555-5555-4555-8555-555555555556', 'scored', now() - interval '1 day 6 minutes', now() - interval '1 day', 360, '{"duration_ok":true}'::jsonb),
  ('acacacac-acac-4cac-8cac-acacacacac07', '22222222-2222-4222-8222-222222222222', '88888888-8888-4888-8888-888888888881', '55555555-5555-4555-8555-555555555557', 'scored', now() - interval '1 day 7 minutes', now() - interval '1 day', 420, '{"duration_ok":true}'::jsonb)
ON CONFLICT (task_id, student_id) DO NOTHING;

INSERT INTO app.assessment_result
  (id, tenant_id, session_id, instrument_id, total_score, dimension_scores, risk_level, validity, scoring_version, scored_at)
VALUES
  ('adadadad-adad-4dad-8dad-adadadadad02', '22222222-2222-4222-8222-222222222222', 'acacacac-acac-4cac-8cac-acacacacac02', '66666666-6666-4666-8666-666666666661', 14, '{"mood":6,"sleep":5,"stress":3}'::jsonb, 'orange', '{"duration_ok":true}'::jsonb, 'demo-1.0', now() - interval '3 days'),
  ('adadadad-adad-4dad-8dad-adadadadad03', '22222222-2222-4222-8222-222222222222', 'acacacac-acac-4cac-8cac-acacacacac03', '66666666-6666-4666-8666-666666666661', 25, '{"mood":10,"sleep":8,"stress":7}'::jsonb, 'red', '{"duration_ok":true}'::jsonb, 'demo-1.0', now() - interval '2 days'),
  ('adadadad-adad-4dad-8dad-adadadadad04', '22222222-2222-4222-8222-222222222222', 'acacacac-acac-4cac-8cac-acacacacac04', '66666666-6666-4666-8666-666666666661', 10, '{"mood":4,"sleep":3,"stress":3}'::jsonb, 'yellow', '{"duration_ok":true}'::jsonb, 'demo-1.0', now() - interval '2 days'),
  ('adadadad-adad-4dad-8dad-adadadadad05', '22222222-2222-4222-8222-222222222222', 'acacacac-acac-4cac-8cac-acacacacac05', '66666666-6666-4666-8666-666666666661', 4, '{"mood":1,"sleep":2,"stress":1}'::jsonb, 'green', '{"duration_ok":true}'::jsonb, 'demo-1.0', now() - interval '1 day'),
  ('adadadad-adad-4dad-8dad-adadadadad06', '22222222-2222-4222-8222-222222222222', 'acacacac-acac-4cac-8cac-acacacacac06', '66666666-6666-4666-8666-666666666661', 2, '{"mood":1,"sleep":0,"stress":1}'::jsonb, 'green', '{"duration_ok":true}'::jsonb, 'demo-1.0', now() - interval '1 day'),
  ('adadadad-adad-4dad-8dad-adadadadad07', '22222222-2222-4222-8222-222222222222', 'acacacac-acac-4cac-8cac-acacacacac07', '66666666-6666-4666-8666-666666666661', 6, '{"mood":2,"sleep":2,"stress":2}'::jsonb, 'green', '{"duration_ok":true}'::jsonb, 'demo-1.0', now() - interval '1 day')
ON CONFLICT (session_id) DO UPDATE SET
  total_score = EXCLUDED.total_score, dimension_scores = EXCLUDED.dimension_scores,
  risk_level = EXCLUDED.risk_level, scored_at = EXCLUDED.scored_at;

INSERT INTO app.student_profile (id, tenant_id, student_id, risk_level, risk_updated_at, tags, last_assessment_at)
VALUES
  ('aeaeaeae-aeae-4eae-8eae-aeaeaeaeae02', '22222222-2222-4222-8222-222222222222', '55555555-5555-4555-8555-555555555552', 'orange', now() - interval '3 days', ARRAY['情绪'], now() - interval '3 days'),
  ('aeaeaeae-aeae-4eae-8eae-aeaeaeaeae03', '22222222-2222-4222-8222-222222222222', '55555555-5555-4555-8555-555555555553', 'red', now() - interval '2 days', ARRAY['情绪', '睡眠'], now() - interval '2 days'),
  ('aeaeaeae-aeae-4eae-8eae-aeaeaeaeae04', '22222222-2222-4222-8222-222222222222', '55555555-5555-4555-8555-555555555554', 'yellow', now() - interval '2 days', ARRAY['压力'], now() - interval '2 days'),
  ('aeaeaeae-aeae-4eae-8eae-aeaeaeaeae05', '22222222-2222-4222-8222-222222222222', '55555555-5555-4555-8555-555555555555', 'green', now() - interval '1 day', ARRAY[]::text[], now() - interval '1 day'),
  ('aeaeaeae-aeae-4eae-8eae-aeaeaeaeae06', '22222222-2222-4222-8222-222222222222', '55555555-5555-4555-8555-555555555556', 'green', now() - interval '1 day', ARRAY[]::text[], now() - interval '1 day'),
  ('aeaeaeae-aeae-4eae-8eae-aeaeaeaeae07', '22222222-2222-4222-8222-222222222222', '55555555-5555-4555-8555-555555555557', 'green', now() - interval '1 day', ARRAY[]::text[], now() - interval '1 day')
ON CONFLICT (student_id) DO UPDATE SET
  risk_level = EXCLUDED.risk_level, risk_updated_at = EXCLUDED.risk_updated_at,
  tags = EXCLUDED.tags, last_assessment_at = EXCLUDED.last_assessment_at;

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

-- S3/S4a 演示队列：1 红 1 橙 1 黄待复核，另有已确认/已排除历史。
INSERT INTO app.alert
  (id, tenant_id, school_id, student_id, source, level, status, score, reasons, sla_due_at, dedup_key, created_at, updated_at, reviewed_at)
VALUES
  ('cccccccc-cccc-4ccc-8ccc-ccccccccccc2', '22222222-2222-4222-8222-222222222222', '22222222-2222-4222-8222-222222222222',
   '55555555-5555-4555-8555-555555555553', 'dialog', 'red', 'pending_review', 88,
   '[{"code":"dialog.risk_phrase","message":"对话中出现持续无助与告别表达","weight":0.88}]'::jsonb,
   now() + interval '18 hours', 'seed-dialog-zhou', now() - interval '6 hours', now() - interval '6 hours', NULL),
  ('cccccccc-cccc-4ccc-8ccc-ccccccccccc3', '22222222-2222-4222-8222-222222222222', '22222222-2222-4222-8222-222222222222',
   '55555555-5555-4555-8555-555555555556', 'assessment', 'orange', 'confirmed', 71,
   '[{"code":"scale.band","message":"量表总分落入橙色区间","score":10}]'::jsonb,
   now() - interval '1 day', 'seed-assessment-wu', now() - interval '3 days', now() - interval '2 days', now() - interval '2 days'),
  ('cccccccc-cccc-4ccc-8ccc-ccccccccccc4', '22222222-2222-4222-8222-222222222222', '22222222-2222-4222-8222-222222222222',
   '55555555-5555-4555-8555-555555555555', 'assessment', 'yellow', 'excluded', 44,
   '[{"code":"scale.band","message":"量表总分落入黄色区间","score":4}]'::jsonb,
   now() - interval '2 days', 'seed-assessment-sun', now() - interval '5 days', now() - interval '4 days', now() - interval '4 days'),
  ('cccccccc-cccc-4ccc-8ccc-ccccccccccc5', '22222222-2222-4222-8222-222222222222', '22222222-2222-4222-8222-222222222222',
   '55555555-5555-4555-8555-555555555554', 'assessment', 'yellow', 'pending_review', 40,
   '[{"code":"scale.band","message":"量表总分落入黄色区间","score":10}]'::jsonb,
   now() + interval '2 days', 'seed-assessment-zhao', now() - interval '2 hours', now() - interval '2 hours', NULL),
  ('cccccccc-cccc-4ccc-8ccc-ccccccccccc6', '22222222-2222-4222-8222-222222222222', '22222222-2222-4222-8222-222222222222',
   '55555555-5555-4555-8555-555555555552', 'assessment', 'orange', 'pending_review', 66,
   '[{"code":"scale.band","message":"量表总分落入橙色区间","score":14}]'::jsonb,
   now() - interval '2 hours', 'seed-assessment-chen-pending', now() - interval '1 day', now() - interval '1 day', NULL)
ON CONFLICT (id) DO UPDATE SET
  status = EXCLUDED.status, level = EXCLUDED.level, score = EXCLUDED.score,
  reasons = EXCLUDED.reasons, sla_due_at = EXCLUDED.sla_due_at, reviewed_at = EXCLUDED.reviewed_at;

INSERT INTO app.case_file
  (id, tenant_id, school_id, student_id, alert_id, level, status, owner_user_id, confidentiality)
VALUES (
  'dddddddd-dddd-4ddd-8ddd-ddddddddddd2',
  '22222222-2222-4222-8222-222222222222',
  '22222222-2222-4222-8222-222222222222',
  '55555555-5555-4555-8555-555555555556',
  'cccccccc-cccc-4ccc-8ccc-ccccccccccc3',
  'orange', 'serving', '44444444-4444-4444-8444-444444444441', 'standard'
)
ON CONFLICT (id) DO UPDATE SET status = 'serving', owner_user_id = EXCLUDED.owner_user_id;

UPDATE app.alert
SET current_case_id = 'dddddddd-dddd-4ddd-8ddd-ddddddddddd2'
WHERE id = 'cccccccc-cccc-4ccc-8ccc-ccccccccccc3';

INSERT INTO app.alert_event (id, tenant_id, alert_id, from_status, to_status, action, actor_id, note, created_at)
VALUES
  ('afafafaf-afaf-4faf-8faf-afafafafaf01', '22222222-2222-4222-8222-222222222222', 'cccccccc-cccc-4ccc-8ccc-ccccccccccc1', NULL, 'pending_review', 'created', NULL, '测评结果触发预警', now() - interval '6 days'),
  ('afafafaf-afaf-4faf-8faf-afafafafaf02', '22222222-2222-4222-8222-222222222222', 'cccccccc-cccc-4ccc-8ccc-ccccccccccc1', 'pending_review', 'confirmed', 'review_confirm', '44444444-4444-4444-8444-444444444441', '已与班主任核实，建立个案', now() - interval '5 days'),
  ('afafafaf-afaf-4faf-8faf-afafafafaf03', '22222222-2222-4222-8222-222222222222', 'cccccccc-cccc-4ccc-8ccc-ccccccccccc2', NULL, 'pending_review', 'created', NULL, 'AI 对话风险短语命中', now() - interval '6 hours'),
  ('afafafaf-afaf-4faf-8faf-afafafafaf04', '22222222-2222-4222-8222-222222222222', 'cccccccc-cccc-4ccc-8ccc-ccccccccccc3', NULL, 'pending_review', 'created', NULL, '量表总分落入橙色区间', now() - interval '3 days'),
  ('afafafaf-afaf-4faf-8faf-afafafafaf05', '22222222-2222-4222-8222-222222222222', 'cccccccc-cccc-4ccc-8ccc-ccccccccccc3', 'pending_review', 'confirmed', 'review_confirm', '44444444-4444-4444-8444-444444444441', '安排心理老师面谈，转入个案', now() - interval '2 days'),
  ('afafafaf-afaf-4faf-8faf-afafafafaf06', '22222222-2222-4222-8222-222222222222', 'cccccccc-cccc-4ccc-8ccc-ccccccccccc4', NULL, 'pending_review', 'created', NULL, '量表总分落入黄色区间', now() - interval '5 days'),
  ('afafafaf-afaf-4faf-8faf-afafafafaf07', '22222222-2222-4222-8222-222222222222', 'cccccccc-cccc-4ccc-8ccc-ccccccccccc4', 'pending_review', 'excluded', 'review_exclude', '44444444-4444-4444-8444-444444444441', '结合课堂观察排除风险', now() - interval '4 days'),
  ('afafafaf-afaf-4faf-8faf-afafafafaf08', '22222222-2222-4222-8222-222222222222', 'cccccccc-cccc-4ccc-8ccc-ccccccccccc5', NULL, 'pending_review', 'created', NULL, '量表总分落入黄色区间', now() - interval '2 hours'),
  ('afafafaf-afaf-4faf-8faf-afafafafaf09', '22222222-2222-4222-8222-222222222222', 'cccccccc-cccc-4ccc-8ccc-ccccccccccc6', NULL, 'pending_review', 'created', NULL, '量表总分落入橙色区间', now() - interval '1 day')
ON CONFLICT (id) DO NOTHING;

INSERT INTO app.case_action (id, tenant_id, case_id, action_type, actor_id, visibility, occurred_at)
VALUES
  ('abababab-abab-4bab-8bab-ababababab01', '22222222-2222-4222-8222-222222222222', 'dddddddd-dddd-4ddd-8ddd-ddddddddddd1', 'case_created', '44444444-4444-4444-8444-444444444441', 'school', now() - interval '5 days'),
  ('abababab-abab-4bab-8bab-ababababab02', '22222222-2222-4222-8222-222222222222', 'dddddddd-dddd-4ddd-8ddd-ddddddddddd1', 'start_serving', '44444444-4444-4444-8444-444444444441', 'school', now() - interval '4 days'),
  ('abababab-abab-4bab-8bab-ababababab03', '22222222-2222-4222-8222-222222222222', 'dddddddd-dddd-4ddd-8ddd-ddddddddddd2', 'case_created', '44444444-4444-4444-8444-444444444441', 'school', now() - interval '2 days'),
  ('abababab-abab-4bab-8bab-ababababab04', '22222222-2222-4222-8222-222222222222', 'dddddddd-dddd-4ddd-8ddd-ddddddddddd2', 'start_serving', '44444444-4444-4444-8444-444444444441', 'school', now() - interval '1 day')
ON CONFLICT (id) DO NOTHING;

COMMIT;
