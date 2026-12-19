# TAP 心理援助系统 · 后端接口设计

> 版本：v1.0　|　日期：2026-12-19
> 范围：7 个终端（S1–S6）、8 个功能域（F1–F8）
> 配套：`../product/functional-spec.md`（功能与状态机）、`architecture.md`（分层与部署）、`database-design.md`（库表）、`../../migrations/0001_init.sql`（初始化 DDL）

---

## 1. 设计基线

| 项 | 约定 | 说明 |
|---|---|---|
| 传输 | HTTPS + JSON UTF-8 | 流式对话使用 SSE；文件走对象存储直传 |
| 基址 | `/api/v1` | 与前端同域，Caddy 将 `/api/*` 反代至 9200 端口 |
| 版本 | 路径主版本 + 兼容演进 | 破坏性变更升 `/v2`；字段新增与枚举扩值不升版本 |
| 身份 | 会话 Cookie 或 Bearer Token | Web 用 Cookie，APP 用 Bearer；两者等价，按 `aud` 隔离终端 |
| 租户 | 服务端从会话派生 | 客户端不得传 `tenant_id`；传入一律忽略并记录审计 |
| 主键 | UUIDv7 字符串 | 时间有序，便于索引与分片；对外不暴露自增 ID |
| 时间 | RFC3339，带时区 | 统一 `+08:00`；纯日期字段用 `YYYY-MM-DD` |
| 枚举 | lower_snake_case | 如 `pending_review`、`referred_org`，与库表取值一致 |
| 分页 | 游标分页 | `limit` + `cursor`；导出类走异步任务，不做大结果集分页 |
| 幂等 | `Idempotency-Key` | 所有产生副作用的创建与状态变更接口必须携带 |
| 并发 | `ETag` + `If-Match` | 工单、个案、订单等可变资源使用乐观锁 |
| 追踪 | `X-Request-Id` + `traceparent` | 网关生成，全链路透传，响应回显 `trace_id` |
| 语言 | `Accept-Language: zh-CN` | 错误消息与报告文案按语言返回，枚举值不翻译 |

### 1.1 终端与接入路径

| 终端 | 客户端标识 | 会话 Cookie | 主要认证 | 默认数据范围 |
|---|---|---|---|---|
| S1 学生端 | `s1` | `tap_s1_session` | 班级码、学号、手机号、微信 | `self` |
| S2 家长端 | `s2` | `tap_s2_session` | 微信授权 + 手机号、邀请码 | `self`（绑定的子女） |
| S3 教职工端 | `s3` | `tap_s3_session` | 手机号 + 密码/验证码、SSO | `class` / `school` |
| S4a 校级管理端 | `s4a` | `tap_s4a_session` | 账号 + 密码 + 双因素 | `school` |
| S4b 区级管理端 | `s4b` | `tap_s4b_session` | 账号 + 密码 + 双因素、SSO | `district` |
| S5 咨询服务端 | `s5` | `tap_s5_session` | 手机号 + 密码 + 双因素 | `org` / `self` |
| S6 运营后台 | `s6` | `tap_s6_session` | 账号 + 密码 + TOTP | `platform` / `tenant` |

**隔离规则**

1. 每个终端使用独立 Cookie 名与独立 `aud`，令牌不可跨端使用；跨端调用返回 `AUTH_TERMINAL_MISMATCH`。
2. 同一自然人可拥有多个角色，但同一时刻只有一个活动角色；切换角色调用 `POST /auth/contexts`，服务端重新签发会话。
3. 教师与家长身份即使同手机号也不共享会话；S3 与 S2 的 Cookie 相互不可见其数据。
4. `X-Client` 仅用于埋点与风控，鉴权以会话 `aud` 为准，不信任请求头声明。
5. 管理端（S3/S4a/S4b/S5/S6）强制 MFA；S1/S2 在敏感操作（改绑手机号、导出、撤回授权）时二次验证。

### 1.2 会话声明

| 声明 | 示例 | 用途 |
|---|---|---|
| `sub` | `0193f2...` | 用户 ID |
| `aud` | `s3` | 终端受众，决定可访问的接口组 |
| `tenant_id` | `0193a0...` | 当前租户 |
| `org_ids` | `["0193b1..."]` | 当前角色关联的组织节点 |
| `role` | `psy_teacher` | 活动角色 |
| `scope` | `school` | 数据范围：`self/class/school/district/org/tenant/platform` |
| `amr` | `["pwd","sms"]` | 认证方式，敏感操作校验 |
| `exp` | `1766000000` | 绝对过期时间；空闲 30 分钟失效 |

---

## 2. 统一协议

### 2.1 成功响应

```json
{
  "code": "OK",
  "message": "success",
  "data": {
    "id": "0193f2c1-7f6a-7c2e-9a51-2f0f4d1b8c33"
  },
  "trace_id": "4f9c1d2e8a7b4c6d",
  "server_time": "2026-12-18T10:00:00+08:00"
}
```

- HTTP 2xx 时 `code` 恒为 `OK`；业务失败使用 4xx/5xx 与非 `OK` 错误码。
- `data` 为对象或数组；无返回体时为 `null`，不省略字段。
- 创建成功返回 `201` 与 `Location`；异步任务返回 `202` 与任务地址。

### 2.2 错误响应

```json
{
  "code": "STATE_TRANSITION_INVALID",
  "message": "当前状态不允许该操作",
  "data": {
    "current_status": "closed",
    "allowed_actions": ["reopen"]
  },
  "trace_id": "4f9c1d2e8a7b4c6d",
  "server_time": "2026-12-18T10:00:00+08:00"
}
```

- `message` 面向用户，可本地化；`code` 面向程序，不可变。
- 校验失败时 `data.errors` 为字段级数组：`[{"field":"level","code":"required","message":"..."}]`。
- 5xx 不返回堆栈、SQL 或内部主机信息。

### 2.3 分页

请求：`GET /api/v1/staff/alerts?limit=20&cursor=eyJ0IjoiMjAyNi0xMi0xOFQwOTo1ODowMFoifQ`

```json
{
  "code": "OK",
  "message": "success",
  "data": {
    "items": [],
    "page": {
      "limit": 20,
      "next_cursor": "eyJ0IjoiMjAyNi0xMi0xOFQwOTo1ODowMFoifQ",
      "has_more": true,
      "total": null
    }
  }
}
```

- 游标为不透明字符串，默认按 `created_at DESC, id DESC` 排序。
- `total` 仅在管理端小结果集返回；大表统计走报表接口。
- `limit` 默认 20、最大 100；导出接口不受此限制。

### 2.4 幂等与并发

| 场景 | 要求 | 行为 |
|---|---|---|
| 创建测评提交、求助、预警、转介、派单、咨询记录 | `Idempotency-Key: <uuid>` | 24 小时内同键同体返回首次结果；同键不同体返回 `IDEMPOTENCY_KEY_REUSED` |
| 工单与订单状态变更 | `If-Match: "<version>"` | 版本不一致返回 `409 CONFLICT_VERSION`，响应带当前 `ETag` |
| 重复提交同一测评 | 服务端唯一约束 + 幂等键 | 返回首次提交结果，不重复计分 |
| 网络重试 | 客户端指数退避，最多 2 次 | 仅对 5xx 与超时重试；4xx 不重试 |

### 2.5 敏感数据访问

| 场景 | 附加要求 |
|---|---|
| 读取 L3 个人数据（测评明细、学生档案） | 必须携带 `X-Access-Reason`，长度 ≥8，写入审计 |
| 读取 L4 数据（咨询记录、危机详情） | 必须携带 `X-Access-Reason` 与 `X-Approval-Id`；无审批返回 `APPROVAL_REQUIRED` |
| 危机破例 | `X-Approval-Id` 指向双人复核记录，有效期 ≤4 小时，仅解封必要字段 |
| 导出 | 走审批与异步任务，文件带水印、有效期与接收人绑定 |

### 2.6 限流

| 接口组 | 维度 | 限制 |
|---|---|---|
| 登录与验证码 | IP + 手机号 | 10 次/分钟，验证码 5 次/小时 |
| AI 对话 | 用户 | 30 条/分钟，300 条/日；租户配额由 `tenant_ai_policy` 控制 |
| 测评自动保存 | 会话 | 120 次/分钟 |
| 报告与列表查询 | 用户 | 120 次/分钟 |
| 导出与批量导入 | 租户 | 5 次/小时，单文件 ≤50 MB |
| 开放接口 | API Key | 600 次/分钟，按合同配置 |

超限返回 `429 RATE_LIMITED`，响应头带 `Retry-After` 与 `X-RateLimit-Remaining`。

### 2.7 异步任务

导出、批量导入、学籍同步、模型评测均返回任务对象：

```json
{
  "code": "OK",
  "message": "accepted",
  "data": {
    "job_id": "0193f3a2-1c44-7b0e-8d6f-6a2b9c7e5d10",
    "status": "queued",
    "poll_url": "/api/v1/staff/exports/0193f3a2-1c44-7b0e-8d6f-6a2b9c7e5d10"
  }
}
```

