# TAP 后端骨架与本地运行

> 版本：v0.2　|　日期：2026-12-18
> 范围：P2 纵向切片——在 P1 骨架上跑通「班级码登录 → 测评作答 → 同步计分 → 预警 → 复核 → 个案 → 校级看板」
> 配套：`project-structure.md`（目录规划）、`api-spec.md`（接口语义）、`database-design.md`（库表）、`../../migrations/0001_init.sql`、`../../migrations/0002_class_code_lookup.sql`、`../../migrations/0003_v1_requirement_additions.sql`、`../../migrations/0004_video_consultation.sql`

---

## 1. 交付状态

| 项 | 实现 | 位置 | 验收 |
|---|---|---|---|
| Go 单模块 | 3 个可执行程序：API、L1 网关、Worker | `services/` | `go build ./...` 通过 |
| 业务 API | 健康检查、元数据、会话、班级码登录、S1 测评、S3 预警/个案/看板 | `services/cmd/api` | `go test -race ./...` 通过 |
| P2 测评链路 | 任务、作答会话、批量保存、同步计分、结果与效度标记 | `services/internal/assessment` | 计分单测与真实库冒烟通过 |
| P2 预警链路 | 橙/红预警、SLA、复核、个案状态机、审计与 outbox | `services/internal/alert` | 复核/流转/版本冲突验证通过 |
| P2 看板 | 学生数、任务完成率、风险分布、待复核与超时预警 | `services/internal/reporting` | 校级/班级范围聚合验证通过 |
| 迁移执行 | 版本表、校验和、咨询锁、漂移检测 | `services/internal/platform/migrate` | 空库可迁移，重复执行无副作用 |
| 会话鉴权 | HS256 令牌、7 终端 Cookie、`aud` 隔离、角色权限 | `services/internal/platform/authn`、`authz` | 跨端令牌返回 403 |
| L1 模型网关 | 渠道注册、密钥隔离、OpenAI 兼容反代、SSE 透传 | `services/cmd/ai-gateway` | 渠道密钥不出网关 |
| 契约 | OpenAPI 3.1，240 条路径、271 个操作 | `contracts/openapi/tap.v1.yaml` | 生成器与漂移校验通过；Redocly 在有网 CI 执行 |
| Worker | 超时预警与 outbox 积压轮询，不写业务表 | `services/cmd/worker` | `-once` 可执行 |

**已验证**

- `go vet ./...`、`go test -race ./...` 全部通过。
- 临时 PostgreSQL 16 集群执行 `0001`–`0004` 迁移：`app` 模式 108 张表（含分区）、16 个系统角色、58 项权限；`/readyz` 返回 200。
- `scripts/seed-dev.sh` 写入区县、学校、班级、心理老师、3 名学生、8 题量表和进行中的测评任务。
- `scripts/smoke-p2.py` 跑通班级码登录 → 作答 → 提交红色预警 → S3 复核 → 个案三级流转 → 校级看板。
- 班级范围缺少 `org_ids` 时返回 403；`If-Match` 缺失返回 422，版本过期返回 409 `CONFLICT_VERSION`。
- Redocly lint 无错误、无告警；`scripts/gen-openapi.py --check` 可阻断契约漂移。

---

## 2. 进程与入口

| 程序 | 默认监听 | 用途 | 关键约束 |
|---|---|---|---|
| `cmd/api` | `127.0.0.1:9200` | 业务 API（模块化单体） | 不直连模型厂商；租户从会话派生 |
| `cmd/ai-gateway` | `127.0.0.1:9201` | L1 协议适配与渠道路由 | 只持有厂商密钥；不导入业务领域包 |
| `cmd/worker` | 无端口 | 计分、通知、同步、升级等异步任务 | 与 API 共用领域包与迁移 |

