# scripts · 开发与运维脚本

规划中的辅助命令。脚本不得包含真实密钥与生产地址。

| 脚本 | 用途 |
|---|---|
| `dev-up.sh` | 启动本地依赖（PostgreSQL、Redis、NATS） |
| `migrate.sh` | 执行 `migrations/` 迁移 |
| `seed-dev.sh` | 写入合成租户与演示数据 |
| `gen-api.sh` | 由 OpenAPI 生成前端客户端 |
| `check.sh` | 格式、静态检查与单元测试 |

发布脚本保留在 `../deploy/`，不与开发脚本混用。
