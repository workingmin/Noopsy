# packages · 前端共享包

供 `apps/` 复用的跨端代码。只放与具体终端无关的能力。

| 包 | 用途 | 约束 |
|---|---|---|
| `ui/` | 设计令牌、基础组件、图表主题 | 不含业务请求与路由 |
| `api-client/` | 由 OpenAPI 生成的 TypeScript 客户端 | 生成产物，禁止手改 |
| `config/` | ESLint、TSConfig、Vite 公共配置 | 不包含环境密钥 |
| `testing/` | Mock Server、组件测试工具 | 与契约同步更新 |

**约定**

- 共享包不读取 `window` 上的全局登录态；认证由各 app 注入。
- 组件只暴露受控属性，不内置租户与角色判断。
- 新增共享包需在 `../docs/engineering/project-structure.md` 登记职责。
