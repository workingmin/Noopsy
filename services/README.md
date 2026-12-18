# services · 后端服务

Go 单模块、三个可执行程序。P2 纵向切片已落地：班级码登录、测评作答与同步计分、预警复核、个案流转和校级看板。

```text
services/
  go.mod
  cmd/
    api/           # 业务 API，127.0.0.1:9200
    ai-gateway/    # L1 模型网关，127.0.0.1:9201
    worker/        # 异步任务，无监听端口
  internal/
    api/           # 路由、系统处理器、会话与桩接口
    aigateway/     # 渠道注册、反代、SSE、令牌校验
    worker/        # 超时预警与 outbox 轮询
    platform/      # 配置、日志、鉴权、权限、数据库、迁移
```

| 程序 | 状态 | 已实现 |
|---|---|---|
| `cmd/api` | 可运行 | 健康检查、会话、班级码登录、S1 测评链路、S3 预警/个案/看板 |
| `cmd/ai-gateway` | 可运行 | 渠道注册、密钥隔离、OpenAI 兼容反代、SSE 透传、渠道掩码 |
| `cmd/worker` | 可运行 | 启动、定时轮询、`-once`、优雅退出；暂不写业务表 |

**常用命令**

```bash
cd services
go build ./...
go test ./...
NOOPSY_ENV=dev AUTH_DEV_SESSIONS=true go run ./cmd/api
```

数据库迁移用 `../scripts/migrate.sh`，演示数据用 `../scripts/seed-dev.sh`，端到端回归用 `../scripts/smoke-p2.py`。完整环境变量、令牌声明与迁移机制见 `../docs/engineering/backend-bootstrap.md`。

**依赖规则**

- `cmd/api` 与 `cmd/worker` 复用领域包，不重复实现业务规则。
- `cmd/ai-gateway` 只依赖 `internal/aigateway` 与平台基础设施，禁止导入业务领域包。
- 领域包之间通过接口或事件协作，不直接读写对方表。
- 厂商密钥只出现在 L1 网关环境变量，业务代码、数据库、日志、前端均不得出现。
