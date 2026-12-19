# Noopsy v1 演示版开发计划（交接版）

> 版本：v0.6　|　日期：2026-12-19　|　分支：`main`　|　状态：W1/W2 完成 / W3 四端已发布测试环境
> 目标：4 周内交付可演示测试版（Portal + S1 + S3 + S4a 首发），W4 末完成预验收演示
> 关联：`demo-plan.md`（范围、故事线与验收）、`video-readiness.md`（Gate A/B）、`../product/functional-spec.md`（F3-10/F3-11 为 P0）、`../engineering/api-spec.md`（契约口径）

---

## 1. 版本目标与边界

**目标**：把 7 个静态原型路径切换为可点击、可讲通、可重置的测试版本；已实现接口走真实 API，未实现接口走同形 fixture 并显示“演示数据”。

**交付物**

1. W2 末：Portal、S1、S3、S4a 四端发布到测试环境，故事线 A/B 可连续演示。
2. W3 末：S2、S5、S6、S4b 补齐，7 端路径全部可打开，故事线 C/D 可讲完。
3. W4 末：种子 v2、60 秒重置、离线兜底、多设备回归、两次彩排、预验收。
4. 视频 F3-10/F3-11：演示版真实打开摄像头（本地处理），但 Gate A/B 通过前**不得**对真实学生灰度。

**本版不做**

- 不接真实学生数据；全部合成数据，全站“演示环境 · 合成数据”标识。
- 不追求 232 个 planned 操作全实现；按故事线优先替换真实 API。
- 不做支付计费、不做媒体服务器/服务端虚拟人合成、不做自建转码集群。

---

## 2. 当前基线（交接起点）

### 2.1 W1 已完成

| 模块 | 交付 | 证据 |
|---|---|---|
| Monorepo | pnpm workspace、TS 基础配置、仓库内 pnpm store | `package.json`、`pnpm-workspace.yaml`、`tsconfig.base.json`、`.npmrc` |
| 共享包 | 品牌 preset、设计令牌、`DemoBadge`、API 客户端、演示数据、摄像头能力 | `packages/config`、`packages/ui`、`packages/api-client`、`packages/demo-data`、`packages/vision` |
| Portal | 7 端入口、preset 运行时切换、演示声明 | `apps/portal` |
| S1 | `/login`、首页、测评列表/作答/提交/结果、求助、AI 聊聊、我的 | `apps/s1-student` |
| 摄像头 | 先取有效 `video_capture` 授权，再本地采集并创建视频会话；暂停/关闭清理；授权不可用时降级为本地预览 | `apps/s1-student/src/components/CameraPanel.vue`、`packages/vision/src/camera.ts` |
| 后端 | 修复 `GetSession` Scan 字段数不一致；新增 `GET /api/v1/student/consents`（`consent_type`、`active_only`） | `services/internal/assessment/service.go`、`services/internal/consent/`、`services/internal/api/handlers_consent.go` |
| 契约 | OpenAPI 重新生成；新增路径标为 `implemented`；路由测试覆盖 401/503 | `contracts/openapi/tap.v1.yaml`、`services/internal/api/router_test.go` |
| 种子 | 3 名演示学生补齐 `video_capture` 授权 | `scripts/seed-dev.sql` |
| 发布配置 | `/student/*` 单独放开摄像头与 wasm/worker CSP；`deploy.sh` 改用 `<meta name="noopsy-app">` 页面标记 | `deploy/caddy/noopsy-dev.fornai.im.caddy`、`deploy/deploy.sh` |
| 演示数据标识 | `DemoBadge`、`demoInventory`、`?debug=data-source=1` 数据源清单 | `packages/demo-data/src/inventory.ts`、`apps/s1-student/src/App.vue` |

### 2.2 本次会话任务收拢

