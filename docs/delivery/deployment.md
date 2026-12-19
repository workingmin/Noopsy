# TAP 心理援助系统 · 测试环境域名与发布方案

> 版本：v1.1　|　日期：2026-12-18
> 范围：7 个交互终端的演示环境；单域名 + 路径路由
> 配套：`../prototypes/index.html`（当前静态产物）、`../engineering/architecture.md`（部署形态）、`video-readiness.md`（视频 P0 上线闸门）、`../../deploy/`（脚本）

---

## 1. 访问入口

演示环境使用单域名 `noopsy-dev.fornai.im`，按路径区分终端。一个域名、一张证书，链接可直接发群。

| 编号 | 终端 | 路径 | 完整地址 |
|---|---|---|---|
| — | 入口 / 原型索引 | `/` | `https://noopsy-dev.fornai.im/` |
| S1 | 学生端 | `/student/` | `https://noopsy-dev.fornai.im/student/` |
| S2 | 家长端 | `/parent/` | `https://noopsy-dev.fornai.im/parent/` |
| S3 | 教职工端 | `/staff/` | `https://noopsy-dev.fornai.im/staff/` |
| S4a | 校级管理端 | `/school/` | `https://noopsy-dev.fornai.im/school/` |
| S4b | 区级管理端 / 大屏 | `/district/` | `https://noopsy-dev.fornai.im/district/` |
| S5 | 咨询服务端 | `/counselor/` | `https://noopsy-dev.fornai.im/counselor/` |
| S6 | 运营后台 | `/ops/` | `https://noopsy-dev.fornai.im/ops/` |
| — | 业务 API | `/api/` | `https://noopsy-dev.fornai.im/api/` |
| — | L1 模型网关 | 不暴露 | 仅 `127.0.0.1:9201` |

**命名说明**

- 不用 `test.fornai.im`：该域名已被 DramaLink 占用，共用会冲突 vhost 与 Cookie。
- 用 `-dev` 后缀：与同机 `admin-dev`、`creator-dev` 等项目习惯一致；脚本环境名仍为 `test`（`-i test`）。
- 演示期路径路由足够；若后续需要独立 Cookie/WAF/域名，再按 `/student` → `student.noopsy-dev.fornai.im` 平滑拆分，发布目录不需要改。

---

## 2. DNS 与 TLS

**现状（2026-12-18 核查）**

- `noopsy-dev.fornai.im` 解析到 `47.237.147.103`（`*.fornai.im` 为泛解析）。
- 该主机 80/443/36000 开放；Caddy 运行于 `/usr/local/caddy`，主配置 `import vhost/*.caddy`。
- 只需为 `noopsy-dev.fornai.im` 签发一张证书，Caddy 通过 HTTP-01 自动完成。

---

## 3. 端口与目录

| 组件 | 监听 | 说明 |
|---|---|---|
| Caddy | 80 / 443 | TLS、静态站点、`/api` 反代 |
| API | 127.0.0.1:9200 | 业务后端，仅本机监听；P1 起配置来自环境变量 |
| L1 模型网关 | 127.0.0.1:9201 | 模型协议聚合，仅本机监听 |
| Caddy admin | 127.0.0.1:2019 | reload 用 |
| SSH | 36000 | 发布与运维通道 |

API 的 P1 运行约定：

- 配置来自 `conf/env`（模板见 `deploy/conf/env.example`）；`run-api.sh` 传入的 `-c config.yaml` 被接受但不读取，后续接入 YAML 配置时再启用。
- 仓库 `migrations/` 需同步到 `/usr/local/services/noopsy/migrations`，并在重启前执行 `noopsy-api -migrate`；该步骤随 P2 发布联调并入 `deploy.sh`。
- `/healthz` 仅表示进程存活；发布后的就绪判定应轮询 `/readyz`，数据库或迁移未就绪时返回 503。
- 视频片段上传需配置 `OBJECT_STORAGE_UPLOAD_BASE`、`OBJECT_STORAGE_SIGNING_KEY` 与 `OBJECT_STORAGE_URL_TTL`；对象存储回调另用 `OBJECT_STORAGE_CALLBACK_SECRET`（未单独配置时复用签名密钥）。未配置时仅 `/clips` 返回 503、回调返回 503，不影响会话与信号主链路。
- 片段播放使用 `OBJECT_STORAGE_PLAYBACK_BASE`（未配置时复用上传网关地址）签发短时 `GET` 地址，播放必须携带 `X-Approval-Id`。
- `noopsy-worker` 使用同一组对象存储变量执行片段到期清理：先以签名 DELETE 删除对象，再置 `deleted` 并写 `video.clip.purged` 审计；`NOOPSY_ENV=prod` 时必须配置，否则拒绝启动。

发布目录按端独立，Caddy 按路径映射：

```text
/data/web/noopsy-dev/
  portal/{releases,current}     -> /
  s1/{releases,current}         -> /student/
  s2/{releases,current}         -> /parent/
  s3/{releases,current}         -> /staff/
  s4a/{releases,current}        -> /school/
  s4b/{releases,current}        -> /district/
  s5/{releases,current}         -> /counselor/
  s6/{releases,current}         -> /ops/

/usr/local/services/noopsy/
  bin/{releases,current}/noopsy-api
  conf/{config.yaml,env}
  script/run-api.sh
  log/api.log
```

---

## 4. 发布流程

