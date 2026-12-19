# apps · 终端应用

7 个终端与 1 个入口页，独立构建、独立发布。7 端均已完成可演示版本，全部使用合成数据。

| 目录 | 终端 | 形态 | 发布路径 |
|---|---|---|---|
| `portal/` | 入口与原型索引 | 静态页 | `/` |
| `s1-student/` | S1 学生端 | H5 优先，APP 壳后置 | `/student/` |
| `s2-parent/` | S2 家长端 | H5 优先，小程序后置 | `/parent/`（可演示） |
| `s3-staff/` | S3 教职工端 | PC + 移动 H5 | `/staff/`（可演示） |
| `s4a-school/` | S4a 校级管理端 | PC Web | `/school/`（可演示） |
| `s4b-district/` | S4b 区级管理端 | PC Web + 大屏 | `/district/`（可演示） |
| `s5-counselor/` | S5 咨询服务端 | 移动 H5 + 机构 Web | `/counselor/`（`/app`、`/web`，可演示） |
| `s6-ops/` | S6 运营后台 | PC Web | `/ops/`（可演示） |

**约定**

- 每个应用包含 `src/`、`public/`、`vite.config.ts`、`.env.example`，产物输出 `dist/`。
- 应用之间禁止互相 import；复用只走 `packages/ui`、`packages/api-client`、`packages/testing`。
- 路由基址读取 `import.meta.env.BASE_URL`，不硬编码域名。
- 每个终端使用独立会话 Cookie 与独立 `aud`，不共享登录态。
- 前端只调用 `/api/v1`，不直连 L1 网关，不持有模型密钥。
- S5 在单一构建内分流：`/counselor/app` 为咨询师移动端，`/counselor/web` 为机构工作台，无需拆成两个应用。

详细划分与落地顺序见 `../docs/engineering/project-structure.md`。
