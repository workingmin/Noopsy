# contracts · 前后端契约

接口与事件的单一事实来源。文档解释语义，契约约束字段与枚举。

```text
contracts/
  openapi/
    tap.v1.yaml
  events/
    alert.created.schema.json
    case.transitioned.schema.json
```

**流程**

1. 修改 `../docs/engineering/api-spec.md`。
2. 同步 OpenAPI 与事件 Schema。
3. CI 执行 lint 与兼容性检查，阻断破坏性变更。
4. 生成 `packages/api-client`，前端升级依赖。

**版本**

- 路径主版本升级才允许破坏性变更；新增字段与枚举扩值不升版本。
- 事件 Schema 采用向后兼容演进，消费方必须容忍未知字段。
- 禁止在契约中写入真实密钥、内部主机名与个人信息。