任务状态：`queued → running → succeeded | failed | cancelled | expired`。完成后下载地址有效期 24 小时，过期返回 `EXPORT_EXPIRED`。

---

## 3. 接口清单

> 数据范围列表示服务端强制收敛的最大范围；实际权限取「角色权限 ∩ 数据范围」。

### 3.1 认证与元数据（全部终端）

| 方法 | 路径 | 说明 | 功能 | 数据范围 |
|---|---|---|---|---|
| POST | `/auth/sms-codes` | 发送登录/二次验证短信 | F8-01 | `public` |
| POST | `/auth/sessions` | 手机号 + 密码或验证码登录 | F8-01 | `public` |
| POST | `/auth/class-code/sessions` | 班级码零注册登录，签发普查会话 | F1-03 | `public` |
| POST | `/auth/demo-sessions` | 演示环境固定 persona 会话（需 `X-Demo-Key`） | F8-01 | `public` |
| POST | `/auth/wechat/sessions` | 微信授权码换取会话 | F8-01 | `public` |
| POST | `/auth/sso/sessions` | 教育云/企微/钉钉 OIDC 或 CAS 登录 | F8-01、F7-04 | `public` |
| POST | `/auth/activations` | 邀请码激活并设置密码 | F8-01 | `public` |
| GET | `/auth/session` | 当前会话、可用角色与权限摘要 | F8-01 | `self` |
| POST | `/auth/contexts` | 切换活动角色并重新签发会话 | F8-01、F8-02 | `self` |
| POST | `/auth/mfa/challenges` | 发起二次验证 | F8-01 | `self` |
| DELETE | `/auth/session` | 退出当前终端 | F8-01 | `self` |
| GET | `/meta/enums` | 枚举、状态机、字典与版本 | F8-01 | `public` |
| GET | `/meta/version` | 服务版本、能力开关与维护窗口 | F8-01 | `public` |
| GET | `/meta/permissions` | 当前角色权限码清单 | F8-02 | `self` |

### 3.2 S1 学生端

| 方法 | 路径 | 说明 | 功能 | 数据范围 |
|---|---|---|---|---|
| GET | `/student/me` | 本人资料、班级、授权状态 | F8-01 | `self` |
| PATCH | `/student/me` | 修改昵称、头像、绑定手机号 | F8-01 | `self` |
| GET | `/student/consents` | 本人相关授权记录 | F1-09 | `self` |
| POST | `/student/consents/{consentId}/signatures` | 14 岁以上本人签署授权 | F1-09 | `self` |
| GET | `/student/assessment-tasks` | 待完成与历史测评任务 | F1-03 | `self` |
| GET | `/student/assessment-tasks/{taskId}` | 任务说明、量表与时间窗 | F1-03 | `self` |
| POST | `/student/assessment-tasks/{taskId}/sessions` | 开始作答，生成作答会话 | F1-03 | `self` |
| GET | `/student/assessment-sessions/{sessionId}` | 作答进度与断点恢复 | F1-03 | `self` |
| PATCH | `/student/assessment-sessions/{sessionId}/answers` | 批量保存答案 | F1-03 | `self` |
| POST | `/student/assessment-sessions/{sessionId}/submissions` | 提交作答并触发计分 | F1-03、F1-04 | `self` |
| GET | `/student/assessment-sessions/{sessionId}/result` | 计分结果与等级 | F1-08 | `self` |
| GET | `/student/reports/{reportId}` | 学生版报告解读 | F1-08 | `self` |
| GET | `/student/ai/conversations` | 对话列表 | F3-01 | `self` |
| POST | `/student/ai/conversations` | 新建对话，冻结能力版本 | F3-01、F3-08 | `self` |
| POST | `/student/ai/conversations/{id}/messages` | 发送消息，SSE 流式返回 | F3-01、F3-02 | `self` |
| POST | `/student/ai/conversations/{id}/handoffs` | 请求转人工或心理老师 | F3-02、F3-07 | `self` |
| POST | `/student/ai/conversations/{id}/closures` | 结束对话 | F3-01 | `self` |
| POST | `/student/ai/transcriptions` | 语音转写为文本（ASR） | F3-01 | `self` |
| POST | `/student/ai/conversations/{id}/speech` | 文本转语音，返回音频地址（TTS） | F3-10 | `self` |
| GET | `/student/avatar-profile` | 虚拟形象、音色与开关配置 | F3-10 | `self` |
| PATCH | `/student/avatar-profile` | 更新形象、音色与开关 | F3-10 | `self` |
| GET | `/student/ai/video-sessions` | 视频咨询会话列表 | F3-10 | `self` |
| POST | `/student/ai/video-sessions` | 创建视频咨询会话，校验视频采集授权 | F3-10、F3-11 | `self` |
| GET | `/student/ai/video-sessions/{id}` | 会话状态、采集质量与降级原因 | F3-10、F3-11 | `self` |
| POST | `/student/ai/video-sessions/{id}/signals` | 批量上报端侧派生特征 | F3-11 | `self` |
| POST | `/student/ai/video-sessions/{id}/clips` | 申请授权短片段上传地址 | F3-11 | `self` |
| POST | `/student/ai/video-sessions/{id}/clips/{clipId}/completion` | 登记片段上传完成与完整性摘要 | F3-11 | `self` |
| POST | `/student/ai/video-sessions/{id}/closures` | 结束视频会话并触发摘要 | F3-10、F3-12 | `self` |
| GET | `/student/ai/video-sessions/{id}/summary` | 多模态会话摘要（本人可见） | F3-11、F3-12 | `self` |
| GET | `/student/programs` | 自助干预练习包 | F3-03 | `self` |
| POST | `/student/programs/{programId}/enrollments` | 加入练习 | F3-03 | `self` |
| GET | `/student/enrollments` | 练习进度 | F3-03、F3-04 | `self` |
| POST | `/student/enrollments/{id}/checkins` | 打卡与作业提交 | F3-04 | `self` |
| POST | `/student/enrollments/{id}/completions` | 完成练习并触发复测 | F3-04 | `self` |
| GET | `/student/mood-entries` | 情绪日记列表 | F3-05 | `self` |
| POST | `/student/mood-entries` | 记录情绪与事件 | F3-05 | `self` |
| GET | `/student/letters` | 匿名信箱来信与回信 | F3-09 | `self` |
| POST | `/student/letters` | 投递匿名信 | F3-09 | `self` |
| GET | `/student/letters/{id}` | 信件详情与处理状态 | F3-09 | `self` |
| POST | `/student/help-requests` | 一键求助，生成预警 | F2-03 | `self` |
| GET | `/student/help-requests/{id}` | 求助进度：已收到、处理人、下一步 | F3-07 | `self` |
| GET | `/student/contents` | 科普与课程列表 | F3-06、F6-01 | `self` |
| GET | `/student/contents/{id}` | 内容详情 | F3-06 | `self` |
| GET | `/student/contents/{id}/playback` | 视频 HLS 播放地址与字幕 | F6-01 | `self` |
| POST | `/student/contents/{id}/read-events` | 阅读进度与完成事件 | F6-06 | `self` |
| GET | `/student/me/growth` | 成长记录与测评曲线 | F1-06、F3-05 | `self` |
| GET | `/student/notifications` | 站内通知 | F8-04 | `self` |
| POST | `/student/notifications/{id}/reads` | 标记已读 | F8-04 | `self` |

### 3.3 S2 家长端

| 方法 | 路径 | 说明 | 功能 | 数据范围 |
|---|---|---|---|---|
| GET | `/parent/me` | 家长资料与绑定子女 | F8-01 | `self` |
| POST | `/parent/binding-invites/validations` | 校验亲子邀请码 | F1-09 | `self` |
| POST | `/parent/bindings` | 发起亲子绑定 | F1-09 | `self` |
| GET | `/parent/bindings` | 绑定关系与审核状态 | F1-09 | `self` |
| DELETE | `/parent/bindings/{id}` | 解绑（需二次验证） | F1-09 | `self` |
| GET | `/parent/children` | 子女列表 | F8-02 | `self` |
| GET | `/parent/children/{studentId}/reports` | 子女报告列表 | F1-08、F5-06 | `self` |
| GET | `/parent/reports/{reportId}` | 家长版报告解读 | F1-08、F5-06 | `self` |
| GET | `/parent/children/{studentId}/consents` | 待签与已签授权 | F1-09 | `self` |
| POST | `/parent/consents/{consentId}/signatures` | 监护人签署授权 | F1-09 | `self` |
| POST | `/parent/consents/{consentId}/revocations` | 撤回授权，立即生效 | F1-09、F5-06 | `self` |
| GET | `/parent/courses` | 家长课堂 | F5-05 | `self` |
| POST | `/parent/courses/{courseId}/enrollments` | 报名课程 | F5-05 | `self` |
| POST | `/parent/enrollments/{id}/progress` | 上报学习进度 | F5-05 | `self` |
| GET | `/parent/appointments/options` | 可预约机构、咨询师与时段 | F4-03 | `self` |
| POST | `/parent/appointments` | 预约咨询 | F4-03 | `self` |
| DELETE | `/parent/appointments/{id}` | 取消预约 | F4-03 | `self` |
| GET | `/parent/threads` | 家校沟通会话 | F5-04 | `self` |
| GET | `/parent/threads/{id}/messages` | 沟通消息 | F5-04 | `self` |
| POST | `/parent/threads/{id}/messages` | 发送消息 | F5-04 | `self` |
| GET | `/parent/crisis-guidance` | 危机时家长行动指引 | F5-09 | `self` |
| GET | `/parent/resources` | 医院、机构与热线地图 | F6-05 | `self` |
| GET | `/parent/notifications` | 站内通知 | F8-04 | `self` |
| POST | `/parent/notifications/{id}/reads` | 标记已读 | F8-04 | `self` |