| 路径 | 认证 | 说明 |
|---|---|---|
| `GET /healthz` | 无 | 进程存活；不检查依赖 |
| `GET /readyz` | 无 | 数据库连通与迁移状态；未就绪返回 503 |
| `GET /api/v1/meta/version` | 无 | 服务版本、环境与能力开关 |
| `GET /api/v1/meta/enums` | 无 | 枚举、终端、角色与数据范围 |
| `GET /api/v1/meta/permissions` | 会话 | 当前角色权限码 |
| `GET /api/v1/auth/session` | 会话 | 当前会话、角色与权限 |
| `POST /api/v1/auth/dev-sessions` | 无 | 仅 dev/test 开启，联调用 |
| `DELETE /api/v1/auth/session` | 无 | 清除全部终端 Cookie |
| `GET /api/v1/student/me` | S1 会话 | 会话派生的最小学生资料 |
| `POST /api/v1/auth/class-code/sessions` | 无 | 学校码 + 班级码 + 姓名哈希签发 S1 会话 |
| `GET /api/v1/student/assessment-tasks` | S1 + `assessment.take` | 学生可见任务与个人进度 |
| `GET /api/v1/student/assessment-tasks/{taskId}` | S1 | 任务说明与量表题目 |
| `POST /api/v1/student/assessment-tasks/{taskId}/sessions` | S1 | 开始或恢复作答会话 |
| `GET /api/v1/student/assessment-sessions/{sessionId}` | S1 | 断点恢复：题目、答案与进度 |
| `PATCH /api/v1/student/assessment-sessions/{sessionId}/answers` | S1 | 按 `item_id` 幂等覆盖答案 |
| `POST /api/v1/student/assessment-sessions/{sessionId}/submissions` | S1 + 幂等键 | 同步计分、更新画像并触发预警 |
| `GET /api/v1/student/assessment-sessions/{sessionId}/result` | S1 | 分数、维度、等级、效度与预警 |
| `GET /api/v1/student/ai/video-sessions` | S1 + `ai.use` | 视频咨询会话列表，游标分页 |
| `POST /api/v1/student/ai/video-sessions` | S1 + `ai.use` | 创建端侧渲染的视频会话并校验采集授权 |
| `GET /api/v1/student/ai/video-sessions/{id}` | S1 + `ai.use` | 会话状态、采集模式、质量与摘要状态 |
| `POST /api/v1/student/ai/video-sessions/{id}/signals` | S1 + `ai.use` | 批量上报白名单端侧派生特征 |
| `POST /api/v1/student/ai/video-sessions/{id}/closures` | S1 + `ai.use` | 结束会话并标记摘要就绪 |
| `GET /api/v1/student/ai/video-sessions/{id}/summary` | S1 + `ai.use` | 非诊断性多模态会话摘要 |
| `POST /api/v1/student/ai/video-sessions/{id}/clips` | S1 + `ai.use` | 独立录制授权下签发片段上传地址与留存期限 |
| `GET /api/v1/staff/students/{studentId}/video-sessions` | S3 + `video.read.staff` | 班级/学校范围内的学生会话列表，需 `X-Access-Reason` |
| `GET /api/v1/staff/video-sessions/{id}/signals` | S3 + `video.read.staff` | 聚合信号、质量与摘要，写强审计 |
| `GET /api/v1/counselor/video-sessions/{id}/signals` | S5 + `video.read.case` | 个案授权范围内的信号摘要，写强审计 |
| `GET /api/v1/staff/alerts` | S3 + 预警读权限 | 游标分页的预警队列 |
| `GET /api/v1/staff/alerts/{id}` | S3 + 预警读权限 | 命中依据、时间线与关联个案，带 `ETag` |
| `POST /api/v1/staff/alerts/{id}/reviews` | S3 + `alert.review` | 排除/确认/升级，确认时创建个案 |
| `GET /api/v1/staff/cases` | S3 + 个案读权限 | 个案列表，游标分页 |
| `GET /api/v1/staff/cases/{id}` | S3 + 个案读权限 | 个案详情与处置台账，带 `ETag` |
| `POST /api/v1/staff/cases/{id}/transitions` | S3 + `case.manage` | 个案状态流转与审计 |
| `GET /api/v1/staff/dashboard/school` | S3 + 看板权限 | 校级/班级完成率、风险与预警聚合 |

`x-tap-status: implemented` 标记以上 38 个操作；其余 233 个操作在契约中为 `planned`，按 S2/S4/S5/S6 后续切片推进。

---

## 3. 代码结构

```text
services/
├── go.mod                          # module github.com/workingmin/noopsy/services
├── cmd/
│   ├── api/main.go                 # 配置、迁移开关、HTTP 服务、优雅退出
│   ├── ai-gateway/main.go          # L1 网关进程
│   └── worker/main.go              # 异步任务进程
└── internal/
    ├── api/                        # 路由、系统处理器、会话与桩接口
    ├── aigateway/                  # 渠道注册、反代、SSE、令牌校验
    ├── worker/                     # 轮询与快照
    └── platform/
        ├── appinfo/                # 版本与服务名
        ├── authn/                  # 终端、JWT、Cookie、鉴权中间件
        ├── authz/                  # 角色权限、数据范围、权限中间件
        ├── config/                 # 环境变量解析与校验
        ├── httpx/                  # 统一响应、请求 ID、日志、CORS、体积限制
        ├── logx/                   # JSON 日志
        ├── migrate/                # 迁移加载、执行、状态
        └── store/                  # pgx 连接池、租户事务
```

