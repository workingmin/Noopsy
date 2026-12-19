# Noopsy 文档索引

| 编号 | 文档 | 内容 | 版本 |
|---|---|---|---|
| 01 | [product/competitive-landscape.md](./product/competitive-landscape.md) | 心理健康 AI 赛道竞品分析（全龄段，含中老年补充） | v1.0 |
| 02 | [product/user-segmentation.md](./product/user-segmentation.md) | 用户分类与需求分析（含竞品对照与 P0/P1 需求补充） | v0.5 |
| 03 | [product/user-onboarding.md](./product/user-onboarding.md) | 用户接入方式分析（功能路由、加密与密钥、认证终端） | v0.5 |
| 04 | [product/access-systems.md](./product/access-systems.md) | 接入系统划分（7 个端、S4 拆分、SaaS 与隔离） | v0.3 |
| 05 | [product/functional-spec.md](./product/functional-spec.md) | v1.0 功能需求规格（8 大功能域、验收指标） | v1.0 |
| 06 | [engineering/architecture.md](./engineering/architecture.md) | 系统架构（部署、数据、L1/L2/L3 模型接入） | v1.0 |
| 07 | [prototypes/index.html](./prototypes/index.html) | 7 个终端高保真原型（HTML，MPE 可直接预览） | v0.1 |
| 08 | [delivery/deployment.md](./delivery/deployment.md) | 测试环境域名与发布方案（单域名路径路由、Caddy、回滚） | v1.1 |
| 09 | [engineering/api-spec.md](./engineering/api-spec.md) | 后端接口设计（统一协议、7 端端点、状态机、错误码） | v1.1 |
| 10 | [engineering/database-design.md](./engineering/database-design.md) | 数据库设计（分域模型、表字典、RLS、分区、留存） | v1.1 |
| 11 | [engineering/project-structure.md](./engineering/project-structure.md) | 项目目录架构（终端、服务、共享包、测试与落地顺序） | v0.1 |
| 12 | [engineering/backend-bootstrap.md](./engineering/backend-bootstrap.md) | 后端骨架与本地运行（P2：三进程、迁移、鉴权、L1 网关、测评-预警-个案切片） | v0.2 |
| 13 | [delivery/video-readiness.md](./delivery/video-readiness.md) | 视频能力 P0 上线就绪评审（含设备矩阵、PIPIA/DPIA 模板、闸门台账、灰度与回滚） | v0.2 |
| 14 | [delivery/demo-plan.md](./delivery/demo-plan.md) | 可演示测试版开发计划（范围、故事线、端侧摄像头、排期、验收） | v0.5 |
| 15 | [delivery/v1-development-plan.md](./delivery/v1-development-plan.md) | v1 演示版开发计划与交接入口（W1 基线、剩余任务、里程碑、运行验证、W2 接手顺序） | v0.2 |
| 16 | [delivery/ai-acceptance-plan.md](./delivery/ai-acceptance-plan.md) | AI 大模型接入验收计划与厂商选型（能力键验收、G0–G6 闸门、指标与测试集、厂商对比、商务清单、代码差距） | v0.1 |
| 17 | [engineering/l1-gateway-protocols.md](./engineering/l1-gateway-protocols.md) | L1 模型网关 ASR/TTS/Realtime 协议抽象（北向接口、南向适配、路由熔断、计量配额、实时事件与并行转写） | v0.1 |
| 18 | [delivery/ai-vendor-rfi.md](./delivery/ai-vendor-rfi.md) | AI 厂商 RFI 应答表（公司信息、合规、技术、商务共 52 项，P0/P1/P2 分级与评分口径） | v0.1 |

**视频评审附件（随 13 维护）**

| 文件 | 内容 |
|---|---|
| [delivery/video-readiness/gate-tracker.md](./delivery/video-readiness/gate-tracker.md) | Gate A/B 任务、责任人、证据与签字台账 |
| [delivery/video-readiness/device-compatibility-plan.md](./delivery/video-readiness/device-compatibility-plan.md) | 机型抽样、测试用例、通过标准与报告模板 |
| [delivery/video-readiness/device-matrix.csv](./delivery/video-readiness/device-matrix.csv) | 机型矩阵实测数据填写表 |
| [delivery/video-readiness/biometric-compliance-review.md](./delivery/video-readiness/biometric-compliance-review.md) | PIPIA/DPIA 清单、风险登记、同意文本草案与签字页 |

**AI 选型附件（随 18 维护）**

| 文件 | 内容 |
|---|---|
| [delivery/ai-vendor-rfi.csv](./delivery/ai-vendor-rfi.csv) | RFI 可填写版（11 列含答复、证据、答复人与日期，可直接发供应商） |

## 目录结构

| 目录 | 内容 |
|---|---|
| `product/` | 竞品分析、用户分类、接入方式、功能需求 |
| `engineering/` | 系统架构、接口、数据库、模型网关协议、项目目录规划 |
| `delivery/` | 部署、发布、演示与验收计划、厂商 RFI、环境说明 |
| `prototypes/` | 7 个终端高保真 HTML 原型 |

## 项目范围

- 产品定位：通用化心理援助系统。
- v1 核心用户：12–18 岁中学段青少年（校园场景，教育局/学校付费）。
- v1.0 商业模式：免费推广，不含支付与计费。
- 本版补充：中老年场景分析，见竞品分析 3.1、4.5、6.3、8.3 及用户分类第 11 节。

## 命名约定

文档按生命周期归入 `product/`、`engineering/`、`delivery/`；文件名不带编号，统一使用英文 kebab-case；编号仅在索引表维护，便于调整顺序与重命名。中文标题写在文档一级标题，新增文档需先确定目录，再在本索引登记编号。

数据库初始化脚本位于 `../migrations/0001_init.sql`，与编号 10 的库表设计配套；迁移文件使用四位序号命名，文档索引不重复登记脚本。