- [x] 冻结 4 周完整版范围、“演示数据”口径与摄像头边界，形成 `demo-plan.md`
- [x] 初始化 pnpm monorepo 与 `packages/{config,ui,api-client,demo-data,vision}`
- [x] 落地 Portal 启动台、7 端入口与 preset 运行时切换
- [x] 落地 S1 路由、班级码登录、首页、测评作答/提交/结果、求助、AI 聊聊、我的
- [x] 补 `GET /api/v1/student/consents`，同步 OpenAPI、路由测试与种子授权
- [x] 修复 `GetSession` 的 SELECT 字段数与 Scan 目标数不一致
- [x] 摄像头本地预览、授权会话、暂停/关闭清理与授权不可用降级
- [x] 改 Caddy `/student/*` 摄像头策略与 `deploy.sh` 页面标记
- [x] 增加演示数据清单 `?debug=data-source=1`
- [x] 完成 typecheck、build、Go 测试、测评全链路与摄像头模拟验证
- [x] 落 `POST /api/v1/auth/demo-sessions`：固定 persona、`X-Demo-Key`、2h TTL、审计
- [x] 新建 `apps/s3-staff`：工作台、预警队列/详情/复核、个案/流转、班级看板、视频摘要（fixture）
- [x] 新建 `apps/s4a-school`：校级驾驶舱、风险分布、完成率、年级对比/导出（fixture）、演示设置
- [x] 种子 v1：12 名学生、6 份测评结果、3 条待复核预警、2 个个案与时间线
- [x] 修复同浏览器多终端登录时 `/auth/session` 取错 Cookie：增加 `X-Terminal` 提示
- [x] `scripts/demo-reset.sh`：清理演示租户运行时数据、重跑种子，可选清演示会话审计；任务目标状态重复 seed 可恢复
- [ ] 真机摄像头性能与 MediaPipe/端侧特征（W2）
- [x] 发布测试环境（2026-12-19：API `20261219144544-b3746a8`；Portal/S1/S3/S4a `2026121914460x-b3746a8`；Caddy 摄像头头 `7f893cb`）
- [x] 发布 W3 四端（2026-12-19：S2 `20261219150148-1f7f5c8`、S5 `20261219150153-1f7f5c8`、S6 `20261219150154-1f7f5c8`、S4b `20261219150155-1f7f5c8`、Portal `20261219150156-1f7f5c8`）

### 2.3 已验证

- `pnpm typecheck`、`pnpm build`、`go build ./...`、`go test ./internal/api/...`、`python3 scripts/gen-openapi.py --check` 全部通过。
- S1 测评链路（周可欣）：班级码登录 → 开始作答 → 8 题 `PATCH 200` → 提交 `202` → 结果 `200`（总分 12）。
- 摄像头链路：用 `canvas.captureStream()` 模拟媒体流验证预览、帧率/亮度/动作采样、暂停、彻底关闭，以及授权接口 404 时降级为本地预览。
- Portal preset 切换、`?debug=data-source=1` 数据源清单已验证。
- 临时 PostgreSQL 16 集群实跑：4 个迁移 + `seed-dev.sql` 成功（12 学生/6 预警/2 个案/6 结果）；模拟测评提交、预警确认建个案、AI/视频会话与演示审计后，`demo-reset.sh --clear-audit` 在 1 秒内恢复初始计数并清空演示会话审计；重复执行 seed 可将任务目标从 `submitted` 恢复为 `pending`。
- 真实 API（临时 PG16 + 种子）联调：S3 persona 看到 3 条待复核、2 个个案；复核确认后变为 2 条待复核、3 个个案，S4a `/school/dashboard` 同步显示 2 条待复核；执行重置后恢复 3/2。S4a 已改用 `/school/dashboard` 与 `/school/alerts`，不再借用 `/staff/*` 会话。
- 测试环境公网验证：`/student/`、`/staff/`、`/school/` 页面标记正确；S1 班级码登录成功；S3 待复核 3、S4a 驾驶舱 12 学生/6 提交/3 待复核；线上复核确认后变为 2 待复核/3 个案，重置后恢复 3/2；`/student/` 返回 `camera=(self)`，其余端保持 `camera=()`。

### 2.4 契约盘点

- 242 个路径 / 273 个操作；`implemented` 42 个，`planned` 231 个；`gen-openapi.py --check` 无漂移。
- 已实现分布：meta/auth 8、student 17、staff 10、school 2、counselor 2、callbacks 1、health 2。
- 剩余 planned 分布：ops 52、staff 34、student 31、counselor 30、school 26、parent 24、district 20、meta 7、integrations 7。

### 2.5 工作区与环境事实