依赖方向保持 `cmd → internal/api → platform`；`aigateway` 不导入业务领域包，避免厂商密钥与心理业务耦合。

---

## 4. 本地运行

**前置条件**：Go 1.24+；数据库可选（无库时 `/healthz` 正常、`/readyz` 返回 503）。

```bash
cd services
go build ./...
NOOPSY_ENV=dev AUTH_DEV_SESSIONS=true SESSION_COOKIE_SECURE=false go run ./cmd/api
```

开发环境未设置 `SESSION_SECRET` 时使用固定弱密钥并打印告警；其他环境必须提供 ≥32 字节随机值：

```bash
export SESSION_SECRET="$(openssl rand -hex 32)"
```

**连接数据库并迁移**

```bash
export DATABASE_URL="postgresql://noopsy_owner@127.0.0.1:5432/noopsy"
./scripts/migrate.sh
```

**载入开发种子并跑 P2 冒烟**

```bash
export DATABASE_URL="postgresql://noopsy_owner@127.0.0.1:5432/noopsy"
./scripts/seed-dev.sh

# API 启动后，另开终端执行
python3 scripts/smoke-p2.py --base http://127.0.0.1:9200 --student-name 林小满
```

**签发联调会话**

```bash
./scripts/dev-login.sh s1 student 林小满
curl -b /tmp/tap-s1.cookies http://127.0.0.1:9200/api/v1/student/me
```

**启动 L1 网关**

```bash
LLM_GATEWAY_TOKEN=dev-token \
LLM_CHANNELS='[{"name":"vendor-a","base_url":"https://api.example.com","api_key":"sk-...","model":"chat-pro"}]' \
go run ./cmd/ai-gateway
```

**Worker 单次执行**

```bash
NOOPSY_ENV=dev DATABASE_URL="$DATABASE_URL" go run ./cmd/worker -once
```

---

## 5. 会话与鉴权

### 5.1 终端隔离

| 终端 | `aud` | Cookie | 路径前缀 |
|---|---|---|---|
| S1 学生端 | `s1` | `tap_s1_session` | `/api/v1/student` |
| S2 家长端 | `s2` | `tap_s2_session` | `/api/v1/parent` |
| S3 教职工端 | `s3` | `tap_s3_session` | `/api/v1/staff` |
| S4a 校级管理端 | `s4a` | `tap_s4a_session` | `/api/v1/school` |
| S4b 区级管理端 | `s4b` | `tap_s4b_session` | `/api/v1/district` |
| S5 咨询服务端 | `s5` | `tap_s5_session` | `/api/v1/counselor` |
| S6 运营后台 | `s6` | `tap_s6_session` | `/api/v1/ops` |

- 终端路径只读取本终端 Cookie；Bearer 令牌按 `aud` 校验。令牌与路径终端不一致返回 `403 AUTH_TERMINAL_MISMATCH`。
- `/api/v1/auth/*` 与 `/api/v1/meta/*` 为共享路径，接受任一终端会话；登录入口与版本、枚举接口匿名可访问。
- Cookie 为 `HttpOnly`、`SameSite=Lax`；`Secure` 在 dev 默认关闭，测试与生产默认开启。

### 5.2 令牌声明

| 声明 | 示例 | 用途 |
|---|---|---|
| `sub` | `dev-student` | 用户 ID |
| `aud` | `s1` | 终端受众 |
| `tenant_id` | `0193a0...` | 当前租户 |
| `org_ids` | `["0193b1..."]` | 角色关联组织 |
| `role` | `student` | 活动角色 |
| `scope` | `self` | 数据范围 |
| `amr` | `["pwd","sms"]` | 认证方式 |
| `iat` / `exp` / `jti` | — | 签发、过期、唯一标识 |

- 算法固定 HS256；密钥长度 dev 至少 16 字节，其他环境至少 32 字节。
- 默认有效期 2 小时（`AUTH_SESSION_TTL`）。空闲 30 分钟失效需要服务端会话表或 Redis，随 P2 引入。
- 开发会话由 `AUTH_DEV_SESSIONS` 控制，`NOOPSY_ENV=prod` 时无条件返回 404。

### 5.3 权限判定