### 3.4 S3 教职工端

| 方法 | 路径 | 说明 | 功能 | 数据范围 |
|---|---|---|---|---|
| GET | `/staff/workbench` | 待办、预警、测评与沟通摘要 | F8-01 | `class` / `school` |
| GET | `/staff/students` | 学生检索（班级、关键词、风险等级） | F1-06、F5-01 | `class` / `school` |
| GET | `/staff/students/{studentId}` | 学生档案摘要（按角色脱敏） | F1-06 | `class` / `school` |
| GET | `/staff/students/{studentId}/timeline` | 测评、预警、咨询、干预时间轴 | F1-06 | `class` / `school` |
| GET | `/staff/assessment-tasks` | 测评任务列表 | F1-01 | `school` |
| POST | `/staff/assessment-tasks` | 创建普查任务 | F1-01、F1-02 | `school` |
| GET | `/staff/instruments` | 量表目录列表（六板块、常模与状态） | F1-10 | `school` |
| GET | `/staff/instruments/{instrumentId}` | 量表详情、维度与题目结构 | F1-10 | `school` |
| PATCH | `/staff/assessment-tasks/{id}` | 调整时间窗、范围与提醒 | F1-01 | `school` |
| GET | `/staff/assessment-tasks/{id}/progress` | 班级完成率与催办状态 | F1-05 | `school` |
| POST | `/staff/assessment-tasks/{id}/reminders` | 一键催办 | F1-05 | `school` |
| GET | `/staff/assessment-sessions/{sessionId}/result` | 查看个体测评结果 | F1-08 | `class` / `school` |
| GET | `/staff/reports/{reportId}` | 教师版报告 | F1-08 | `class` / `school` |
| GET | `/staff/dashboard/class` | 班级红黄绿看板 | F5-01 | `class` |
| GET | `/staff/dashboard/school` | 校级态势与完成率 | F7-02 | `school` |
| POST | `/staff/teacher-reports` | 一键上报（≤3 项，支持图片与语音） | F5-03 | `class` |
| GET | `/staff/teacher-reports` | 本人与本班上报记录 | F5-03 | `class` |
| GET | `/staff/teacher-reports/{id}` | 上报处理状态与关联预警 | F5-03 | `class` |
| GET | `/staff/alerts` | 预警列表（等级、状态、来源） | F2-02 | `class` / `school` |
| GET | `/staff/alerts/{id}` | 预警详情与命中依据 | F2-02、F2-09 | `class` / `school` |
| POST | `/staff/alerts/{id}/reviews` | 复核：排除、确认、升级 | F2-05 | `school` |
| POST | `/staff/alerts/{id}/assignments` | 指派处置人 | F2-05、F2-06 | `school` |
| GET | `/staff/cases` | 个案列表 | F2-05 | `class` / `school` |
| GET | `/staff/cases/{id}` | 个案详情与处置台账 | F2-05、F2-09 | `school` |
| POST | `/staff/cases/{id}/transitions` | 状态流转（干预、转介、回访、结案） | F2-05 | `school` |
| GET | `/staff/cases/{id}/actions` | 处置记录 | F2-09 | `school` |
| POST | `/staff/cases/{id}/actions` | 新增处置记录与附件 | F2-09 | `school` |
| POST | `/staff/cases/{id}/meetings` | 发起个案会商 | F5-08 | `school` |
| POST | `/staff/cases/{id}/referrals` | 机构或医疗转介 | F4-01、F4-08 | `school` |
| GET | `/staff/threads` | 家校沟通会话 | F5-04 | `class` |
| POST | `/staff/threads` | 发起沟通 | F5-04 | `class` |
| POST | `/staff/threads/{id}/messages` | 发送沟通消息 | F5-04 | `class` |
| GET | `/staff/letters` | 匿名信箱待回列表 | F3-09 | `school` |
| GET | `/staff/letters/{id}` | 信件详情、回信 SLA 与处理记录 | F3-09 | `school` |
| POST | `/staff/letters/{id}/assignments` | 指派回信人与回信 SLA | F3-09 | `school` |
| POST | `/staff/letters/{id}/replies` | 回信（高风险需破例审批） | F3-09 | `school` |
| GET | `/staff/students/{studentId}/video-sessions` | 授权范围内的视频会话记录 | F3-11、F3-12 | `class` / `school` |
| GET | `/staff/video-sessions/{id}/signals` | 聚合信号、质量与摘要（强审计） | F3-11、F3-12 | `class` / `school` |
| GET | `/staff/video-clips/{clipId}/playback` | 审批后播放片段（短时签名地址，逐次留痕） | F3-11、F8-05 | `class` / `school` |
| GET | `/staff/courses` | 教师培训课程 | F5-07 | `school` |
| POST | `/staff/courses/{courseId}/enrollments` | 报名培训 | F5-07 | `school` |
| GET | `/staff/me/training-records` | 学时与培训记录 | F5-07 | `self` |
| POST | `/staff/exports` | 申请导出（默认脱敏） | F8-06 | `school` |
| GET | `/staff/exports/{id}` | 导出进度与下载地址 | F8-06 | `school` |

### 3.5 S4a 校级管理端

| 方法 | 路径 | 说明 | 功能 | 数据范围 |
|---|---|---|---|---|
| GET | `/school/org/tree` | 年级、班级组织树 | F7-04 | `school` |
| POST | `/school/org/nodes` | 新增组织节点 | F7-04 | `school` |
| PATCH | `/school/org/nodes/{id}` | 调整名称、排序与负责人 | F7-04 | `school` |
| DELETE | `/school/org/nodes/{id}` | 停用节点（有在册学生时拒绝） | F7-04 | `school` |
| GET | `/school/users` | 账号列表与状态 | F7-04 | `school` |
| POST | `/school/user-imports` | 批量导入教师与学生 | F7-04 | `school` |
| GET | `/school/user-imports/{id}` | 导入结果与错误行 | F7-04 | `school` |
| POST | `/school/users/{id}/invitations` | 重新发送激活邀请 | F7-04 | `school` |
| PATCH | `/school/users/{id}/roles` | 调整角色与数据范围 | F8-02 | `school` |
| POST | `/school/users/{id}/disables` | 停用账号并转交个案 | F8-02 | `school` |
| GET | `/school/roles` | 角色与权限模板 | F8-02 | `school` |
| PATCH | `/school/roles/{id}/permissions` | 调整角色权限 | F8-02 | `school` |
| GET | `/school/settings` | 校本配置（量表、流程、品牌） | F7-04 | `school` |
| PATCH | `/school/settings` | 修改校本配置 | F7-04 | `school` |
| GET | `/school/gateway` | 私域网关状态与同步游标 | F8-01 | `school` |
| GET | `/school/gateway/keys` | 学校密钥对与有效期 | F8-03 | `school` |
| POST | `/school/gateway/keys/rotations` | 轮换学校密钥 | F8-03 | `school` |
| POST | `/school/gateway/sync-jobs` | 触发组织或学籍同步 | F7-04 | `school` |
| GET | `/school/gateway/sync-jobs/{id}` | 同步结果与差异 | F7-04 | `school` |
| GET | `/school/dashboard` | 校级驾驶舱 | F7-02 | `school` |
| GET | `/school/alerts` | 待复核预警列表（校级聚合） | F2-02、F7-02 | `school` |
| GET | `/school/submissions` | 向区县上报的记录 | F2-08、F7-03 | `school` |
| POST | `/school/submissions` | 提交危机事件或统计上报 | F2-08 | `school` |
| GET | `/school/audit-logs` | 校内审计查询 | F8-05 | `school` |
| GET | `/school/exports` | 导出申请列表 | F8-06 | `school` |
| POST | `/school/exports/{id}/approvals` | 审批导出 | F8-06 | `school` |
| GET | `/school/integrations` | 教育云、企微、学籍集成状态 | F7-04 | `school` |
| POST | `/school/integrations/{id}/sync-jobs` | 手动触发集成同步 | F7-04 | `school` |