- 分支 `feat/demo-v0` 已推送到 `origin/feat/demo-v0`；`main` 不再有未提交的 P2 改动。
- 交接时先执行 `git status`；如有未提交文件，评审后提交并推送，不要丢弃。
- `deploy.sh` 仍只允许从 `main` 发布；发布前需要完成评审与合并。
- 服务端目录：`services/`（Go）；前端目录：`apps/`、`packages/`（pnpm + Vite + Vue 3）。
- 本地开发地址：Portal `http://localhost:5173/`，S1 `http://localhost:5174/student/`，S3 `http://localhost:5175/staff/`，S4a `http://localhost:5176/school/`，S2 `http://localhost:5177/parent/`，S5 `http://localhost:5178/counselor/`，S6 `http://localhost:5179/ops/`，S4b `http://localhost:5180/district/`。
- S1 开发代理：`VITE_API_PROXY=https://noopsy-dev.fornai.im`；生产环境由 Caddy 将 `/api/*` 反代到 `127.0.0.1:9200`。
- 7 端应用均已创建；S5 在单一构建内提供 `/counselor/app`（咨询师移动端）与 `/counselor/web`（机构工作台）两个入口。

### 2.6 W2 首批实施记录（2026-12-19）

| 项 | 结果 | 入口 |
|---|---|---|
| 演示会话 | `POST /api/v1/auth/demo-sessions`；persona：`s3-psy`、`s3-head`、`s4a-leader` | `services/internal/api/handlers_demo.go`，测试见 `router_test.go` |
| 演示身份种子 | 新增赵校长、李老师账号与角色；S3 心理老师/班主任、S4a 校领导 | `scripts/seed-dev.sql` |
| S3 教职工端 | 工作台、预警筛选/详情/复核、个案台账/流转、班级看板、视频摘要 fixture | `apps/s3-staff/` |
| S4a 校级端 | 驾驶舱、风险分布、完成率、待复核预警、年级/导出 fixture、品牌演示设置 | `apps/s4a-school/` |
| 多终端会话 | 新增 `X-Terminal` 提示，`/auth/session` 按终端选 Cookie | `services/internal/platform/authn/middleware.go` |
| 契约 | 242 路径 / 273 操作，implemented 42；S4a 改用 `/school/dashboard` 与 `/school/alerts`；`gen-openapi.py --check` 通过 | `contracts/openapi/tap.v1.yaml` |
| 验证 | `pnpm typecheck`、`pnpm build`、`go test ./...` 通过；S3/S4a 用 mock API 在 Chrome 走通登录、复核、建个案、流转、驾驶舱与品牌设置 | 本地 5175/5176 |
| 演示重置 | `demo-reset.sh` 清理运行时数据并重跑种子；临时 PG16 集群实测 1 秒内恢复，append-only 触发器在事务内临时关闭后恢复 | `scripts/demo-reset.sh`、`scripts/demo-reset.sql` |

**W2 剩余**：真机摄像头/MediaPipe、S3/S4a 视觉走查与种子 v2 扩容。

### 2.7 W3 四端实施记录（2026-12-19）

| 项 | 结果 | 入口 |
|---|---|---|
| S2 家长端 | 首页状态摘要、成长报告、家长课堂、隐私与授权；4 条路由全部可点通 | `apps/s2-parent/`，`/parent/` |
| S5 咨询服务端 | 单应用双入口：`/counselor/app` 今日/个案/记录/我的，`/counselor/web` 工作台/派单排班/咨询师管理/履约质控 | `apps/s5-counselor/`，`/counselor/` |
| S6 运营后台 | 运营总览、租户与学校、内容审核、模型与能力、危机值守、工单与 SLA | `apps/s6-ops/`，`/ops/` |
| S4b 区级管理端 | 区域态势大屏、预警与事件、督办工作台、学校对比、上报与导出；全链路强调聚合与样本抑制 | `apps/s4b-district/`，`/district/` |
| 共享 UI | 新增 `ConsoleLayout`、`MobileLayout`、控制台/移动样式与格式化工具；`@noopsy/ui` 补齐 `vue-router` 依赖 | `packages/ui/` |
| Portal | 7 端状态统一为“首发”；S5 卡片增加 `/counselor/app`、`/counselor/web` 两个次级入口 | `apps/portal/src/App.vue` |
| 数据口径 | S2/S5/S6/S4b 全部使用合成 fixture，页内 `DemoBadge` 标识；无新增后端接口 | 各端 `src/lib/fixtures.ts` |
| 验证 | `pnpm typecheck`、`pnpm build` 通过；本地 Chrome 逐路由冒烟 `/parent/report`、`/counselor/app`、`/counselor/web`、`/ops/review`、`/district/` 与 Portal 次级链接 | 本地 4176–4180 预览 |

**W3 发布验证**：五端已逐端发布；公网 `/parent/`、`/counselor/`、`/ops/`、`/district/` 页面标记正确，`/counselor/app` 与 `/counselor/web` 均返回 S5 页面且可直接刷新；所有新端 `permissions-policy` 保持 `camera=()`，仅 `/student/` 为 `camera=(self)`；Portal 运行时已渲染 7 张“首发”卡片与 S5 两个次级入口。