- 角色与权限来自 `0001_init.sql`：16 个系统角色、58 项权限码。
- 路由通过 `authz.RequireAny("alert.read.school","alert.read.class")` 声明权限，缺失返回 `403 FORBIDDEN` 并附所需权限。
- 数据范围为粗粒度闸门（`self < class < school < district < org < tenant < platform`）；最终以数据库 RLS 为准。
- `store.WithTenant` 在事务内设置 `app.tenant_id` 与 `app.tenant_scope`，对应迁移中的 `current_tenant()` 与 `tenant_scope()`。

---

## 6. 契约生成与校验

```bash
python3 scripts/gen-openapi.py          # 重新生成
python3 scripts/gen-openapi.py --check  # CI 漂移检测
npx @redocly/cli@2 lint contracts/openapi/tap.v1.yaml
```

- `docs/engineering/api-spec.md` 的表格是端点索引；生成器补充统一响应、错误码、安全方案、公共参数与 10 个核心请求/响应模型。
- 每个操作带 `x-tap-function`、`x-tap-data-scope`、`x-tap-aud`、`x-tap-status`；AI 对话额外标记 `x-tap-sse`。
- 为避免 `/school/users/imports/{id}` 与 `/school/users/{id}/...` 的路径歧义，导入接口调整为 `/school/user-imports` 与 `/school/user-imports/{id}`。
- 生成产物禁止手改；字段与枚举以契约为准，`docs/` 只做语义解释。

---

## 7. 迁移机制

| 项 | 约定 |
|---|---|
| 命名 | `NNNN_lower_snake_case.sql`，四位序号递增 |
| 事务 | 每个文件自带 `BEGIN/COMMIT`；执行器以简单协议整批执行 |
| 版本表 | `public.schema_migration`（version、name、checksum、duration_ms、applied_by、applied_at） |
| 并发 | `pg_advisory_lock` 串行化多实例迁移 |
| 漂移 | 已应用文件校验和不一致立即阻断，`/readyz` 返回 503 |
| 入口 | `cmd/api -migrate`；`DB_AUTO_MIGRATE` 默认关闭 |

- 迁移使用 `noopsy_owner`；API 使用 `noopsy_app`；跨租户报表使用 `noopsy_platform`。账号与授权在部署阶段创建。
- 版本记录在该文件事务提交后写入；若提交成功但记录失败，重跑会在重复对象处失败，需人工核对。迁移文件应尽量使用 `IF NOT EXISTS` 等幂等写法。
- 分区表、RLS 与触发器由迁移维护，API 启动只校验版本，不修改 Schema。

---

## 8. L1 模型网关

| 路由 | 认证 | 行为 |
|---|---|---|
| `GET /healthz` | 无 | 进程存活 |
| `GET /readyz` | 无 | 至少一个渠道可用返回 200，否则 503 |
| `GET /v1/channels` | 网关令牌 | 返回渠道名、协议、上游主机、模型与密钥是否配置 |
| `POST /v1/chat/completions` | 网关令牌 | 转发至首个渠道，透传 SSE |

- `LLM_CHANNELS` 为 JSON 数组，字段：`name`、`protocol`（P1 仅 `openai_chat`）、`base_url`、`api_key`、`model`、`timeout_seconds`。
- 入站 `Authorization` 与 `Cookie` 在转发前移除，替换为渠道密钥；响应标记 `X-Tap-Channel`。
- 上游超时映射 `504 AI_TIMEOUT`，其他失败映射 `503 AI_UPSTREAM_UNAVAILABLE`；不记录请求与响应正文。
- 业务侧只配置 `LLM_GATEWAY_URL` 与 `LLM_GATEWAY_TOKEN`；厂商密钥只存在于网关进程环境。

---

## 9. 环境变量

| 变量 | 默认 | 适用 | 说明 |
|---|---|---|---|
| `NOOPSY_ENV` | `dev` | 全部 | `dev/test/staging/prod` |
| `API_PORT` / `API_ADDR` | `9200` / `127.0.0.1:9200` | API | 监听地址 |
| `SESSION_SECRET` | dev 弱密钥 | API | 令牌签名密钥 |
| `SESSION_COOKIE_DOMAIN` | 空 | API | 留空为 Host-only |
| `SESSION_COOKIE_SECURE` | dev 关、其他开 | API | HTTPS Cookie |
| `AUTH_SESSION_TTL` | `2h` | API | 会话有效期 |
| `AUTH_DEV_SESSIONS` | dev 开、其他关 | API | 开发会话开关 |
| `DATABASE_URL` | 空 | API/Worker | 空则仅存活检查可用 |
| `DB_MAX_CONNS` | `10` | API | 连接池上限 |
| `DB_AUTO_MIGRATE` | `false` | API | 启动前自动迁移 |
| `NOOPSY_MIGRATIONS_DIR` | 自动查找 | API | 迁移目录 |
| `CORS_ALLOWED_ORIGINS` | dev 本地源 | API | 逗号分隔 |
| `HTTP_MAX_BODY_BYTES` | `1048576` | API | JSON 请求体上限 |
| `HTTP_SHUTDOWN_TIMEOUT` | `20s` | 全部 | 优雅退出 |
| `LOG_LEVEL` | `info` | 全部 | `debug/info/warn/error` |
| `LLM_GATEWAY_URL` | 空 | API | L1 网关地址 |
| `LLM_GATEWAY_TOKEN` | 空 | API/网关 | 业务访问网关的共享令牌 |
| `AI_GATEWAY_ADDR` | `127.0.0.1:9201` | 网关 | 监听地址 |
| `LLM_CHANNELS` | 空 | 网关 | 渠道 JSON 数组 |
| `WORKER_TICK` | `30s` | Worker | 轮询间隔 |