### 3.6 S4b 区级管理端

| 方法 | 路径 | 说明 | 功能 | 数据范围 |
|---|---|---|---|---|
| GET | `/district/dashboard` | 区域驾驶舱与大屏数据 | F7-01 | `district` |
| GET | `/district/dashboard/trends` | 普查率、处置率、预警趋势 | F7-01、F7-02 | `district` |
| GET | `/district/comparisons` | 校际与学段对比（聚合） | F7-08 | `district` |
| GET | `/district/schools` | 辖区学校列表与开通状态 | F7-04 | `district` |
| POST | `/district/schools` | 新增学校租户 | F7-04 | `district` |
| GET | `/district/schools/{id}` | 学校概况与处置指标 | F7-02 | `district` |
| GET | `/district/submissions` | 学校上报列表 | F2-08、F7-03 | `district` |
| POST | `/district/submissions/{id}/acceptances` | 接收上报 | F7-03 | `district` |
| POST | `/district/submissions/{id}/returns` | 退回补正 | F7-03 | `district` |
| GET | `/district/events` | 危机事件汇总（事件级） | F2-08 | `district` |
| GET | `/district/events/{id}` | 事件详情（默认不下钻个人） | F2-08 | `district` |
| POST | `/district/events/{id}/acknowledgements` | 事件签收 | F2-08 | `district` |
| GET | `/district/supervisions` | 督办任务列表 | F7-03 | `district` |
| POST | `/district/supervisions` | 新建督办 | F7-03 | `district` |
| POST | `/district/supervisions/{id}/urges` | 催办 | F7-03 | `district` |
| POST | `/district/supervisions/{id}/closures` | 关闭督办 | F7-03 | `district` |
| POST | `/district/tasks` | 下发政策任务或专项普查 | F7-03 | `district` |
| POST | `/district/exports` | 申请区县解密导出 | F8-06 | `district` |
| GET | `/district/exports/{id}` | 导出进度与加密包 | F8-06 | `district` |
| GET | `/district/audit-logs` | 区级审计查询 | F8-05 | `district` |

### 3.7 S5 咨询服务端

| 方法 | 路径 | 说明 | 功能 | 数据范围 |
|---|---|---|---|---|
| GET | `/counselor/me` | 咨询师资料与接单状态 | F4-02 | `self` |
| PATCH | `/counselor/me` | 修改擅长领域、服务方式 | F4-02 | `self` |
| GET | `/counselor/me/qualifications` | 资质与有效期 | F4-02、F7-05 | `self` |
| POST | `/counselor/me/qualifications` | 提交资质材料 | F7-05 | `self` |
| GET | `/counselor/me/availabilities` | 排班与可约时段 | F4-03 | `self` |
| PUT | `/counselor/me/availabilities` | 覆盖式更新排班 | F4-03 | `self` |
| GET | `/counselor/me/metrics` | 接单、首访、结案指标 | F7-06 | `self` |
| GET | `/counselor/me/usage` | 服务计量（不结算） | F4-09 | `self` |
| GET | `/counselor/org/counselors` | 机构咨询师列表 | F4-02 | `org` |
| POST | `/counselor/org/counselor-invitations` | 邀请咨询师入驻 | F4-02 | `org` |
| PATCH | `/counselor/org/counselors/{id}` | 调整服务能力与状态 | F4-02 | `org` |
| GET | `/counselor/orders` | 待接与进行中订单 | F4-03 | `org` / `self` |
| GET | `/counselor/orders/{id}` | 订单详情（不含学生敏感明细） | F4-03 | `org` / `self` |
| POST | `/counselor/orders/{id}/acceptances` | 接单 | F4-03 | `self` |
| POST | `/counselor/orders/{id}/declines` | 拒单并说明原因 | F4-03 | `self` |
| GET | `/counselor/orders/{id}/appointments` | 预约与排期 | F4-03 | `org` / `self` |
| POST | `/counselor/orders/{id}/appointments` | 创建预约 | F4-03 | `self` |
| PATCH | `/counselor/appointments/{id}` | 改约或取消 | F4-03 | `self` |
| POST | `/counselor/appointments/{id}/rtc-sessions` | 创建或加入真人视频咨询房间 | F4-03 | `self` |
| GET | `/counselor/orders/{id}/sessions` | 履约记录 | F4-04 | `org` / `self` |
| POST | `/counselor/orders/{id}/sessions` | 开始一次咨询 | F4-04 | `self` |
| PATCH | `/counselor/sessions/{id}` | 更新履约状态与时长 | F4-04 | `self` |
| POST | `/counselor/sessions/{id}/notes` | 写入结构化个案记录（L4 加密） | F4-05 | `self` |
| POST | `/counselor/sessions/{id}/closures` | 结束本次咨询 | F4-04 | `self` |
| GET | `/counselor/video-sessions/{id}/signals` | 个案授权范围内的视频信号摘要 | F3-11、F4-05 | `self` / `org` |
| GET | `/counselor/video-clips/{clipId}/playback` | 个案授权与审批后播放片段 | F3-11、F4-05 | `self` / `org` |
| POST | `/counselor/orders/{id}/follow-ups` | 结案回访 | F4-07 | `self` |
| POST | `/counselor/orders/{id}/medical-referrals` | 转介医疗 | F4-08 | `self` |
| GET | `/counselor/supervisions` | 督导预约与记录 | F4-06 | `self` |
| POST | `/counselor/supervisions` | 申请督导 | F4-06 | `self` |
| GET | `/counselor/complaints` | 相关投诉 | F4-07 | `org` / `self` |
| POST | `/counselor/complaints/{id}/responses` | 投诉答复 | F4-07 | `org` |

### 3.8 S6 运营后台

| 方法 | 路径 | 说明 | 功能 | 数据范围 |
|---|---|---|---|---|
| GET | `/ops/tenants` | 租户列表与状态 | F7-04 | `platform` |
| POST | `/ops/tenants` | 开通区县、学校或机构租户 | F7-04 | `platform` |
| GET | `/ops/tenants/{id}` | 租户详情与配额 | F7-04 | `platform` |
| PATCH | `/ops/tenants/{id}` | 修改租户配置与品牌 | F7-04 | `platform` |
| POST | `/ops/tenants/{id}/suspensions` | 暂停租户 | F7-04 | `platform` |
| POST | `/ops/tenants/{id}/sync-jobs` | 触发组织架构同步 | F7-04 | `platform` |
| PATCH | `/ops/tenants/{id}/ai-policy` | 配置能力键、线路与配额 | F7-07 | `platform` |
| GET | `/ops/contents` | 内容库列表 | F6-01 | `platform` |
| POST | `/ops/contents` | 新建内容 | F6-01 | `platform` |
| PATCH | `/ops/contents/{id}` | 编辑草稿 | F6-01、F6-02 | `platform` |
| POST | `/ops/contents/{id}/assets` | 创建资产并获取预签名上传地址 | F6-01 | `platform` |
| GET | `/ops/content-assets/{assetId}` | 资产详情与转码状态 | F6-01 | `platform` |
| POST | `/ops/content-assets/{assetId}/transcodings` | 触发或重试对象存储自适应转码 | F6-01 | `platform` |
| POST | `/ops/contents/{id}/reviews` | 提交审核或审核结论 | F6-03 | `platform` |
| POST | `/ops/contents/{id}/publishes` | 发布并冻结版本 | F6-02、F6-03 | `platform` |
| POST | `/ops/contents/{id}/offlines` | 紧急下线 | F6-03 | `platform` |
| GET | `/ops/content-releases` | 版本与回滚记录 | F6-02 | `platform` |
| GET | `/ops/instruments` | 量表目录列表与状态 | F1-10 | `platform` |
| POST | `/ops/instruments` | 新建量表、维度与题目结构 | F1-10 | `platform` |
| PATCH | `/ops/instruments/{id}` | 编辑量表、常模与计分规则 | F1-10 | `platform` |
| GET | `/ops/resources` | 资源地图条目 | F6-05 | `platform` |
| POST | `/ops/resources` | 新增医院、机构或热线 | F6-05 | `platform` |
| PATCH | `/ops/resources/{id}` | 更新值班电话与绿色通道 | F6-05 | `platform` |
| GET | `/ops/ai/capabilities` | 能力键与发布状态 | F7-07 | `platform` |
| GET | `/ops/ai/capabilities/{key}/releases` | 能力发布历史 | F7-07 | `platform` |
| POST | `/ops/ai/releases` | 创建发布物 | F7-07 | `platform` |
| POST | `/ops/ai/releases/{id}/canaries` | 灰度放量 | F7-07 | `platform` |
| POST | `/ops/ai/releases/{id}/rollbacks` | 回滚 | F7-07 | `platform` |
| GET | `/ops/ai/usage` | 调用量、token、成本与失败率 | F7-07 | `platform` |
| GET | `/ops/ai/channels` | L1 渠道路由与健康度 | F7-07 | `platform` |
| GET | `/ops/duty/alerts` | 值守队列（红色优先） | F2-06 | `platform` |
| POST | `/ops/duty/alerts/{id}/acknowledgements` | 值班确认 | F2-06 | `platform` |
| POST | `/ops/duty/alerts/{id}/escalations` | 人工升级 | F2-06 | `platform` |
| GET | `/ops/duty/rosters` | 值守排班 | F2-06 | `platform` |
| PUT | `/ops/duty/rosters` | 覆盖式更新排班 | F2-06 | `platform` |
| GET | `/ops/provider-orgs` | 入驻机构与资质 | F7-05 | `platform` |
| POST | `/ops/provider-orgs/{id}/reviews` | 机构资质审核 | F7-05 | `platform` |
| GET | `/ops/counselors` | 咨询师与资质状态 | F7-05 | `platform` |
| POST | `/ops/counselors/{id}/reviews` | 咨询师资质复核 | F7-05 | `platform` |
| GET | `/ops/quality/queues` | 质控队列（超时、投诉、爽约） | F7-06 | `platform` |
| POST | `/ops/quality/reviews` | 质控抽查结论 | F7-06 | `platform` |
| GET | `/ops/session-clips/{id}` | 片段元数据、留存与访问审计 | F3-11、F8-05 | `platform` |
| POST | `/ops/session-clips/{id}/deletions` | 审批后提前删除片段 | F3-11、F8-05 | `platform` |
| GET | `/ops/complaints` | 投诉列表 | F7-06 | `platform` |
| GET | `/ops/exports` | 平台导出审批列表 | F8-06 | `platform` |
| POST | `/ops/exports/{id}/approvals` | 审批导出 | F8-06 | `platform` |
| GET | `/ops/audit-logs` | 全平台审计检索 | F8-05 | `platform` |
| GET | `/ops/audit-logs/{id}` | 审计详情与前后摘要 | F8-05 | `platform` |
| GET | `/ops/metrics/overview` | 租户、活跃、AI、履约总览 | F7-07、F8-07 | `platform` |
| GET | `/ops/notification-templates` | 通知模板 | F8-04 | `platform` |
| POST | `/ops/notification-templates` | 新建模板 | F8-04 | `platform` |
| PATCH | `/ops/notification-templates/{id}` | 修改模板与通道 | F8-04 | `platform` |

