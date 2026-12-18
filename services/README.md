# services · 后端服务

Go 单模块、三个可执行程序。当前为目录规划，`go.mod` 在后端启动阶段初始化。

```text
services/
  go.mod
  cmd/
    api/           # 业务 API，127.0.0.1:9200
    ai-gateway/    # L1 模型网关，127.0.0.1:9201
    worker/        # 异步任务，无监听端口
  internal/
    platform/      # 配置、数据库与 RLS、鉴权、幂等、审计
    identity/      # 租户、组织、账号、角色、绑定、授权
    assessment/    # 量表、任务、作答、计分、报告、档案
    alert/         # 规则、预警、个案、会商、转介、值守
    counseling/    # 机构、咨询师、订单、预约、履约、记录
    content/       # 内容、版本、审核、资源地图、课程
    notification/  # 模板、通知、回执、家校消息
    reporting/     # 指标快照、导出、督办、质控
    ai/            # L2 心理能力层
    aigateway/     # L1 协议适配、渠道、配额、密钥
    gatewayclient/ # L2 调用 L1 的客户端
    integration/   # 学籍、SSO、微信、短信、医院
```

**依赖规则**

- `cmd/api` 与 `cmd/worker` 复用领域包，不重复实现业务规则。
- `cmd/ai-gateway` 只能依赖 `internal/aigateway` 与标准库，禁止导入业务领域包。
- 领域包之间通过接口或事件协作，不直接读写对方表。
- 厂商密钥只出现在 L1 网关环境变量，业务代码、数据库、日志、前端均不得出现。

模块职责与端口见 `../docs/engineering/architecture.md`，接口见 `../docs/engineering/api-spec.md`。
