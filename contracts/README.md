# contracts · 前后端契约

接口与事件的单一事实来源。文档解释语义，契约约束字段与枚举。

```text
contracts/
  openapi/
    tap.v1.yaml                   # 210 条路径、238 个操作（生成物，禁止手改）
  events/
    alert.created.schema.json     # 预警创建事件
    case.transitioned.schema.json # 个案创建与状态流转事件
```

**当前状态**

- `tap.v1.yaml` 由 `../scripts/gen-openapi.py` 从 `../docs/engineering/api-spec.md` 生成。
- `x-tap-status: implemented` 标记 P2 已实现路由（24 个），其余按终端切片补齐。
- 每个操作带 `x-tap-function`、`x-tap-data-scope`、`x-tap-aud`；AI 对话标记 `x-tap-sse`。

```bash
python3 scripts/gen-openapi.py          # 生成
python3 scripts/gen-openapi.py --check  # CI 漂移检测
npx @redocly/cli@2 lint contracts/openapi/tap.v1.yaml
```

**流程**

1. 修改 `../docs/engineering/api-spec.md`。
2. 运行生成器，补齐新增核心请求/响应模型。
3. CI 执行 lint 与漂移检查，阻断破坏性变更。
4. 生成 `packages/api-client`，前端升级依赖。

**版本**

- 路径主版本升级才允许破坏性变更；新增字段与枚举扩值不升版本。
- 事件 Schema 采用向后兼容演进，消费方必须容忍未知字段。
- 禁止在契约中写入真实密钥、内部主机名与个人信息。
