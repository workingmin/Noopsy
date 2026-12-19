# Noopsy 测试环境发布

参考 mitang 的发布结构：构建 → 上传 release → 原子切换软链 → 健康检查 → 保留 N 个版本。

## 访问路径

单域名 `https://noopsy-dev.fornai.im`，按路径区分终端：

| app | 路径 | 内容 |
|---|---|---|
| portal | `/` | 原型入口 |
| s1 | `/student/` | 学生端 |
| s2 | `/parent/` | 家长端 |
| s3 | `/staff/` | 教职工端 |
| s4a | `/school/` | 校级管理端 |
| s4b | `/district/` | 区级管理端 |
| s5 | `/counselor/` | 咨询服务端（`/counselor/app` 咨询师端，`/counselor/web` 机构端） |
| s6 | `/ops/` | 运营后台 |
| api | `/api/` | 业务 API |

完整规划见 `../docs/delivery/deployment.md`。

## 目录

```text
deploy/
  deploy.sh                 发布入口
  build-static.sh           静态产物构建
  admin.sh                  状态 / 版本 / 回滚 / 日志
  script/run-api.sh         API 进程管理
  caddy/                    Caddy 站点配置
  conf/env.example          服务端变量模板
```

## 常用命令

```bash
bash deploy/deploy.sh -i test --app all --all
bash deploy/deploy.sh -i test --app s1 --frontend-only
bash deploy/deploy.sh -i test --app s3 --frontend-only
bash deploy/deploy.sh -i test --app s4a --frontend-only
bash deploy/deploy.sh -i test --app all --all --dry-run
bash deploy/admin.sh status
bash deploy/admin.sh rollback s1
```

## 首次部署

```bash
ssh -p 36000 ops@47.237.147.103          # 确认免密
bash deploy/bootstrap.sh --with-caddy    # 建目录 + 装脚本 + 可选装 Caddy
# 填写 /usr/local/services/noopsy/conf/env
```

## 覆盖变量

`REMOTE_HOST`、`REMOTE_PORT`、`REMOTE_USER`、`FRONTEND_ROOT`、`SERVICE_DIR`、`BUILD_ROOT`、`API_PORT`、`KEEP_RELEASES`、`CURL_AUTH`，用法见脚本 `--help`。

## 约束

- 只允许 `main` 分支、工作区干净时发布。
- 脚本拒绝 `prod`，生产发布需单独审批。
- 真实前端接入后，用 `FRONTEND_SRC_S1=apps/s1-student/dist` 这类变量指向构建目录。
- W2 首发四端：`FRONTEND_SRC_PORTAL=apps/portal/dist`、`FRONTEND_SRC_S1=apps/s1-student/dist`、`FRONTEND_SRC_S3=apps/s3-staff/dist`、`FRONTEND_SRC_S4A=apps/s4a-school/dist`。
- 演示 persona 登录需在 `conf/env` 设置 `DEMO_MODE=true` 与 `DEMO_KEY`；演示结束改回 `false`。
- 当前 API 未实现，`--app all --all` 会跳过后端并给出提示。
