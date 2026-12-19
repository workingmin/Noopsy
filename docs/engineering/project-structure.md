# TAP 项目目录架构

> 版本：v0.1　|　日期：2026-12-18
> 状态：开发启动前的目录规划；代码落地按第 10 节分阶段执行
> 配套：`architecture.md`（系统架构）、`api-spec.md`（接口）、`database-design.md`（库表）、`../delivery/deployment.md`（发布）

---

## 1. 目标与原则

1. **单仓多端、单仓多服务**：7 个终端、1 个业务 API、1 个 L1 模型网关、1 个异步 Worker 放在同一仓库，共享契约、文档与发布脚本。
2. **契约先行**：OpenAPI 与事件 Schema 是前后端唯一边界；前端类型由契约生成，不手写接口模型。
3. **独立构建、独立发布**：每个终端独立产物、独立路径、独立回滚；后端 API 与 L1 网关独立进程、独立端口。
4. **模块化单体优先**：v1.0 不拆微服务；按领域分包，边界稳定后再按 `architecture.md` 的触发条件拆分。
5. **依赖单向**：前端 `apps → packages`；后端 `cmd → domain modules → platform`；L3 业务不直连模型厂商。
6. **文档与代码同仓**：需求、接口、库表、部署与代码同版本演进，评审可追溯。
7. **现有路径不破坏**：`deploy/`、`migrations/`、`docs/prototypes/` 保持原位，避免发布脚本与演示链接失效。

---

## 2. 目标目录树

```text
Noopsy/
├── README.md                       # 项目入口与快速导航
├── apps/                           # 7 个终端 + 入口页
│   ├── portal/                     # 原型/入口索引
│   ├── s1-student/                 # 学生端
│   ├── s2-parent/                  # 家长端
│   ├── s3-staff/                   # 教职工端
│   ├── s4a-school/                 # 校级管理端
│   ├── s4b-district/               # 区级管理端与大屏
│   ├── s5-counselor/               # 咨询服务端
│   └── s6-ops/                     # 运营后台
├── services/                       # Go 后端
│   ├── go.mod                      # 单 Go 模块
│   ├── cmd/
│   │   ├── api/                    # 业务 API（模块化单体）
│   │   ├── ai-gateway/             # L1 模型网关
│   │   └── worker/                 # 计分、导出、通知、同步、升级、转码回调
│   └── internal/
│       ├── platform/               # 配置、数据库、RLS、鉴权、幂等、审计
│       ├── identity/               # 租户、组织、账号、角色、绑定、授权
│       ├── assessment/             # 量表、任务、作答、计分、报告、档案
│       ├── alert/                  # 规则、预警、个案、会商、转介、值守
│       ├── counseling/             # 机构、咨询师、订单、预约、履约、记录
│       ├── content/                # 内容、视频资产、版本、审核、资源地图、课程
│       ├── notification/           # 模板、通知、回执、家校消息
│       ├── reporting/              # 指标快照、导出、督办、质控
│       ├── ai/                     # L2 心理能力层（含 ASR/TTS/多模态摘要）
│       ├── aigateway/              # L1 协议适配、渠道、配额、密钥
│       ├── gatewayclient/          # L2 调用 L1 的类型化客户端
│       └── integration/            # 学籍、SSO、微信、短信、医院
├── packages/                       # 前端共享包
│   ├── ui/                         # 设计令牌、基础组件、图表主题
│   ├── api-client/                 # 由 OpenAPI 生成的 TS 客户端
│   ├── avatar/                     # 客户端数字人渲染、口型同步与音色控制
│   ├── vision/                     # 端侧人脸、表情、视线与采集质量检测
│   ├── config/                     # ESLint、TSConfig、Vite 公共配置
│   └── testing/                    # 测试工具与 mock server
├── contracts/                      # 前后端契约
│   ├── openapi/                    # tap.v1.yaml 等
│   └── events/                     # 领域事件 JSON Schema
├── migrations/                     # PostgreSQL 迁移（现有）
├── deploy/                         # 发布脚本与 Caddy 配置（现有）
├── tests/                          # 跨端测试
│   ├── e2e/                        # Playwright 场景
│   ├── integration/                # API + 数据库集成
│   ├── load/                       # k6 压测
│   └── fixtures/                   # 合成数据与租户样例
├── scripts/                        # 开发与运维辅助脚本
└── docs/
    ├── README.md                   # 文档索引
    ├── product/                    # 竞品、用户、接入、功能需求
    ├── engineering/                # 架构、接口、库表、目录规划
    ├── delivery/                   # 部署、发布、环境
    └── prototypes/                 # 7 端 HTML 原型（现有）
```

