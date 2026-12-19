# scripts · 开发与运维脚本

| 脚本 | 用途 | 状态 |
|---|---|---|
| `gen-openapi.sh` | 由 `docs/engineering/api-spec.md` 生成 `contracts/openapi/tap.v1.yaml`；`--check` 检测漂移 | 可用 |
| `check.sh` | `gofmt`、`go vet`、单元测试、契约漂移与 Redocly lint | 可用 |
| `migrate.sh` | 以 `cmd/api -migrate` 执行 `migrations/`，读取 `DATABASE_URL` | 可用 |
| `dev-login.sh` | 本地签发联调会话，写入 `/tmp/tap-<terminal>.cookies` | 可用 |
| `dev-up.sh` | 启动 PostgreSQL、Redis、NATS 本地依赖 | 规划 |
| `seed-dev.sh` | 写入区县、学校、班级、心理老师、学生、量表与测评任务 | 可用 |
| `demo-reset.sh` | 清理演示租户运行时数据并重跑种子，目标 60 秒内恢复初始状态；`--clear-audit` 可选清演示会话审计 | 可用 |
| `smoke-p2.py` | 对种子库回归 P2 登录、测评、计分、预警、个案与看板 | 可用 |
| `smoke-video.py` | 对种子库回归 S1 视频会话、片段完成登记与签名回调扫描、S3/S5 授权读取与播放审批拒绝反例、信号幂等与拒绝反例 | 可用 |
| `gen-api.sh` | 由 OpenAPI 生成 `packages/api-client` TypeScript 客户端 | 规划 |

发布脚本保留在 `../deploy/`，不与开发脚本混用。所有脚本不得包含真实密钥与生产地址。