---

## 3. 剩余任务清单

> 状态口径：`已完成 / 进行中 / 未开始 / 阻塞`。任务编号用于交接排期，不替代闸门台账编号。

### 3.1 后端

| 编号 | 任务 | 状态 | 说明与完成标准 |
|---|---|---|---|
| BE-02 | `GET /api/v1/student/consents` 落地 | **已完成** | 支持 `consent_type`、`active_only`；OpenAPI、路由测试、种子已同步 |
| BE-03 | S1 视频会话接入 | **进行中** | 已带 `consent_id` 创建会话、关闭清理；待补 `signals` 上报与端侧特征 |
| BE-05 | 演示会话 `POST /api/v1/auth/demo-sessions` | **已完成** | `DEMO_MODE=true` + `X-Demo-Key`，固定 persona，TTL 2h，写审计；契约与测试已同步 |
| BE-01 | S4a 视频开关管理接口 | 未开始 | 读取/更新 `tenant.settings.video.enabled`，写 `audit_log`，权限限校级管理员 |
| BE-04 | `multimodal.session.analyze` 接网关模型 | 未开始 | 保留规则回切与灰度比例；不阻塞演示 |
| BE-06 | demo branding `GET/PUT /api/v1/demo/branding` | 可选 | 仅 `DEMO_MODE`；不启用时走 `demo-config.json` + `localStorage` |

### 3.2 前端

| 编号 | 任务 | 状态 | 说明与完成标准 |
|---|---|---|---|
| FE-01 | 底座收口 | **进行中** | 令牌、`DemoBadge`、`demoInventory`、`?debug=data-source=1` 已完成；待补 `api-client` 的 `data_source` 分流、MediaPipe/轻量人脸降级 |
| FE-02 | S3 教职工端 | **已完成（MVP）** | 工作台、预警队列、详情/复核、个案/流转、班级看板；故事线 B 可连续走通；视频摘要仍为 fixture |
| FE-03 | S4a 校级端 | **已完成（MVP）** | 驾驶舱、风险分布、完成率、待复核/超时预警、演示设置；看板接真实聚合，年级/导出用 fixture |
| FE-04 | S2/S5/S6/S4b | **已完成（MVP）** | 家长报告与授权、咨询 App/机构 Web、运营总览/审核/值守、区级大屏/督办；均为 fixture，待 W4 视觉走查与离线加固 |

### 3.3 上线闸门（决定灰度，不阻塞演示）

| 编号 | 任务 | 责任 | 完成标准 |
|---|---|---|---|
| GA-01..06 | Gate A 端侧机型兼容：Top 20 机型、低光/遮挡/弱网/发热、原始视频不出端复核、30 分钟稳定性 | QA + 客户端 + 安全 | `video-readiness/gate-tracker.md` 全部有证据与签字 |
| GB-01..08 | Gate B 未成年人生物特征合规：数据流冻结、PIPIA/DPIA、告知与撤回、供应商 DPA、删除演练、越权审计 | 法务/DPO/安全/产品 | 未签字前租户开关保持关闭 |
| C-01..05 | 灰度与回滚：配置中心开关、白名单灰度、一键回退、撤回 5 秒停采、到期删除 | 运维 + 客户端 | 回退演练记录；监控指标可查 |

### 3.4 发布与数据

| 编号 | 任务 | 状态 | 说明与完成标准 |
|---|---|---|---|
| OPS-01 | Caddy 仅对 `/student/*` 放开摄像头；补 WASM/Worker CSP | **仓库已完成，待应用** | 部署后用 `curl -sSI` 逐路径核对；其他端仍禁用 |
| OPS-02 | `build-static.sh` 映射各 app `dist/`；`deploy.sh` 按页面标记识别 | **进行中** | 页面标记已改；`FRONTEND_SRC_*` 发布链路待实跑 |
| OPS-03 | `seed-demo.sql` 幂等种子；`demo-reset.sh` 60 秒恢复 | **已完成** | 种子 v1 已扩到 12 学生/6 结果/3 待复核/2 个案；临时 PG16 集群实测重置 1 秒内恢复，发布后再在测试环境复核一次 |
| OPS-04 | 离线 fixture、API 故障降级、演示数据过滤自检 | 未开始 | 断网/断 API 不白屏；真实失败不被伪装成成功 |
| QA-01 | 按 `demo-plan.md` 第 8 节 V1–V13 验收 | 未开始 | 验收记录归档 |