```mermaid
flowchart LR
    A["main 分支<br/>工作区干净"] --> B["构建静态产物<br/>BUILD_INFO"]
    B --> C["上传到 releases/&lt;时间&gt;-&lt;sha&gt;"]
    C --> D["原子切换 current 符号链接"]
    D --> E["公网健康检查<br/>状态码 + 页面标记"]
    E -->|"通过"| F["清理旧版本<br/>保留 5 个"]
    E -->|"失败"| G["保留现场<br/>admin.sh rollback"]
```

- 新版本先完整上传到 `releases/<id>/`，再用 `ln -sfn` + `mv -Tf` 切换 `current`，避免半包。
- Caddy 的 root 指向 `current`，切换后无需 reload。
- 默认保留 5 个版本，回滚只改软链。

---

## 5. 常用命令

```bash
# 构建全部静态产物
bash deploy/build-static.sh --app all

# 构建真实前端并打包四端（W2 首发）
pnpm build
FRONTEND_SRC_PORTAL=apps/portal/dist \
FRONTEND_SRC_S1=apps/s1-student/dist \
FRONTEND_SRC_S3=apps/s3-staff/dist \
FRONTEND_SRC_S4A=apps/s4a-school/dist \
  bash deploy/build-static.sh --app all

# 只发布一个端
bash deploy/deploy.sh -i test --app s1 --frontend-only
bash deploy/deploy.sh -i test --app s3 --frontend-only
bash deploy/deploy.sh -i test --app s4a --frontend-only

# 发布全部终端 + API（API 从 services/cmd/api 构建）
bash deploy/deploy.sh -i test --app all --all

# 只看计划，不连远端
bash deploy/deploy.sh -i test --app all --all --dry-run

# 状态、版本、回滚、日志
bash deploy/admin.sh status
bash deploy/admin.sh releases s1
bash deploy/admin.sh rollback s1
bash deploy/admin.sh logs 200
```

---

## 6. 首次部署

```bash
# 建目录、装运行脚本与 env 模板；--with-caddy 会安装 vhost 并 reload（幂等）
bash deploy/bootstrap.sh --with-caddy
# 按需填写 /usr/local/services/noopsy/conf/env，并保持 600 权限
```

`bootstrap.sh` 会创建 `/data/web/noopsy-dev/{portal,s1..s6}` 与 `/usr/local/services/noopsy/{bin,conf,log,script}`。`--with-caddy` 会改动机器上的 Caddy 配置，执行前需确认；不传该参数时只准备目录与脚本。

---

## 7. 回滚

- 前端：`deploy/admin.sh rollback <app>`，切换 `current` 到上一版本，Caddy 立即生效。
- API：`deploy/admin.sh rollback api`，切换二进制软链并重启；发布脚本在启动失败时也会自动回滚。
- 数据库迁移不在 v1.0 自动化范围内；涉及 schema 变更时先备份并人工确认。

---

## 8. 会话与跨端访问

| 项 | 约定 |
|---|---|
| 会话 Cookie | Host-only（不设 Domain）、`Path=/`、`Secure`、`HttpOnly`、`SameSite=Lax` |
| 跨端跳转 | 同域同源，无需 CORS；API 与前端共享 `https://noopsy-dev.fornai.im` |
| 管理端 | `/school/`、`/district/`、`/ops/` 禁止 iframe |
| 演示保护 | `/ops/` 建议 Basic Auth；含真实数据时必须限制来源 IP |

**注意**：单域路径路由下，所有终端共享同一 Cookie 作用域。演示数据必须全部虚构；进入真实数据阶段后，优先把 S6 拆到独立域名。

---

## 9. 安全

- 全站 `X-Robots-Tag: noindex, nofollow`，避免被收录。
- 安全头：`nosniff`、`DENY`、`Referrer-Policy`、`Permissions-Policy`、HSTS、CSP。
- CSP 当前允许内联样式/脚本（原型需要）；正式前端接入后收紧到 nonce/hash。
- `conf/env` 与厂商密钥不入库；L1 厂商密钥只存在网关侧。
- 发布账号只授予目标目录权限，不用 root 直接 rsync。

---

## 10. 与 mitang 的对应关系

| mitang 做法 | Noopsy 对应 |
|---|---|
| `deploy/deploy.sh -i dev --app main` | `deploy/deploy.sh -i test --app s1` |
| `--all/--frontend-only/--backend-only` | 保留同名参数 |
| `releases/<id>` + 软链切换 | 每个路径独立 releases + `current` |
| 健康检查校验 commit | 静态页校验页面标记；API 校验 `/api/healthz` |
| `deploy/admin.sh` 状态/日志/回滚 | 保留状态、日志、版本、回滚 |
| Caddy 动静分离 + 反代 | 单站点多路径，`/api` 反代 |
| 生产发布需审批 | 脚本直接拒绝 `prod` |

---

## 11. 上线检查清单

| 检查项 | 通过标准 |
|---|---|
| DNS | `noopsy-dev.fornai.im` 解析到 `47.237.147.103` |
| 证书 | 单域名无 TLS 告警 |
| 健康检查 | `deploy/admin.sh status` 8 个路径全部 200 |
| 入口导航 | 首页卡片可跳转 7 个终端路径 |
| 回滚 | 任一端可回滚到上一版本并恢复访问 |
| 数据 | 页面均为虚构数据，无真实姓名与联系方式 |
| 端侧机型兼容 | Gate A 签字通过，矩阵覆盖 ≥90%，降级链路 100% 可用 |
| 生物特征合规 | Gate B 签字通过，PIPIA/DPIA 无未关闭高风险项 |
| 视频开关 | 白名单租户默认关闭，开启/关闭与回退演练通过 |