---

## 4. 核心接口契约

### 4.1 班级码零注册登录（S1）

`POST /api/v1/auth/class-code/sessions`

```json
{
  "school_code": "3301060001",
  "class_code": "7-3-2026",
  "student_name": "林小满",
  "device_fingerprint": "d3f1c0a9e2",
  "task_id": "0193f1a0-8a2b-7d31-b6f4-1d9c2e7a4b55"
}
```

```json
{
  "code": "OK",
  "message": "success",
  "data": {
    "session_token": "eyJhbGciOi...",
    "expires_at": "2026-12-18T12:00:00+08:00",
    "student": {
      "id": "0193f2...",
      "display_name": "林小满",
      "class_name": "七年三班"
    },
    "task": {
      "id": "0193f1a0-8a2b-7d31-b6f4-1d9c2e7a4b55",
      "status": "in_progress",
      "deadline": "2026-12-20T18:00:00+08:00"
    }
  }
}
```

**规则**

- 班级码由心理老师创建任务时生成，绑定学校、班级与任务，默认 7 天有效。
- 同名同班冲突时返回 `409 IDENTITY_AMBIGUOUS`，提示联系班主任核对名册，不自动猜测。
- 会话有效期 2 小时；提交后可换取 30 天只读会话查看结果。
- 会话仅允许 `self` 范围，不能访问班级或他人数据。
- 设备指纹用于防代答与异常检测，不作为唯一身份凭据。

### 4.2 测评作答、提交与计分

**批量保存**

`PATCH /api/v1/student/assessment-sessions/{sessionId}/answers`

```json
{
  "answers": [
    {"item_id": "0193e1...", "value": 3},
    {"item_id": "0193e2...", "value": [1, 2]}
  ],
  "client_seq": 12
}
```

**提交**

`POST /api/v1/student/assessment-sessions/{sessionId}/submissions`

```json
{
  "submitted_at": "2026-12-18T10:21:33+08:00",
  "duration_seconds": 642,
  "client_seq": 13
}
```

```json
{
  "code": "OK",
  "message": "accepted",
  "data": {
    "session_id": "0193f4...",
    "status": "scored",
    "result_id": "0193f5...",
    "result_url": "/api/v1/student/assessment-sessions/0193f4.../result",
    "estimated_ready_at": "2026-12-18T10:21:33+08:00",
    "total_score": 24,
    "risk_level": "red",
    "alert_id": "0193f6...",
    "alert_level": "red"
  }
}
```

**规则**

- 作答保存为幂等覆盖，按 `item_id` 更新，不依赖提交顺序。
- 提交后会话锁定，重复提交返回首次结果；答案变更只能通过补测任务完成。
- 计分在同一次租户事务内同步执行，提交响应即返回 `scored`；结果写入 `assessment_result` 后不可修改。
- 提交事务同时更新 `student_profile`、生成橙色/红色预警并写入 outbox，保证结果与预警一致。
- 效度标记（乱答、极速、规律作答）随结果返回，仅教师端可见原始标记。
- 结果接口返回分角色文案，不含诊断结论。

### 4.3 AI 对话流式接口（S1）

`POST /api/v1/student/ai/conversations/{id}/messages`

请求头：`Accept: text/event-stream`、`Idempotency-Key: <uuid>`

```json
{
  "content": "最近总是睡不着，考试也集中不了注意力",
  "input_type": "text",
  "client_message_id": "c-0193f5"
}
```

响应事件序列：

```text
event: meta
data: {"conversation_id":"0193f4...","message_id":"0193f6...","capability":"dialog.companion","release":"2026.12.1","lane":"standard"}

event: delta
data: {"seq":1,"text":"听起来这段时间"}

event: risk
data: {"level":"yellow","signals":["sleep_problem"],"action":"continue"}

event: done
data: {"message_id":"0193f6...","finish_reason":"stop","usage":{"tokens_in":412,"tokens_out":186}}
```

**规则**

- 会话创建时冻结 `capability` 发布版本，后续轮次不得切换版本。
- 风险命中 `orange` 及以上时追加 `risk` 事件并调用 `handoffs` 生成预警；`red` 立即中断生成并返回求助指引。
- 心跳每 15 秒发送 `: ping`；中断后客户端可用同 `client_message_id` 重试，服务端返回已生成内容。
- 对话内容加密落库，L1 网关只记录摘要、token、耗时与状态码。
- 单条输入上限 4,000 字；语音先转写，转写文本随消息保存。

### 4.4 一键求助（S1）

`POST /api/v1/student/help-requests`

```json
{
  "source": "panic_button",
  "scene": "self_harm",
  "message": "我现在很难受，不想回宿舍",
  "contact_preference": "call",
  "location_hint": "教学楼 A 座三层",
  "anonymous": false
}
```

```json
{
  "code": "OK",
  "message": "accepted",
  "data": {
    "help_request_id": "0193f7...",
    "alert_id": "0193f8...",
    "level": "red",
    "status": "pending_review",
    "sla_due_at": "2026-12-18T10:26:00+08:00",
    "next_step": "值班老师将在 5 分钟内联系你",
    "hotline": "12356"
  }
}
```

**规则**

- 求助优先于任何业务校验：未登录也可提交，生成匿名预警并进入值守队列。
- 幂等键 10 分钟内有效，避免重复点击产生多条预警。
- 返回内容只包含求助人可理解的进度，不返回内部规则、处置人或他人信息。
- 紧急程度由 `scene` 与文本风险共同判定，最低为 `orange`。

### 4.5 预警复核与个案流转（S3）

**复核**

`POST /api/v1/staff/alerts/{id}/reviews`

请求头：`If-Match: "3"`、`Idempotency-Key: <uuid>`

```json
{
  "decision": "confirm",
  "disposition": "refer_org",
  "reason": "近两周连续缺勤，自述有自伤念头",
  "evidence_refs": ["case_action:0193e9..."],
  "assignee_id": "0193ea..."
}
```

**流转**

`POST /api/v1/staff/cases/{id}/transitions`

```json
{
  "action": "refer_org",
  "to_status": "referred_org",
  "reason": "校内资源不足，转介区心理中心",
  "referral": {
    "target_type": "org",
    "org_id": "0193eb...",
    "urgency": "high",
    "consent_id": "0193ec..."
  }
}
```

响应返回新状态、版本号与下一步可用动作：

```json
{
  "code": "OK",
  "message": "success",
  "data": {
    "case_id": "0193ed...",
    "status": "referred_org",
    "version": 5,
    "allowed_actions": ["start_serving", "close", "reopen"],
    "referral_id": "0193ee..."
  }
}
```

**规则**

