# Noopsy v1 演示版开发计划（交接版）

> 版本：v0.1　|　日期：2026-12-19　|　分支：`feat/demo-v0`　|　状态：执行中，待交接
> 目标：4 周内交付可演示测试版（Portal + S1 + S3 + S4a 首发），W4 末完成预验收演示
> 关联：`demo-plan.md`（故事线与验收）、`video-readiness.md`（Gate A/B）、`../product/functional-spec.md`（F3-10/F3-11 为 P0）、`../engineering/api-spec.md`（契约口径）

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
- 不追求 233 个 planned 操作全实现；按故事线优先替换真实 API。
- 不做支付计费、不做媒体服务器/服务端虚拟人合成、不做自建转码集群。

---

## 2. 当前基线（交接起点）

### 2.1 已完成且可依赖

| 切片 | 内容 | 证据 |
|---|---|---|
| 视频会话 | 创建/列表/详情/信号上报（幂等）/结束/摘要 | `services/internal/ai/video.go`、`migrations/0004_video_consultation.sql` |
| 受控读取 | S3 校内会话列表、S3/S5 信号复核；强制 `X-Access-Reason`、写审计、拒绝活跃会话 | `services/internal/ai/video_read.go`、`handlers_video_read.go` |
| 片段上传 | 独立 `video_recording` 授权、5–60 秒、三种用途、mp4/mov、单会话 ≤10、7 天留存；`pending → uploaded` | `services/internal/ai/video_clip.go` |
| 对象存储回调 | HMAC `t=,v1=`、5 分钟窗口；`upload.completed` 校验对象键与摘要；`scan.completed` 推进 `scanned/blocked` | `video_clip_callback.go` |
| 到期清理 | 先签名 DELETE 再置 `deleted`，失败保留状态重试；prod 未配置对象存储拒绝启动 | `services/internal/worker/worker.go` |
| 播放审批 | `X-Approval-Id`（`type=video_clip`、24h、指向该片段）；仅 `scanned` 可播；双审计 | `video_playback.go` |
| 多模态分析 | 结束时置 `pending`，worker 按租户开关 + active 发布物 + 灰度比例分析；`noopsy-rules@2026.12` 结果落库 | `services/internal/worker/analysis.go` |
| 租户开关 | `tenant.settings.video.enabled` 默认关闭，拦截创建/上报/片段申请/读取/播放（403 `VIDEO_DISABLED`）；仅演示学校开启 | `authz` + 各 handler |
| 前端底座 | `apps/portal`、`apps/s1-student`、`packages/{ui,config,api-client,demo-data,vision}` 已初始化；S1 登录→测评→结果接真实 API，求助与 AI 对话为演示交互；摄像头本地预览可用 | `apps/`、`packages/` |

### 2.2 契约盘点（`contracts/openapi/tap.v1.yaml`）

- 240 个路径 / 271 个操作；`implemented` 38 个，`planned` 233 个；`gen-openapi.py --check` 无漂移。
- 已实现分布：student 16、staff 10、auth 4、meta 3、counselor 2、callbacks 1、health 2。
- 剩余 planned 分布：ops 52、staff 34、student 32、counselor 30、school 27、parent 24、district 20、auth 7、open 4、callbacks 3。

### 2.3 工作区事实

- 分支 `feat/demo-v0`，大量改动未提交（后端视频、迁移、种子、前端脚手架、文档）。
- 上线脚本 `deploy.sh` 要求 `main` 且工作区干净；发布前必须先评审、提交并合入。
- 前端依赖已安装（`node_modules`、`dist` 存在），但 S3/S4a/S2/S5/S6/S4b 尚未开工。

---

## 3. 剩余任务清单

> 状态口径：`未开始 / 进行中 / 阻塞`。任务编号用于交接排期，不替代闸门台账编号。

### 3.1 后端补齐（P0）

