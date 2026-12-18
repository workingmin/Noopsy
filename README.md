# Noopsy · TAP 心理援助系统

面向校园场景的通用心理援助平台。v1.0 以 12–18 岁中学段为核心用户，覆盖筛查、预警、自助干预、咨询转介与区域监管；系统边界不含诊断、处方与医保。

## 当前状态

- 需求、架构、接口、数据库与 7 个终端高保真原型已完成。
- 后端与各终端代码尚未落地，目录规划见 `docs/engineering/project-structure.md`。
- 测试环境规划：`https://noopsy-dev.fornai.im`，按路径区分终端。

## 目录导航

| 路径 | 用途 | 状态 |
|---|---|---|
| `docs/` | 产品、工程、交付文档与原型 | 可用 |
| `migrations/` | PostgreSQL 迁移脚本 | 可用 |
| `deploy/` | 测试环境发布脚本与 Caddy 配置 | 可用 |
| `apps/` | 7 个终端与入口页 | 规划 |
| `services/` | 业务 API、L1 模型网关、Worker | 规划 |
| `packages/` | 前端共享组件、API 客户端与配置 | 规划 |
| `contracts/` | OpenAPI 与领域事件 Schema | 规划 |
| `tests/` | 集成、端到端、压测与夹具 | 规划 |
| `scripts/` | 开发、生成与运维辅助脚本 | 规划 |

## 文档入口

- 文档索引：[docs/README.md](docs/README.md)
- 目录架构：[docs/engineering/project-structure.md](docs/engineering/project-structure.md)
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