部署变量模板见 `../../deploy/conf/env.example`；真实值写入服务器 `/usr/local/services/noopsy/conf/env`，权限 600。

---

## 10. 测试覆盖

| 层级 | 命令 | 覆盖内容 |
|---|---|---|
| 单元 | `go test ./...` | 令牌、终端错配、权限、迁移校验和、网关密钥隔离、计分/反向题/多选/效度 |
| 路由 | `go test ./internal/api` | 健康与就绪、开发登录、会话、跨角色 403、无数据库 503、请求 ID |
| 集成 | `scripts/smoke-p2.py` | 真实库下登录、测评、计分、预警、复核、个案流转、看板 |
| 契约 | `scripts/gen-openapi.py --check` | 生成漂移 |
| 契约 lint | `redocly lint` | 结构、引用、路径歧义 |
| 手工 | 临时 PostgreSQL 集群 | 迁移、幂等重跑、readyz、Worker 计数 |

尚未覆盖：SSE 流、幂等键持久化去重、限流、RLS 越权矩阵。越权矩阵进入 `tests/integration/authz`；幂等键表与 Redis 会话空闲超时进入 P3。

---

## 11. P2 纵向切片

### 11.1 测评与计分

- 班级码登录由 `app.resolve_class_code()` 以 `SECURITY DEFINER` 执行，按学校码、班级码与姓名的 SHA-256 匹配；同名同班返回 `409 IDENTITY_AMBIGUOUS`。
- `PATCH .../answers` 按 `item_id` 幂等覆盖，只允许 `in_progress` 会话；提交时校验所有题目已作答。
- 计分在提交事务内同步完成：锁定会话 → 加载量表和答案 → 计算总分/维度分 → 写 `assessment_result` → 会话置 `scored` → 任务目标置 `submitted` → 更新 `student_profile`。
- `scoring_rule.bands` 定义等级区间，`validity` 支持 `too_fast` 与 `straight_lining`；反向题按 `maxOption × 题数 − 原始分` 计分，权重默认 1。

### 11.2 预警与个案

- 仅橙色/红色结果生成预警；`dedup_key = assessment:<task_id>:<student_id>`，红色 SLA 5 分钟、橙色 30 分钟。
- 预警创建同时写 `alert_event`、`student_event` 与 `outbox_event('alert.created')`。
- S3 复核使用 `If-Match` 乐观锁；`exclude` / `escalate` / `confirm` 分别落到 `excluded` / `escalated` / `confirmed`，确认时创建 `case_file` 并写处置台账。
- 个案状态机：`self_help → retest/referred_org`、`retest → referred_org/closed`、`referred_org|referred_medical → serving`、`serving → follow_up/referred_medical`、`follow_up → closed`、`closed → reopen`。
- 复核与流转均写 `audit_log` 和 `case.transitioned` outbox；读取详情写 `alert.read` / `case.read` 访问审计。

### 11.3 范围与看板

- `school` 范围按 `school_id` 过滤；`class` 范围必须携带 `org_ids`，否则 403，并在列表、详情、流转与看板中统一按 `org_unit_id` 限定。
- 校级看板聚合学生数、任务目标数、提交数、完成率、最新风险分布、待复核/超时预警与最近 10 个任务进度。

### 11.4 当前边界

- `Idempotency-Key` 目前只做必填与长度校验，未持久化；网络重试复核可能返回 409，需在 P3 增加幂等键表。
- 班级码登录尚未接入限流、设备指纹风控与只读结果会话；这些与 S1 安全加固一并推进。
- Worker 仍不执行计分；P2 选择同步计分以保证结果与预警在同一事务内一致。