| 编号 | 任务 | 依赖 | 完成标准 |
|---|---|---|---|
| BE-01 | S4a 视频开关管理接口：读取/更新 `tenant.settings.video.enabled`，写 `audit_log`，权限限校级管理员 | 契约新增路径 | 契约 `planned` 路径实现并标 `implemented`；单测覆盖开关、越权、审计；关闭后创建/读取返回 `VIDEO_DISABLED` |
| BE-02 | `GET /api/v1/student/consents` 落地（至少返回有效 `video_capture`） | 无 | S1 不再依赖硬编码授权 ID；OpenAPI、测试、种子同步 |
| BE-03 | S1 视频会话接入：带 `consent_id` 创建会话、派生特征上报、结束清理 | BE-02、FE-01 | 演示链路 6 步可走通；Network 无原始音视频上传请求 |
| BE-04 | `multimodal.session.analyze` 从 `noopsy-rules` 替换为网关模型版本，保留契约与灰度比例 | L1 网关模型可用 | 规则/模型结果结构一致；灰度可回切规则；摘要 `analysis` 不破坏 |
| BE-05 | 演示会话 `POST /api/v1/auth/demo-sessions`：`DEMO_MODE=true` 开启，`X-Demo-Key`，固定 persona，TTL 2h，写访问日志 | 无 | S3/S4a 测试环境可登录；不打开 `AUTH_DEV_SESSIONS` 放任签发 |
| BE-06 | （可选，W2 决策）demo branding `GET/PUT /api/v1/demo/branding`，仅 `DEMO_MODE`，内存+文件持久化 | 跨设备同步需求确认 | 不启用时全部走 `demo-config.json` 与本机 `localStorage` |

### 3.2 前端四端（P0/P1）

| 编号 | 任务 | 优先级 | 依赖 | 完成标准 |
|---|---|---|---|---|
| FE-01 | 底座收口：`packages/ui` 组件与令牌、`api-client` 的 `data_source` 分流、`demo-data` fixture 与清单、`vision` 人脸检测（MediaPipe 或降级轻量指标） | P0 | 无 | `?debug=data-source=1` 可见每块来源；fixture 字段与契约一致；摄像头降级链路可用 |
| FE-02 | S3 教职工端：预警队列、预警详情、复核确认、个案详情、状态流转、处置台账 | P0 | BE-05、FE-01 | 故事线 B 连续走通；处置后 S4a 数字变化 |
| FE-03 | S4a 校级端：驾驶舱、风险分布、完成率、待复核/超时预警、演示设置入口 | P0 | BE-01、BE-05、FE-01 | 看板接真实聚合；校名/班级运行时可改；视频开关可见且受权限控制 |
| FE-04 | S2/S5/S6/S4b：家长报告与授权、咨询今日/记录、运营总览/审核、区级大屏/督办 | P1 | FE-01、种子 v2 | 7 端路径可打开；C/D 故事线可讲完；全部演示块有角标 |

### 3.3 上线闸门（决定灰度，不阻塞演示）

| 编号 | 任务 | 责任 | 完成标准 |
|---|---|---|---|
| GA-01..06 | Gate A 端侧机型兼容：冻结 Top 20 机型、四档样机实测、权限/低光/遮挡/弱网/发热、原始视频不出端复核、30 分钟稳定性、评审签字 | QA + 客户端 + 安全 | `video-readiness/gate-tracker.md` 全部有证据链接与签字 |
| GB-01..08 | Gate B 未成年人生物特征合规：数据流与字段冻结、PIPIA/DPIA、双版本告知文本、同意/撤回可用性、供应商 DPA、删除演练、越权审计、五方签字 | 法务/DPO/安全/产品 | 同上；未签字前租户开关保持关闭 |
| C-01..05 | 灰度与回滚：开关接入配置中心、白名单灰度、一键回退、撤回 5 秒停采、到期删除验证（C-05 已完成本地验证） | 运维 + 客户端 | 回退演练记录；监控指标可查 |

### 3.4 发布与数据（P0）