**边界说明**

- `apps/` 只放可构建的前端应用，不放共享代码；共享组件与 API 类型必须沉到 `packages/`。
- `services/internal/` 是私有包，禁止被仓库外模块引用；跨领域调用通过接口或事件，不直接读对方表。
- `contracts/` 不参与运行时，只作为生成与校验输入；生成产物写入 `packages/api-client`。
- `migrations/` 与 `deploy/` 暂不迁入 `infra/`，保持现有发布链路稳定；后续需要多环境编排时再评估。

---

## 3. 前端应用划分

| 目录 | 终端 | 形态 | 建议技术 | 发布路径 |
|---|---|---|---|---|
| `apps/portal` | 入口与原型索引 | 静态页 | Vue 3 + Vite | `/` |
| `apps/s1-student` | S1 学生端 | H5 优先，APP 壳后置 | Vue 3 + Vite + TS；Capacitor 壳；内置 `packages/avatar`、`packages/vision` | `/student/` |
| `apps/s2-parent` | S2 家长端 | H5 优先，小程序后置 | Vue 3 + Vite；v1.1 评估 Taro/uni-app | `/parent/` |
| `apps/s3-staff` | S3 教职工端 | PC 优先，移动 H5 | Vue 3 + Vite + TS | `/staff/` |
| `apps/s4a-school` | S4a 校级管理端 | PC Web | Vue 3 + Vite + TS | `/school/` |
| `apps/s4b-district` | S4b 区级管理端 | PC Web + 大屏 | Vue 3 + Vite + ECharts | `/district/` |
| `apps/s5-counselor` | S5 咨询服务端 | 移动 H5 + 机构 Web | Vue 3 + Vite + TS | `/counselor/` |
| `apps/s6-ops` | S6 运营后台 | PC Web | Vue 3 + Vite + TS | `/ops/` |

**统一约定**

1. 每个应用自带 `src/`、`public/`、`vite.config.ts`、`.env.example`，产物输出 `dist/`。
2. 路由基址读取 `import.meta.env.BASE_URL`，不硬编码域名；演示环境由 `deploy/build-static.sh` 的 `FRONTEND_SRC_<APP>` 指向 `dist/`。
3. 应用之间禁止互相 import；跨端复用只能通过 `packages/ui`、`packages/api-client`、`packages/avatar`、`packages/vision`、`packages/testing`。
4. 每个终端使用独立会话 Cookie 名（`tap_s1_session` 等）与独立 `aud`，不共享 `localStorage` 键。
5. 大屏是 S4b 的视图，不单独建 app；入口页只做导航，不承载业务。
6. 前端只调用 `/api/v1`，不直连 L1 网关，不持有任何模型厂商密钥。

---

## 4. 后端服务划分

### 4.1 三个可执行程序

| 程序 | 端口 | 职责 | 关键约束 |
|---|---|---|---|
| `cmd/api` | 9200 | 业务 API、鉴权、RBAC、领域写路径、查询 | 模块化单体；不直接调用厂商 API |
| `cmd/ai-gateway` | 9201 | 协议适配、渠道池、限流、熔断、用量、脱敏日志 | 只依赖 `internal/aigateway` 与标准库 |
| `cmd/worker` | 无 | 计分、导出、通知、同步、超时升级、归档 | 与 API 共用领域包，不重复实现规则 |

API 与 Worker 使用同一 `go.mod` 与同一组领域包；L1 网关虽同仓，但只允许 `cmd/ai-gateway → internal/aigateway`，禁止导入 `internal/ai` 与业务领域包。

### 4.2 领域包与功能域