- 复核必须携带 `If-Match`，版本冲突时返回当前状态与 `ETag`。
- `confirm` 必须同时给出 `disposition`，服务端在同一事务内创建个案。
- `refer_medical` 需要监护人授权或危机破例审批；缺失返回 `CONSENT_MISSING`。
- 每次流转写入 `case_action` 与 `audit_log`，不可修改或删除。
- 红色预警超时未复核由值守服务自动升级，人工不能跳过复核直接结案。

### 4.6 转介派单与接单（S3 → S5）

`POST /api/v1/staff/cases/{caseId}/referrals` 创建转介后，平台生成 `service_order` 并进入派单队列。

`POST /api/v1/counselor/orders/{orderId}/acceptances`

```json
{
  "availability_id": "0193ef...",
  "first_appointment_at": "2026-12-19T15:00:00+08:00",
  "mode": "video",
  "note": "可安排首次访谈"
}
```

```json
{
  "code": "OK",
  "message": "success",
  "data": {
    "order_id": "0193f0...",
    "status": "pending_first_visit",
    "counselor_id": "0193f1...",
    "appointment": {
      "id": "0193f2...",
      "scheduled_at": "2026-12-19T15:00:00+08:00",
      "duration_minutes": 50,
      "mode": "video"
    }
  }
}
```

**规则**

- 订单只暴露学生必要信息（年龄段、问题类型、风险等级、禁忌事项），不返回测评明细。
- 接单即锁定咨询师时段；并发接单以 `ETag` 冲突返回 `ORDER_ALREADY_TAKEN`。
- 首访 7 日内未完成进入质控队列；爽约自动回到 `pending_dispatch` 并记录原因。
- 订单与咨询记录分离授权，机构管理员可见履约状态，不可见咨询内容。

### 4.7 咨询记录写入（S5，L4）

`POST /api/v1/counselor/sessions/{sessionId}/notes`

```json
{
  "note_type": "soap",
  "content": {
    "subjective": "……",
    "objective": "……",
    "assessment": "……",
    "plan": "……"
  },
  "risk": {
    "level": "orange",
    "signals": ["self_harm_ideation"],
    "action": "safety_plan"
  },
  "attachments": ["asset:0193f3..."]
}
```

服务端处理：

1. 校验咨询师为该订单当前承接人且会话处于 `in_progress`。
2. 生成数据密钥 `dek_id`，以 AES-256-GCM 加密 `content` 与 `risk` 明细。
3. 仅保存密文、`dek_id`、`key_version`、内容摘要与结构化风险等级。
4. 同步写入 `service_metering`（时长、方式）与 `audit_log`（谁、何时、何会话）。
5. 风险等级为 `red` 时触发预警，不等待记录提交完成。

**读取约束**：咨询记录默认仅本人可见；督导需被督导人授权；合规调阅需 `X-Approval-Id`，单次有效并留痕。

### 4.8 区县解密导出（S4b）

`POST /api/v1/district/exports`

```json
{
  "resource": "assessment_result",
  "filters": {
    "school_ids": ["0193a1..."],
    "period": {"from": "2026-09-01", "to": "2026-12-31"},
    "risk_levels": ["orange", "red"]
  },
  "format": "csv",
  "purpose": "区县年度心理健康工作报告",
  "recipient": "区教育局德育科",
  "encryption": "district_envelope"
}
```

**流程**

1. 平台按 `tenant_id` 与区县授权范围生成脱敏数据集。
2. 使用区县公钥重新封装数据密钥，输出加密包与校验清单。
3. 生成审批单，区县管理员与平台合规双签后任务执行。
4. 文件带水印、有效期 7 天、下载次数限制，过期自动删除。
5. 导出动作、字段清单、审批人与接收人写入 `audit_log`。

**约束**：平台不持有区县私钥；导出包只能由区县节点解密；跨区县数据一律拒绝。

### 4.9 视频咨询与多模态信号（S1）

**实现状态**：S1 切片已实现会话创建、列表、详情、信号上报、结束与摘要 6 个操作，以及片段上传签发与完成登记 2 个操作；S3/S5 已实现校内会话列表、校内信号复核与个案授权信号复核 3 个操作，均要求 `X-Access-Reason` 并写 `audit_log`。对象存储回调已接入上传确认与扫描结果推进，到期清理 worker 与片段播放审批已落地，`multimodal.session.analyze` 能力发布物与 worker 分析已接入。当前摘要仅做规则聚合，不产生诊断或人格标签。

`POST /api/v1/student/ai/video-sessions`

```json
{
  "conversation_id": "0193f4...",
  "capture_mode": "on_device",
  "consent_id": "0193f7...",
  "client": {
    "platform": "ios",
    "app_version": "1.0.0",
    "device_class": "mid"
  }
}
```

```json
{
  "code": "OK",
  "message": "success",
  "data": {
    "video_session_id": "0193f8...",
    "render_mode": "client_avatar",
    "status": "active",
    "avatar": {"model": "live2d-v2", "voice": "female_teen_01"},
    "capture": {
      "mode": "on_device",
      "fps": 10,
      "upload_interval_sec": 15,
      "raw_upload": false
    },
    "ice": null
  }
}
```

**信号上报**

`POST /api/v1/student/ai/video-sessions/{id}/signals`

```json
{
  "batch_id": "b-0193f9",
  "signals": [
    {
      "channel": "face",
      "feature": "expression_valence",
      "window_start": "2026-12-19T10:01:00+08:00",
      "window_end": "2026-12-19T10:01:15+08:00",
      "value": 0.12,
      "confidence": 0.81,
      "quality": 0.93
    },
    {
      "channel": "behavior",
      "feature": "response_latency_ms",
      "window_start": "2026-12-19T10:01:00+08:00",
      "window_end": "2026-12-19T10:01:15+08:00",
      "value": 4200,
      "confidence": 1.0,
      "quality": 1.0
    },
    {
      "channel": "behavior",
      "feature": "answer_revision_count",
      "window_start": "2026-12-19T10:01:00+08:00",
      "window_end": "2026-12-19T10:01:15+08:00",
      "value": 2,
      "confidence": 1.0,
      "quality": 1.0
    }
  ],
  "client_model": {"name": "face-landmark", "version": "2026.11"}
}
```

**片段上传**

`POST /api/v1/student/ai/video-sessions/{id}/clips`

```json
{
  "consent_id": "0193fa...",
  "purpose": "risk_review",
  "duration_seconds": 20,
  "content_type": "video/mp4"
}
```

返回 `clip_id`、预签名上传地址、`upload_expires_at`、`retention_until` 与 `upload_headers`；片段先落 `pending`。

`POST /api/v1/student/ai/video-sessions/{id}/clips/{clipId}/completion`

```json
{"byte_size": 5242880, "sha256": "9f86d0...64 位十六进制..."}
```

客户端上传完成后登记对象大小与摘要，片段由 `pending` 推进到 `uploaded`，事务内写入 `video.clip.uploaded` 事件供扫描与复核队列消费。`byte_size` 限制 1 字节至 256 MiB。上传地址过期返回 `VIDEO_CLIP_UPLOAD_EXPIRED`；重复登记相同元数据幂等返回 200，元数据不一致返回 `VIDEO_CLIP_STATE_CONFLICT`。对象是否存在由对象存储回调与扫描任务校验，扫描完成后推进到 `scanned`。

`POST /callbacks/v1/object-storage/video-clips`（`X-Signature: t=<unix>,v1=<hex>`）

```json
{"tenant_id": "2222...", "event": "upload.completed", "clip_id": "0193fa...", "object_key": "video/...", "byte_size": 5242880, "sha256": "9f86d0..."}
```

对象存储网关回调校验签名与 5 分钟时间窗后：`upload.completed` 确认对象键与完整性摘要，片段由 `pending` 推进到 `uploaded`（客户端已登记时幂等）；`scan.completed` 携带 `scan_result`，`clean` 推进到 `scanned`，`infected` 推进到 `blocked` 并写 `audit_log` 与 `video.clip.scanned` 事件。对象键不一致返回 `VIDEO_CLIP_OBJECT_MISMATCH`，未上传即扫描返回 `VIDEO_CLIP_NOT_UPLOADED`，隔离后不可回退为通过。

**结束与摘要**

- `POST /student/ai/video-sessions/{id}/closures` 结束会话，返回时长、信号覆盖率、采集质量与 `analysis_status`；结束时置 `pending`，由 worker 在能力开启后推进为 `processing → ready`。
- `GET /student/ai/video-sessions/{id}/summary` 返回学生版摘要：会话时长、参与度区间与规则观察，不出现诊断、人格标签或危机结论；分析完成后附带 `analysis` 对象（`model`、`model_version`、`confidence`、`labels`、`observations`、`disclaimer`、`completed_at`）。
- `multimodal.session.analyze` 仅在租户 `tenant_ai_policy.enabled` 且存在 `active` 发布物时执行，按 `canary_percent` 灰度；分析结果落 `video_session.analysis_*` 并写 `video.session.analyzed` 审计，当前实现为规则引擎（`noopsy-rules`），后续替换为网关模型版本。
- S3/S5 读取聚合信号必须命中学生授权与个案/班级数据范围，并携带 `X-Access-Reason`；原始片段播放需 `X-Approval-Id`（`type=video_clip`、`subject` 指向该片段、24 小时内批准），每次播放签发短时 `GET` 地址并分别写 `video.clip.playback` 与 `approval.used` 审计；仅 `scanned` 片段可播放，`blocked`、未扫描或已过期片段拒绝。
- S3/S5 只允许读取已结束会话；活跃会话返回 `VIDEO_SESSION_ACTIVE`，防止实时监控。读取动作写 `video.sessions.read` / `video.signals.read` 审计。