---

## 4. 里程碑与关键路径

| 周次 | 日期 | 目标 | 状态 |
|---|---|---|---|
| W1 | 12/21–12/27 | 工程底座 + Portal + S1 | **已完成**（真机摄像头待补测） |
| W2 | 12/28–1/3 | S3 + S4a + 首发发布 | **已完成**（四端已发布测试环境；真机摄像头待补测） |
| W3 | 1/4–1/10 | S2 + S5 + S6 + S4b | **已完成**（四端与 Portal 已发布测试环境并完成公网验证） |
| W4 | 1/11–1/17 | 种子 v2、重置、多设备回归、彩排、预验收 | 未开始 |

**关键路径**

1. `BE-05 → FE-02/FE-03`：S3/S4a 测试环境登录依赖演示会话。
2. `FE-01 → FE-02/FE-03`：数据源标识与夹具字段需先稳定。
3. `OPS-01/02 → W2 发布`：响应头与发布链路不改，四端无法安全上线。
4. `BE-01 → FE-03`：S4a 视频开关入口依赖管理接口。
5. Gate A/B 与演示解耦：演示可用合成数据与员工出镜；真实学生灰度必须等签字。

---

## 5. 交接清单

### 5.1 必读顺序

1. `docs/delivery/demo-plan.md`：范围、故事线、周计划、验收清单。
2. 本文件：当前基线、剩余任务、验证与接手顺序。
3. `docs/delivery/video-readiness.md` 与 `video-readiness/gate-tracker.md`：闸门与签字状态。
4. `docs/engineering/api-spec.md`：契约口径与状态机。
5. `docs/engineering/backend-bootstrap.md`：本地启动、迁移、鉴权、切片说明。

### 5.2 关键文件

- 契约：`contracts/openapi/tap.v1.yaml`（`x-tap-status` 是数据源判断依据）。
- 视频后端：`services/internal/ai/`、`services/internal/storage/`、`services/internal/worker/`。
- 路由与 handler：`services/internal/api/router.go`、`handlers_video*.go`、`handlers_staff.go`、`handlers_consent.go`。
- 迁移：`migrations/0003_v1_requirement_additions.sql`、`migrations/0004_video_consultation.sql`。
- 种子与冒烟：`scripts/seed-dev.sql`、`scripts/smoke-video.py`。
- 前端：`apps/portal`、`apps/s1-student`、`packages/*`。
- 原型：`docs/prototypes/staff-web.html`、`docs/prototypes/school-admin-web.html`。
- 发布：`deploy/deploy.sh`、`deploy/build-static.sh`、`deploy/caddy/noopsy-dev.fornai.im.caddy`。

### 5.3 环境变量

`deploy/conf/env.example` 已包含视频与对象存储变量：

```
OBJECT_STORAGE_UPLOAD_BASE=
OBJECT_STORAGE_PLAYBACK_BASE=
OBJECT_STORAGE_SIGNING_KEY=
OBJECT_STORAGE_CALLBACK_SECRET=
OBJECT_STORAGE_URL_TTL=10m
```

演示会话另需 `DEMO_MODE=true`（BE-05 落地后）与 `DEMO_RESET_TOKEN`（重置入口）。

### 5.4 本地运行与验证

```bash
# 前端依赖与构建
pnpm install
pnpm typecheck
pnpm build

# Portal
pnpm --filter @noopsy/portal dev --port 5173

# S1（代理到测试环境 API）
VITE_API_PROXY=https://noopsy-dev.fornai.im \
  pnpm --filter @noopsy/s1-student dev --port 5174

# 后端测试与构建
cd services
GOCACHE=/tmp/go-build go test ./internal/api/... ./internal/assessment/...
GOCACHE=/tmp/go-build go build ./...

# 契约漂移检查
python3 scripts/gen-openapi.py --check
```

环境注意：

- Vite 监听端口需要非沙箱执行（`require_escalated`）；pnpm 安装需要联网。
- 默认 Go cache 只读，统一使用 `GOCACHE=/tmp/go-build`。
- 浏览器使用 chrome-devtools MCP；若报 “browser already running”，删除 `~/.cache/chrome-devtools-mcp/chrome-profile` 下的 `SingletonLock`、`SingletonCookie`、`SingletonSocket`。
- 修改共享包后若 HMR 未生效，重启对应 Vite 进程再验证。

### 5.5 测试账号与数据状态