| 包 | 对应功能域 | 主要职责 |
|---|---|---|
| `identity` | F8-01、F8-02、F1-09 | 租户、组织树、账号、角色、亲子绑定、监护人授权 |
| `assessment` | F1 | 量表、任务、作答、计分、报告、学生档案 |
| `alert` | F2 | 规则、预警、个案、处置台账、会商、转介、危机事件、值守 |
| `counseling` | F4 | 机构、咨询师、订单、预约、履约、咨询记录、回访、投诉 |
| `content` | F6、F3-03 | 内容版本、审核、资源地图、课程与练习 |
| `notification` | F8-04 | 模板、通道、回执、家校消息 |
| `reporting` | F7 | 指标快照、区域报表、导出、督办、质控 |
| `ai` | F3 | L2 能力编排、提示词发布、风险流水线、评测 |
| `integration` | F7-04、F4-08 | 学籍、SSO、微信、短信、医院转介 |
| `platform` | F8 | 配置、数据库与 RLS、鉴权中间件、幂等、审计、可观测性 |

### 4.3 依赖规则

```mermaid
flowchart LR
    API["cmd/api"] --> DOM["领域包<br/>identity / assessment / alert / counseling / content / notification / reporting"]
    WORKER["cmd/worker"] --> DOM
    DOM --> AI["internal/ai<br/>L2 能力层"]
    AI --> GC["internal/gatewayclient"]
    GC --> LG["cmd/ai-gateway<br/>L1 网关"]
    DOM --> PLAT["internal/platform"]
    LG --> VENDOR["第三方模型 API"]
```

- 领域包之间不直接引用具体实现；需要协同时通过 `platform` 提供的事件总线或显式接口。
- 表归属单一：`student` 只由 `identity` 写，`alert` 只由 `alert` 写，其他包通过查询接口读取。
- 禁止 `cmd/api` 直接 import 模型厂商 SDK；厂商密钥只出现在 L1 网关环境变量。
- 跨包事务使用应用服务编排，不在数据库层写跨域触发器。

---

## 5. 契约与代码生成

| 目录 | 内容 | 生成/校验 |
|---|---|---|
| `contracts/openapi/tap.v1.yaml` | 与 `api-spec.md` 对应的 OpenAPI 3.1 | `redocly lint`；CI 阻断破坏性变更 |
| `contracts/events/*.schema.json` | `alert.created`、`case.transitioned` 等事件 | JSON Schema 兼容性检查 |
| `packages/api-client` | TypeScript 客户端与类型 | 由 OpenAPI 生成，禁止手改 |
| `packages/ui` | 组件与设计令牌 | Storybook 或预览页 |
| `packages/avatar` | 客户端数字人渲染、口型同步与音色控制 | Live2D/3D 可替换，低端机降级为纯语音 |
| `packages/vision` | 端侧人脸关键点、表情、视线、头部姿态与采集质量 | 优先 WASM/WebGL；原始帧不出端，仅输出派生特征 |
| `packages/testing` | Mock Server、租户夹具 | 与契约同步生成 |

**流程**：修改 `api-spec.md` → 更新 OpenAPI → CI 校验 → 生成客户端 → 前端升级依赖。接口字段与枚举以契约为准，文档只做解释。

---

## 6. 数据、迁移与部署

- `migrations/` 保持根目录，文件按 `NNNN_description.sql` 递增；API 启动时校验版本，Worker 复用同一连接与 Schema。
- `deploy/` 保持根目录；`build-static.sh` 通过 `FRONTEND_SRC_<APP>` 接入真实前端产物，未接入时继续使用 `docs/prototypes/`。
- 环境变量只放 `deploy/conf/env.example` 模板；真实值部署到服务器 `/usr/local/services/noopsy/conf/env`，权限 600。
- 数据库账号分离：迁移使用 `noopsy_owner`，API 使用 `noopsy_app`，跨租户报表使用 `noopsy_platform`。
- 生产发布仍遵循 `../delivery/deployment.md`：构建 → 上传 release → 原子切换 → 健康检查 → 保留版本。

---

## 7. 测试分层