**规则**

- 创建会话时校验 `video_capture` 授权；未授权返回 `VIDEO_CONSENT_MISSING`，但允许以 `capture_mode = "off"` 继续语音/文本会话。
- 租户级开关 `tenant.settings.video.enabled` 默认关闭：关闭时创建会话、上报信号、申请片段上传与 S3/S5 读取均返回 `VIDEO_DISABLED`；结束会话、摘要、完成登记、存储回调与到期清理不受影响，便于停用时安全收尾。
- AI 虚拟人由端侧渲染，接口不返回 WebRTC/SFU 地址；`ice` 恒为 `null`，避免客户端误判为服务端视频流。
- 信号接口只接受白名单特征码，单批 ≤30 条，禁止上传 base64 图片、视频帧或关键点序列；命中原始帧返回 `VIDEO_SIGNAL_INVALID`。
- 同一 `(session, channel, feature, window_start)` 重复上报幂等；会话结束后拒绝新信号，客户端须在会话活跃期内完成重试与末批上报。
- `video_recording` 授权与 `video_capture` 分离；片段仅限 `risk_review`、`quality_review`、`student_review`，时长 5–60 秒，默认 7 天、最长 30 天自动删除。
- 视频信号是弱信号：不得单独触发红色预警；风险流水线可将其作为上下文特征，但最终等级仍需文本/语音证据与人工复核。
- 撤回授权后服务端立即拒绝新信号与片段上传，并下发 `consent.revoked` 清理任务；客户端须在 5 秒内停止采集。

**真人视频咨询（S5）**

`POST /api/v1/counselor/appointments/{id}/rtc-sessions` 返回第三方 RTC 的 `room_id`、短时 `token`、`expires_at` 与线路；平台不转发媒体流，默认不录制。需要录制时，必须取得咨询双方与未成年人监护人同意，并单独创建 `session_clip`。

---

## 5. 状态机与迁移

### 5.1 预警状态

| 当前状态 | 动作 | 目标状态 | 允许角色 | 条件 |
|---|---|---|---|---|
| `pending_review` | `exclude` | `excluded` | 心理老师、校领导 | 填写排除依据 |
| `pending_review` | `confirm` | `confirmed` | 心理老师、校领导 | 给出分流方向并创建个案 |
| `pending_review` | `escalate` | `escalated` | 系统、值班坐席 | 超时或人工升级 |
| `escalated` | `take_over` | `pending_review` | 值班坐席、心理老师 | 指定接管人 |
| `confirmed` | `close` | `closed` | 心理老师 | 个案已结案 |
| `excluded` | `reopen` | `pending_review` | 校领导、平台合规 | 新证据，需说明 |

### 5.2 个案状态

| 当前状态 | 动作 | 目标状态 | 说明 |
|---|---|---|---|
| `self_help` | `submit_retest` | `retest` | 4 周自助干预后复测 |
| `self_help` | `refer_org` | `referred_org` | 升级为机构服务 |
| `retest` | `refer_org` | `referred_org` | 无改善 |
| `retest` | `close` | `closed` | 指标改善并完成评估 |
| `referred_org` | `start_serving` | `serving` | 咨询师接案并完成首访 |
| `referred_medical` | `start_serving` | `serving` | 医疗处置后回到平台随访 |
| `serving` | `start_follow_up` | `follow_up` | 咨询结束，进入回访 |
| `serving` | `refer_medical` | `referred_medical` | 超出服务范围 |
| `follow_up` | `close` | `closed` | 回访完成 |
| `closed` | `reopen` | `serving` | 新风险或复发，需审批 |

### 5.3 咨询订单状态

| 当前状态 | 动作 | 目标状态 | 说明 |
|---|---|---|---|
| `pending_dispatch` | `dispatch` | `dispatched` | 平台或智能分类派单 |
| `dispatched` | `accept` | `pending_first_visit` | 咨询师接单 |
| `dispatched` | `decline` | `pending_dispatch` | 拒单并记录原因 |
| `pending_first_visit` | `complete_first_visit` | `in_service` | 首访完成 |
| `pending_first_visit` | `mark_no_show` | `no_show` | 未到访 |
| `no_show` | `redispatch` | `pending_dispatch` | 重新匹配 |
| `in_service` | `close` | `closed` | 目标达成或终止 |
| `in_service` | `refer_medical` | `referred_medical` | 转介医疗 |
| `closed` | `follow_up` | `follow_up` | 3 日内回访 |
| `follow_up` | `archive` | `archived` | 回访完成归档 |

### 5.4 授权与内容状态

| 对象 | 状态流转 |
|---|---|
| 监护人授权 | `pending → signed → revoked`；`pending → expired` |
| 内容 | `draft → reviewing → approved → published → offline`；审核拒绝回 `draft` |
| 内容版本 | `frozen → published → deprecated`；发布后不可修改，只能新版本 |
| 导出任务 | `queued → running → succeeded → expired`；失败为 `failed` |
| 模型发布 | `draft → evaluating → canary → active → deprecated`；异常可 `rolled_back` |
| 视频会话 | `active → ended`；异常为 `failed`，结束后不可重开 |
| 视频片段 | `pending → uploaded → scanned → deleted`，扫描命中为 `blocked`；上传地址过期不可再登记，到期任务直接置 `deleted` 并删除对象 |

---

## 6. 领域事件与集成回调

### 6.1 领域事件

事务内写入 `outbox`，由投递器推送至 NATS，消费者幂等处理。事件不可变，按 `event_id` 去重。

| 事件 | 触发 | 主要载荷 | 消费方 |
|---|---|---|---|
| `alert.created` | 规则命中、求助、上报 | `alert_id`、`student_id`、`level`、`source` | 值守、通知、S3 |
| `alert.escalated` | 超时或人工升级 | `alert_id`、`from`、`to`、`sla_due_at` | 值守、S4a、S6 |
| `case.transitioned` | 个案状态变化 | `case_id`、`action`、`from`、`to` | 通知、报表、审计 |
| `order.dispatched` | 生成派单 | `order_id`、`org_id`、`risk_level` | S5、机构 |
| `order.accepted` | 咨询师接单 | `order_id`、`counselor_id`、`appointment_at` | S3、S4a、家长 |
| `session.closed` | 咨询结束 | `session_id`、`order_id`、`minutes` | 计量、回访、质控 |
| `consent.revoked` | 授权撤回 | `consent_id`、`student_id`、`scope` | 权限、内容、导出、片段清理 |
| `content.published` | 内容发布 | `content_id`、`release_id`、`age_range` | 检索、S1/S2 |
| `content.asset_ready` | 对象存储转码完成 | `asset_id`、`content_id`、`manifest_key`、`duration_seconds` | 内容、检索、S1/S2 |
| `video.session.closed` | 视频会话结束 | `video_session_id`、`student_id`、`duration_seconds`、`signal_coverage` | 多模态摘要、审计 |
| `video.clip.uploaded` | 授权片段上传完成 | `clip_id`、`video_session_id`、`purpose`、`retention_until` | 安全扫描、复核队列 |
| `video.clip.scanned` | 片段扫描完成 | `clip_id`、`video_session_id`、`result`、`scanned_at` | 复核队列、审计、隔离处置 |
| `export.requested` | 导出审批通过 | `export_id`、`resource`、`recipient` | 导出 worker、审计 |
| `integration.sync_failed` | 同步失败 | `integration_id`、`error_code`、`cursor` | 运维告警 |

### 6.2 开放接口与回调

| 方法 | 路径 | 用途 | 认证 |
|---|---|---|---|
| POST | `/open/v1/organizations/sync` | 教育云推送组织与学籍 | mTLS + API Key |
| POST | `/open/v1/referrals` | 医院或机构接收转介 | mTLS + API Key |
| POST | `/open/v1/referrals/{id}/feedbacks` | 就诊与服务反馈 | mTLS + API Key |
| POST | `/open/v1/events` | 监管平台事件上报 | 签名 + IP 白名单 |
| POST | `/callbacks/v1/sms` | 短信送达回执 | HMAC-SHA256 |
| POST | `/callbacks/v1/wechat` | 微信事件与授权回调 | 微信签名校验 |
| POST | `/callbacks/v1/object-storage/transcode` | 对象存储自适应转码完成回调 | HMAC-SHA256 |
| POST | `/callbacks/v1/object-storage/video-clips` | 片段上传完成与扫描结果回调 | HMAC-SHA256 |

