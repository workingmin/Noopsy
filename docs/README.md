# Noopsy 文档索引

| 编号 | 文档 | 内容 | 版本 |
|---|---|---|---|
| 01 | [competitive-landscape.md](./competitive-landscape.md) | 心理健康 AI 赛道竞品分析（全龄段，含中老年补充） | v1.0 |
| 02 | [user-segmentation.md](./user-segmentation.md) | 用户分类与需求分析（含竞品对照与 P0/P1 需求补充） | v0.5 |
| 03 | [user-onboarding.md](./user-onboarding.md) | 用户接入方式分析（功能路由、加密与密钥、认证终端） | v0.5 |
| 04 | [access-systems.md](./access-systems.md) | 接入系统划分（7 个端、S4 拆分、SaaS 与隔离） | v0.3 |
| 05 | [functional-spec.md](./functional-spec.md) | v1.0 功能需求规格（8 大功能域、验收指标） | v1.0 |
| 06 | [architecture.md](./architecture.md) | 系统架构（部署、数据、L1/L2/L3 模型接入） | v1.0 |
| 07 | [prototypes/index.html](./prototypes/index.html) | 7 个终端高保真原型（HTML，MPE 可直接预览） | v0.1 |
| 08 | [deployment.md](./deployment.md) | 测试环境域名与发布方案（单域名路径路由、Caddy、回滚） | v1.1 |
| 09 | [api-spec.md](./api-spec.md) | 后端接口设计（统一协议、7 端端点、状态机、错误码） | v1.0 |
| 10 | [database-design.md](./database-design.md) | 数据库设计（分域模型、表字典、RLS、分区、留存） | v1.0 |

## 项目范围

- 产品定位：通用化心理援助系统。
- v1 核心用户：12–18 岁中学段青少年（校园场景，教育局/学校付费）。
- v1.0 商业模式：免费推广，不含支付与计费。
- 本版补充：中老年场景分析，见竞品分析 3.1、4.5、6.3、8.3 及用户分类第 11 节。

## 命名约定

文档文件名不带编号，统一使用英文 kebab-case；编号仅在索引表维护，便于调整顺序与重命名。中文标题写在文档一级标题，新增文档需在本索引登记编号。

数据库初始化脚本位于 `migrations/0001_init.sql`，与编号 10 的库表设计配套；迁移文件使用四位序号命名，文档索引不重复登记脚本。