| 层级 | 位置 | 内容 | 工具 |
|---|---|---|---|
| 单元 | 各包内 `*_test.go`、`*.spec.ts` | 计分、状态机、权限判定 | `go test`、Vitest |
| 集成 | `tests/integration` | API + PostgreSQL + RLS + 迁移 | Go test + 测试库 |
| 端到端 | `tests/e2e` | 7 端关键链路、危机求助、派单 | Playwright |
| 压测 | `tests/load` | 普查提交、预警队列、AI 首字延迟 | k6 |
| 安全 | `tests/integration/authz` | 跨租户、跨角色、导出审批 | 自动化矩阵 |

**必测红线**：跨租户越权 0、红色预警触达 ≤5 分钟、审计不可改、L4 记录无明文落库。

---

## 8. 命名与协作约定

| 项 | 约定 |
|---|---|
| 前端目录 | `s{编号}-{role}`，如 `s1-student`、`s4a-school` |
| Go 包 | 单数、领域名，如 `assessment`、`counseling` |
| TS 包 | kebab-case，如 `api-client`、`design-tokens` |
| 分支 | `feat/<area>-<slug>`、`fix/<area>-<slug>`、`docs/<slug>` |
| 提交 | `feat:`、`fix:`、`docs:`、`test:`、`chore:` |
| 文档 | 文件名不带编号；编号只在 `docs/README.md` 维护 |
| 配置 | 环境变量大写蛇形；前端只暴露 `VITE_` 前缀 |

---

## 9. 当前仓库到目标仓库的映射

| 当前路径 | 目标路径 | 动作 |
|---|---|---|
| `docs/product/*.md` | 不变 | 已归类 |
| `docs/engineering/*.md` | 不变 | 已归类 |
| `docs/delivery/deployment.md` | 不变 | 已归类 |
| `docs/prototypes/` | 不变 | 保留，服务演示与构建 |
| `migrations/0001_init.sql` | 不变 | 保留，作为首个迁移 |
| `deploy/` | 不变 | 保留，发布入口 |
| 新代码 | `apps/`、`services/`、`packages/`、`contracts/`、`tests/` | 按阶段创建 |

---

## 10. 分阶段落地

| 阶段 | 范围 | 交付物 | 验收 |
|---|---|---|---|
| P0 目录与契约 | 文档归类、顶层 README、目录规划 | 本文件、`apps/README.md` 等 | 链接可用、评审通过 |
| P1 后端骨架 | Go 模块、API 健康检查、迁移执行、OpenAPI 初稿 | `services/cmd/api`、`contracts/openapi` | 已完成：`/healthz` 可访问；空库可迁移；契约 lint 无告警 |
| P2 首个纵向切片 | 测评 + 预警 + 登录 | S1 作答、S3 复核、S4a 看板 | 一条真实链路端到端跑通 |
| P2.5 视频 P0 | F3-10/F3-11：端侧虚拟人、视觉特征、视频会话接口 | `packages/avatar`、`packages/vision`、`video_session` 接口 | Gate A/B 通过后白名单灰度 |
| P3 终端铺开 | S2 H5、S5、S6、门户 | 各 app 可构建、可发布 | 7 端路径与原型一致 |
| P4 区域与质控 | S4b、督办、上报、导出 | 区县节点与导出审批 | 跨租户与解密导出验收 |
| P5 工程化 | CI、E2E、压测、可观测性 | 流水线与仪表盘 | 红线指标达标 |

**首批开发顺序**：`P1 → S1 测评 → S3 预警/个案 → S4a 校级看板 → portal`。危机链路（求助、预警、值守）优先于内容与报表；视频 P0 与 S1 并行启动，但真实学生灰度必须等待 `../delivery/video-readiness.md` 的 Gate A/B；S4b 按 v1.1 计划后置。

P1 落地细节见 `backend-bootstrap.md`：三进程入口、会话与权限、迁移机制、L1 渠道配置与本地运行命令。

---

## 11. 明确不做

- v1.0 不拆微服务、不为每个终端建独立后端。
- 不在前端保存模型密钥或直连厂商 API。
- 不复制多套 API 类型；不手写与 OpenAPI 不一致的接口模型。
- 不把 `migrations/` 与 `deploy/` 提前迁入新目录，避免破坏当前发布链路。
- 不为尚未开始的终端预建空代码目录；目录在对应阶段随首个提交创建。