| 编号 | 任务 | 依赖 | 完成标准 |
|---|---|---|---|
| OPS-01 | Caddy 仅对 `/student/*` 放开 `camera=(self), microphone=(self)`，其余路径保持禁用；补 WASM/Worker CSP | 无 | 逐路径响应头验证；其他端摄像头仍被禁 |
| OPS-02 | `build-static.sh` 映射各 app `dist/`；`deploy.sh` 按 `<meta name="noopsy-app">` 识别；健康检查加 `/api/v1/meta/version` | FE-02/03 | dry-run 通过；四端逐端发布/回滚成功 |
| OPS-03 | `seed-demo.sql` 幂等种子（1 区/2 校/6 班/约 180 学生/12 预警/6 个案）；`demo-reset.sh` 60 秒恢复 | 无 | 连续演示两次结果一致；手机号掩码、无身份证号 |
| OPS-04 | 离线 fixture 模式 `?demo=offline`、API 故障降级、演示数据过滤自检 | FE-01 | 断网/断 API 不白屏；真实失败不被伪装成成功 |
| QA-01 | 按 `demo-plan.md` 第 8 节 V1–V13 验收，重点 V2/V3/V6/V9/V12/V13 | 全部 | 验收记录归档 |

---

## 4. 里程碑与关键路径

| 周次 | 日期 | 目标 | 退出标准 |
|---|---|---|---|
| W1 | 12/21–12/27 | 工程底座 + Portal + S1 | S1 故事线本地点通；摄像头本机与一台演示手机可用（当前已提前完成大部分） |
| W2 | 12/28–1/3 | S3 + S4a + 首发发布 | 预警处置后 S4a 数字变化；Portal/S1/S3/S4a 公网可演示 |
| W3 | 1/4–1/10 | S2 + S5 + S6 + S4b | 7 端路径全部可打开；故事线 C/D 可连续讲完 |
| W4 | 1/11–1/17 | 演示加固与预验收 | V1–V13 全过；回滚演练通过；两次彩排完成 |

**关键路径**

1. `BE-02 → BE-03`：授权接口不落地，S1 摄像头会话只能靠硬编码，必须先补。
2. `BE-05 → FE-02/FE-03`：S3/S4a 测试环境登录依赖演示会话。
3. `BE-01 → FE-03`：S4a 视频开关入口依赖管理接口。
4. `OPS-01/02 → W2 发布`：响应头与发布脚本不改，四端无法安全上线。
5. Gate A/B 与演示解耦：演示用合成数据与员工出镜可先行，但真实学生灰度必须等签字。

---

## 5. 交接清单

### 5.1 必读顺序

1. `docs/delivery/demo-plan.md`：故事线、周计划、验收清单、风险。
2. `docs/delivery/video-readiness.md` 与 `video-readiness/gate-tracker.md`：闸门与签字状态。
3. `docs/engineering/api-spec.md`：契约口径与状态机。
4. `docs/engineering/backend-bootstrap.md`：本地启动、迁移、鉴权、切片说明。
5. `docs/product/functional-spec.md`：F3-10/F3-11 为 P0 及闸门约束。

### 5.2 关键文件

- 契约：`contracts/openapi/tap.v1.yaml`（`x-tap-status` 是唯一数据源判断依据）。
- 视频后端：`services/internal/ai/`、`services/internal/storage/`、`services/internal/worker/`。
- 路由：`services/internal/api/router.go`、`handlers_video*.go`。
- 迁移：`migrations/0003_v1_requirement_additions.sql`、`migrations/0004_video_consultation.sql`。
- 种子与冒烟：`scripts/seed-dev.sql`、`scripts/smoke-video.py`。
- 前端：`apps/portal`、`apps/s1-student`、`packages/*`。

### 5.3 新增环境变量（`deploy/conf/env.example`）

```
OBJECT_STORAGE_UPLOAD_BASE=
OBJECT_STORAGE_PLAYBACK_BASE=
OBJECT_STORAGE_SIGNING_KEY=
OBJECT_STORAGE_CALLBACK_SECRET=
OBJECT_STORAGE_URL_TTL=10m
```

