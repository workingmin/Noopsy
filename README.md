# Noopsy · TAP 心理援助系统

面向校园场景的通用心理援助平台。v1.0 以 12–18 岁中学段为核心用户，覆盖筛查、预警、自助干预、咨询转介与区域监管；系统边界不含诊断、处方与医保。

## 当前状态

- 需求、架构、接口、数据库与 7 个终端高保真原型已完成。
- 虚拟人视频咨询与端侧视频特征分析（F3-10/F3-11）已提升为 P0，真实学生灰度前须通过机型兼容与未成年人生物特征合规双闸门，见 `docs/delivery/video-readiness.md`。
- 后端 P2 纵向切片已落地：班级码登录 → 测评作答 → 同步计分 → 预警 → 复核 → 个案 → 校级看板，见 `docs/engineering/backend-bootstrap.md`。
- 演示版 W1/W2 已完成，W3 四端已实现待发布：Portal、S1、S3、S4a 已上线；S2 家长端、S5 咨询 App/机构 Web、S6 运营后台、S4b 区级端均已落地，见 `docs/delivery/v1-development-plan.md`。
- 新增演示 persona 会话 `POST /api/v1/auth/demo-sessions`，仅测试环境 `DEMO_MODE=true` + `X-Demo-Key` 可用，固定身份、2 小时有效并写审计。
- OpenAPI 契约已生成：`contracts/openapi/tap.v1.yaml`，242 条路径、273 个操作，其中 42 个已实现。
- 测试环境规划：`https://noopsy-dev.fornai.im`，按路径区分终端。

## 目录导航

| 路径 | 用途 | 状态 |
|---|---|---|
| `docs/` | 产品、工程、交付文档与原型 | 可用 |
| `migrations/` | PostgreSQL 迁移脚本 | 可用 |
| `deploy/` | 测试环境发布脚本与 Caddy 配置 | 可用 |
| `apps/` | 7 个终端与入口页 | 7 端均可演示 |
| `services/` | 业务 API、L1 模型网关、Worker | P2 纵向切片 |
| `packages/` | 前端共享组件、API 客户端与配置 | S1/S3/S4a 共用 |
| `contracts/` | OpenAPI 与领域事件 Schema | OpenAPI 可用 |
| `tests/` | 集成、端到端、压测与夹具 | 规划 |
| `scripts/` | 开发、生成与运维辅助脚本 | 部分可用 |

## 快速开始

```bash
cd services
go build ./...
NOOPSY_ENV=dev AUTH_DEV_SESSIONS=true SESSION_COOKIE_SECURE=false go run ./cmd/api

# 演示 persona（S3/S4a）；默认 dev 下 DEMO_KEY=dev-demo-key
curl -s -X POST http://127.0.0.1:9200/api/v1/auth/demo-sessions \
  -H 'Content-Type: application/json' -H 'X-Demo-Key: dev-demo-key' \
  -d '{"persona":"s3-psy"}' -c /tmp/tap-s3.cookies

# 另开终端：签发学生端联调会话
./scripts/dev-login.sh s1 student 林小满
curl -b /tmp/tap-s1.cookies http://127.0.0.1:9200/api/v1/student/me

# P2 真实库冒烟（需先执行迁移与 seed-dev.sh）
python3 scripts/smoke-p2.py --base http://127.0.0.1:9200 --student-name 林小满
```

完整步骤、环境变量与迁移说明见 [docs/engineering/backend-bootstrap.md](docs/engineering/backend-bootstrap.md)。

## 文档入口

- 文档索引：[docs/README.md](docs/README.md)
- 目录架构：[docs/engineering/project-structure.md](docs/engineering/project-structure.md)
- 后端骨架：[docs/engineering/backend-bootstrap.md](docs/engineering/backend-bootstrap.md)
- 功能需求：[docs/product/functional-spec.md](docs/product/functional-spec.md)
- 接口设计：[docs/engineering/api-spec.md](docs/engineering/api-spec.md)
- 数据库设计：[docs/engineering/database-design.md](docs/engineering/database-design.md)
- 终端原型：[docs/prototypes/index.html](docs/prototypes/index.html)
- 发布说明：[docs/delivery/deployment.md](docs/delivery/deployment.md)

## 开发约定

1. 契约先行：接口以 OpenAPI 为准，前端类型由契约生成。
2. 终端独立：每个 app 独立构建、独立路径、独立回滚，不跨 app 引用。
3. 依赖单向：`apps → packages`；`cmd → 领域包 → platform`；L3 不直连模型厂商。
4. 数据隔离：所有业务表带 `tenant_id`，RLS 作为第二道防线。
5. 密钥不入库：模型厂商密钥只在 L1 网关环境变量；L4 字段信封加密。
