-- 班级码零注册登录的受控查询
-- 背景：tenant / student 启用 RLS，登录前尚无租户上下文，需以 SECURITY DEFINER
--       函数按学校码 + 班级码 + 姓名哈希做最小字段匹配。
-- 约束：函数只返回登录与任务必需字段；调用方仍须校验任务时间窗与重名。

BEGIN;

SET LOCAL search_path = app, public;

CREATE OR REPLACE FUNCTION app.resolve_class_code(
  p_school_code text,
  p_class_code  text,
  p_name_hash   bytea
) RETURNS TABLE (
  school_tenant_id uuid,
  org_unit_id      uuid,
  class_name       text,
  student_id       uuid,
  student_user_id  uuid,
  student_name     text,
  task_id          uuid,
  task_title       text,
  task_status      app.task_status,
  task_start_at    timestamptz,
  task_end_at      timestamptz,
  instrument_id    uuid,
  instrument_name  text,
  item_count       integer
)
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = app, pg_temp
AS $$
  SELECT sc.id,
         s.org_unit_id,
         ou.name,
         s.id,
         s.user_id,
         s.name_masked,
         tk.id,
         tk.title,
         tk.status,
         tk.start_at,
         tk.end_at,
         i.id,
         i.name,
         i.item_count
  FROM app.tenant sc
  JOIN app.assessment_task tk
    ON tk.tenant_id = sc.id
   AND tk.scope->>'class_code' = p_class_code
  JOIN app.assessment_task_target tt
    ON tt.task_id = tk.id
  JOIN app.student s
    ON s.id = tt.student_id
   AND s.tenant_id = sc.id
  JOIN app.org_unit ou
    ON ou.id = s.org_unit_id
  JOIN app.instrument i
    ON i.id = tk.instrument_id
  WHERE sc.type = 'school'
    AND sc.code = p_school_code
    AND sc.status = 'active'
    AND sc.deleted_at IS NULL
    AND tk.status IN ('scheduled', 'in_progress')
    AND s.status = 'active'
    AND s.deleted_at IS NULL
    AND s.name_hash = p_name_hash
  ORDER BY tk.start_at DESC
  LIMIT 10
$$;

DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'noopsy_app') THEN
    GRANT EXECUTE ON FUNCTION app.resolve_class_code(text, text, bytea) TO noopsy_app;
  END IF;
END $$;

COMMIT;