演示会话另需 `DEMO_MODE=true`（BE-05 落地后）与 `DEMO_RESET_TOKEN`（重置入口）。

### 5.4 本地验证

```bash
# 迁移 + 种子（临时 schema 验证，结束必须清理）
psql "$DATABASE_URL" -f migrations/0001_init.sql -f migrations/0002_class_code_lookup.sql \
  -f migrations/0003_v1_requirement_additions.sql -f migrations/0004_video_consultation.sql \
  -f scripts/seed-dev.sql

# 构建与测试
GOCACHE=/tmp/gocache go build -o /tmp/noopsy-api ./cmd/api
GOCACHE=/tmp/gocache go test ./...

# 全量检查（契约校验跳过 Redocly）
SKIP_REDOCLY=1 GOCACHE=/tmp/gocache bash scripts/check.sh
python3 scripts/gen-openapi.py --check
git diff --check

# 视频冒烟（API 启动后）
python3 scripts/smoke-video.py --base http://127.0.0.1:92xx \
  --storage-secret 0123456789abcdef0123456789abcdef
```

**清理要求**：临时库验证结束执行
`DROP SCHEMA app CASCADE; DROP TABLE IF EXISTS public.schema_migration;`

### 5.5 协作约定

- 在本仓库 `feat/*` 分支工作，不修改其他仓库或共享工作树。
- 先改契约再改实现；`x-tap-status` 变更后跑 `gen-openapi.py --check`。
- 文档新增先确定目录，再到 `docs/README.md` 登记编号。
- 不自行 commit；提交与合入由负责人确认。
- 网络监听、`psql`、`check.sh` 在沙箱内需申请提权。

---

## 6. 风险与依赖

| 风险 | 影响 | 对策 |
|---|---|---|
| 233 个 planned 操作短期做不完 | 页面只能演示不能真操作 | fixture 分层 + 可见标识；优先 S1/S3/S4a 真链路 |
| Gate A/B 未通过 | 视频不能对真实学生灰度 | 演示限定合成数据/员工出镜；开关默认关闭 |
| 摄像头机型与性能 | 首帧慢、发热、卡顿 | W1 spike 已启动；不达标降级轻量指标；备机 |
| 工作区未提交 | 无法按现有脚本发布 | W1 先评审提交，冻结基线 |
| 演示被误认为生产合规 | 对外预期失控 | 页面与讲稿固定“演示模式”；闸门结论单独出 |
| 跨端口径不一致 | 讲解自相矛盾 | 单一 `seed-demo.sql` 与单一 fixture 源；UUID 同源 |

**已确认技术决策**

- D9：虚拟人客户端渲染，服务端只传文字、语音与信号，不建媒体服务器/GPU 合成（`architecture.md`）。
- D10：短视频依赖对象存储媒体处理自适应转码，输出 HLS，不自建转码集群；转码回调 `/callbacks/v1/object-storage/transcode` 仍为 planned，接入时补实现。

---

## 7. 接手第一步（建议顺序）

1. 跑一遍 5.4 验证，确认基线可构建、契约无漂移、视频冒烟通过。
2. 由负责人确认后提交现有改动，形成 `feat/demo-v0` 基线。
3. 落地 BE-02（学生授权列表），解除 S1 摄像头会话硬编码依赖。
4. 落地 BE-01（S4a 视频开关管理）与 BE-05（演示会话），打通 S3/S4a 登录与开关。
5. 并行 FE-02（S3 三页）与 FE-03（S4a 驾驶舱），W2 末按 OPS-01/02 发布四端。
6. Gate A/B 按台账推进证据收集，未签字前保持灰度关闭。

### 7.1 给接手会话的启动提示

```text
仓库 /data/resource/workspace/wangjz/Noopsy，分支 feat/demo-v0。
先读 docs/delivery/v1-development-plan.md，从第 7 节顺序推进，当前起点是 BE-02。
约束：先改 contracts/openapi/tap.v1.yaml 再改实现；不自行 commit；
验证按文档 5.4 执行，临时库用完清理 app schema 与 schema_migration。
```