回调签名：`X-Signature: t=<unix>,v1=<hex>`，签名内容为 `t + "." + raw_body`；时间偏差 >5 分钟拒绝，重放窗口 10 分钟。

---

## 7. 错误码

| 错误码 | HTTP | 含义 | 客户端处理 |
|---|---|---|---|
| `OK` | 200/201/202 | 成功 | 正常处理 |
| `BAD_REQUEST` | 400 | 请求格式错误 | 修正请求 |
| `VALIDATION_FAILED` | 422 | 字段校验失败 | 展示 `data.errors` |
| `PAYLOAD_TOO_LARGE` | 413 | 超出大小限制 | 压缩或拆分 |
| `UNSUPPORTED_MEDIA_TYPE` | 415 | 不支持的内容类型 | 修正 `Content-Type` |
| `UNAUTHENTICATED` | 401 | 未登录或会话失效 | 重新登录 |
| `AUTH_CODE_INVALID` | 401 | 验证码错误 | 重新输入 |
| `AUTH_CODE_EXPIRED` | 401 | 验证码过期 | 重新获取 |
| `AUTH_MFA_REQUIRED` | 401 | 需要二次验证 | 完成 MFA |
| `AUTH_ACCOUNT_LOCKED` | 403 | 账号锁定 | 联系管理员 |
| `AUTH_TERMINAL_MISMATCH` | 403 | 令牌与终端不符 | 使用正确终端 |
| `AUTH_SESSION_EXPIRED` | 401 | 会话空闲超时 | 重新登录 |
| `FORBIDDEN` | 403 | 无功能权限 | 申请授权 |
| `DATA_SCOPE_DENIED` | 403 | 超出数据范围 | 切换角色或缩小范围 |
| `APPROVAL_REQUIRED` | 403 | 缺少审批或破例授权 | 发起审批 |
| `APPROVAL_INVALID` | 403 | 审批单不存在或未覆盖资源 | 重新发起审批 |
| `APPROVAL_NOT_APPROVED` | 403 | 审批未通过 | 等待审批结果 |
| `APPROVAL_EXPIRED` | 403 | 审批超过有效期 | 重新发起审批 |
| `BREAK_GLASS_REQUIRED` | 403 | 需危机破例 | 走双人复核 |
| `NOT_FOUND` | 404 | 资源不存在或无权可见 | 返回列表 |
| `GONE` | 410 | 资源已删除或过期 | 刷新 |
| `CONFLICT_VERSION` | 409 | 版本冲突 | 拉取最新后重试 |
| `IDEMPOTENCY_KEY_REUSED` | 409 | 幂等键复用于不同请求 | 更换幂等键 |
| `DUPLICATE_REQUEST` | 409 | 重复提交 | 读取首次结果 |
| `STATE_TRANSITION_INVALID` | 409 | 状态机不允许 | 按 `allowed_actions` 操作 |
| `ORDER_ALREADY_TAKEN` | 409 | 订单已被接单 | 刷新列表 |
| `ASSESSMENT_ALREADY_SUBMITTED` | 409 | 测评已提交 | 查看结果 |
| `IDENTITY_AMBIGUOUS` | 409 | 同名同班无法唯一匹配 | 联系班主任核对 |
| `CONSENT_MISSING` | 403 | 缺少监护人授权 | 完成授权 |
| `GUARDIAN_NOT_VERIFIED` | 403 | 亲子关系未确认 | 等待学生或班主任确认 |
| `VIDEO_CONSENT_MISSING` | 403 | 缺少视频采集或录制授权 | 关闭摄像头或完成单独授权 |
| `VIDEO_SESSION_CLOSED` | 409 | 视频会话已结束 | 新建会话 |
| `VIDEO_SIGNAL_INVALID` | 422 | 特征码不在白名单或包含原始帧 | 仅上报派生特征 |
| `TASK_CLOSED` | 409 | 任务已结束 | 查看历史结果 |
| `RATE_LIMITED` | 429 | 触发限流 | 按 `Retry-After` 重试 |
| `QUOTA_EXCEEDED` | 429 | 租户 AI 配额用尽 | 降级或等待重置 |
| `AI_UPSTREAM_UNAVAILABLE` | 503 | 模型线路不可用 | 稍后重试或转人工 |
| `AI_TIMEOUT` | 504 | 模型超时 | 重试或转人工 |
| `AI_CONTENT_BLOCKED` | 422 | 内容安全拦截 | 修改输入 |
| `RTC_UNAVAILABLE` | 503 | 第三方 RTC 不可用 | 降级为语音或电话 |
| `INTEGRATION_FAILED` | 502 | 外部系统失败 | 查看同步任务 |
| `EXPORT_NOT_READY` | 409 | 导出未完成 | 轮询任务 |
| `EXPORT_EXPIRED` | 410 | 下载已过期 | 重新申请 |
| `INTERNAL` | 500 | 服务内部错误 | 携带 `trace_id` 反馈 |

---

## 8. 非功能约束

| 指标 | 要求 | 说明 |
|---|---|---|
| 普通接口延迟 | p95 ≤300 ms | 不含 AI 生成与导出 |
| AI 首字延迟 | p95 ≤2 s | 超过 3 s 返回 `AI_TIMEOUT` |
| TTS 首包延迟 | p95 ≤1.5 s | 数字人语音播放 |
| ASR 转写延迟 | p95 ≤2 s | 单条语音 ≤60 s |
| 视频起播延迟 | p95 ≤2 s | CDN + HLS |
| 数字人渲染帧率 | 中端手机 ≥30 fps | 客户端渲染 |
| 端侧特征提取 | ≥10 fps | 中端安卓机，人脸可见 |
| 视频会话首帧 | ≤1.5 s（热启动） | 从进入视频咨询到虚拟人可交互；冷启动 ≤3 s |
| 信号上报间隔 | 10–30 s/批 | 单批 ≤30 条，仅派生特征 |
| 预警生成 | ≤10 s | 从输入到 `alert.created` |
| 红色预警触达 | ≤5 min | 值班确认时间，双通道通知 |
| 单区县并发 | ≥5,000 在线 | 水平扩展无状态 API |
| 请求体上限 | JSON 1 MB；文件走直传 | 语音单文件 ≤20 MB；视频分片直传，上限按租户配置 |
| 幂等保留 | 24 小时 | Redis + 数据库唯一键双保险 |
| 审计写入 | 同步落库 | 关键操作与业务事务同提交 |
| 兼容策略 | 新增字段不破坏旧客户端 | 删除字段先标记 deprecated 两个版本 |

---

## 9. 资源与数据表映射

| 资源 | 主要表 | 说明 |
|---|---|---|
| 会话与身份 | `user_account`、`user_identity`、`user_role` | 角色切换读 `user_role` |
| 组织与学籍 | `tenant`、`org_unit`、`student`、`staff_profile` | 组织树按租户隔离 |
| 授权关系 | `student_consent`、`guardian_binding` | 视频采集与录制分别授权，撤回即时生效 |
| 测评 | `instrument`、`assessment_task`、`assessment_session`、`assessment_answer`、`assessment_result` | 量表目录、答案与结果分离 |
| 报告 | `report` | 按受众生成，不覆盖历史版本 |
| 预警与个案 | `alert`、`alert_event`、`case_file`、`case_action` | 事件与处置只追加 |
| 转介与履约 | `case_referral`、`service_order`、`appointment`、`service_session` | 订单与咨询记录分权 |
| 咨询记录 | `session_note` | L4 密文，独立审批 |
| 内容 | `content`、`content_release`、`content_review`、`content_asset` | 发布冻结版本、视频资产与转码状态 |
| 通知与消息 | `notification`、`notification_delivery`、`message` | 回执可追踪 |
| AI | `ai_conversation`、`ai_message`、`ai_release`、`ai_usage_daily` | 发布冻结与用量计量 |
| 视频咨询 | `video_session`、`multimodal_signal`、`session_clip` | 端侧信号入库、片段短期留存、原始视频不入业务库 |
| 报表与审计 | `metric_snapshot`、`report_export`、`audit_log` | 导出审批与留痕 |
| 求助与信箱 | `help_request`、`anonymous_letter`、`letter_reply` | 求助进度、信箱回信与破例 |
| 教师上报 | `teacher_report`、`alert` | 上报、复核与转预警 |
| 自助练习 | `course_enrollment`、`program_checkin`、`mood_entry` | 打卡、日记与完成率 |
| 网关与同步 | `tenant_key`、`import_job`、`integration_sync_log` | 密钥轮换与名册导入 |
| 区域治理 | `submission`、`district_supervision`、`policy_task` | 上报、督办与专项任务 |
| 质控 | `quality_review`、`complaint`、`service_order` | SLA 与抽查结论 |

详细字段、索引、分区与 RLS 策略见 `database-design.md`。