- 学校码 `3301060001`、班级码 `7-3-2026`。
- 可用姓名：`林小满`（登录页默认）、`陈一诺`、`周可欣`。
- **注意**：三名种子学生当前都已有 `submitted` 测评会话，重复进入会返回“会话已提交”。要重跑完整作答，需在测试库重放 `scripts/seed-dev.sql` 或新增第 4 名种子学生。
- `林小满` 是种子中默认带完整视频授权与演示数据的账号；另两名学生的 `video_capture` 授权已补入种子。

### 5.6 协作约定

- 在本仓库 `feat/*` 分支工作，不修改其他仓库或共享工作树。
- 先改契约再改实现；`x-tap-status` 变更后跑 `gen-openapi.py --check`。
- 文档新增先确定目录，再到 `docs/README.md` 登记编号。
- 提交与合入由负责人确认。
- 网络监听、`psql`、`check.sh` 在沙箱内需申请提权。

---

## 6. 风险与依赖

| 风险 | 影响 | 对策 |
|---|---|---|
| 测试环境后端未部署 W1 修复 | 测评会话详情 500、授权接口 404 | 合并 `main` 后先发布 API；S1 当前有兼容降级 |
| `deploy.sh` 只允许 `main` | `feat/demo-v0` 无法直接发布 | 完成评审合并后再发布 |
| S3/S4a 无登录通道 | 四端预览无法登录 | W2 第一项落 BE-05 演示会话 |
| 三名种子学生均已提交测评 | 无法重复演示作答链路 | 重放种子或新增学生 |
| 摄像头真机未实测 | 首帧慢、发热、权限差异 | W2 补目标机与备用机实测；不达标降级轻量指标 |
| 232 个 planned 操作短期做不完 | 页面只能演示不能真操作 | fixture 分层 + 可见标识；优先 S1/S3/S4a 真链路 |
| Gate A/B 未通过 | 视频不能对真实学生灰度 | 演示限定合成数据/员工出镜；开关默认关闭 |
| 演示被误认为生产合规 | 对外预期失控 | 页面与讲稿固定“演示模式”；闸门结论单独出 |

**已确认技术决策**

- D9：虚拟人客户端渲染，服务端只传文字、语音与信号，不建媒体服务器/GPU 合成（`architecture.md`）。
- D10：短视频依赖对象存储媒体处理自适应转码，输出 HLS，不自建转码集群；转码回调 `/callbacks/v1/object-storage/transcode` 仍为 planned，接入时补实现。

---

## 7. 接手第一步（建议顺序）

1. `git pull`，执行 `git status`；确认并提交/推送未提交文件，形成 W1 基线。
2. 按 5.4 跑一遍构建、测试与契约检查。
3. 由负责人确认后把 `feat/demo-v0` 合入 `main`。
4. 从 `main` 先发布 API，再发布 Portal/S1：

   ```bash
   bash deploy/deploy.sh -i test --app api --backend-only
   FRONTEND_SRC_PORTAL=apps/portal/dist \
   FRONTEND_SRC_S1=apps/s1-student/dist \
     bash deploy/deploy.sh -i test --app portal --frontend-only
   FRONTEND_SRC_PORTAL=apps/portal/dist \
   FRONTEND_SRC_S1=apps/s1-student/dist \
     bash deploy/deploy.sh -i test --app s1 --frontend-only
   ```

5. 验证测试环境：测评会话详情 200、授权列表返回 `video_capture`、`/student/` 响应头已放开摄像头。
6. 落 BE-05 演示会话，打通 S3/S4a 测试环境登录。
7. 新建 `apps/s3-staff`，按 FE-02 实现工作台、预警队列/详情/复核、个案/流转、班级看板。
8. 新建 `apps/s4a-school`，按 FE-03 实现驾驶舱、风险分布、完成率、演示设置。
9. 种子 v1 与 `demo-reset.sh`，四端发布，跑 W2 退出标准。

### 7.1 给接手会话的启动提示

```text
仓库 /data/resource/workspace/wangjz/Noopsy，分支 feat/demo-v0。
先读 docs/delivery/v1-development-plan.md 与 docs/delivery/demo-plan.md。
W1 已完成；W2 起点：
1) 合并 feat/demo-v0 到 main 并发布 API/Portal/S1；
2) 验证测试环境；
3) 落 BE-05 演示会话；
4) 新建 apps/s3-staff 与 apps/s4a-school。
约束：先改 contracts/openapi/tap.v1.yaml 再改实现；
不修改共享工作树；提交与合入由负责人确认；
验证按本文 5.4 执行。
```
