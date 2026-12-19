# Noopsy 可演示测试版开发计划

> 版本：v0.9（W3 四端已发布）　|　日期：2026-12-19　|　状态：W1/W2 完成 / W3 四端已发布测试环境
> 目标：把 `https://noopsy-dev.fornai.im/student/` 等 7 个静态原型路径，切换为可点击、可讲通、可重置的测试版本
> 关联：`deployment.md`（发布）、`../engineering/project-structure.md`（目录与阶段）、`../engineering/backend-bootstrap.md`（已实现 API）、`../product/functional-spec.md`（功能边界）、`video-readiness.md`（视频闸门）

**已确认决策（2026-12-19）**

1. 按 **4 周完整版**推进，不再保留 8 天最小版分支。
2. 首发范围为 **Portal + S1 + S3 + S4a**；W2 末先发布四端预览，W3 补齐其余四端。
3. 未实现接口统一打 **“演示数据”** 标记并支持过滤，开发过程中按接口逐个替换为真实 API。
4. 学校、班级、区县与品牌名称全部配置化，运行时可切换；默认 preset 暂定 **“杭州市示范中学 · 七年三班”**，S4a 提供演示设置入口可直接改校名。
5. **本期打开摄像头**：S1 虚拟人会话展示本地摄像头预览与端侧特征；画面只在本地处理，不录制、不上传。
6. 演示对象为客户方预验收、投资方与内部领导；按 4 周版本目标交付，不按外部日期倒排，W4 末作为预验收演示。

---

## 0. 当前状态与交接

- **W1 已完成，W2 四端已发布，W3 四端已发布**（2026-12-19）：工程底座、Portal、S1 主链路、摄像头授权链路、`GET /api/v1/student/consents`、Caddy 与 `deploy.sh` 调整已完成；W2 已落演示 persona 会话、S3 教职工端与 S4a 校级端；W3 已落并发布 S2 家长端、S5 咨询 App/机构 Web、S6 运营后台与 S4b 区级端，7 端路径全部可打开。
- 执行状态、剩余任务、测试账号、运行命令、已知阻塞与 W2 接手顺序，统一维护在 `v1-development-plan.md`；本文件只保留范围、故事线、周计划与验收口径，避免两份文档口径漂移。
- 发布状态：W2 已合并 `main` 并按 7.2 发布 API/Portal/S1/S3/S4a；Caddy 已应用 `/student/*` 摄像头策略。
- 已知环境问题：测试环境后端仍是旧版本，`GET /student/assessment-sessions/{id}` 返回 500；S1 前端当前自动降级为兼容作答模式。

---

## 1. 先定义什么叫“可演示”

当前线上是“原型画廊”：一个页面并排展示 3–5 个手机框，除心情按钮外没有真实交互。它适合评审设计，不适合演示产品。

本计划中的“可演示测试版”必须同时满足 6 条：

1. **单屏应用壳**：每个路径打开就是一个可用的终端，不是设计稿拼贴。
2. **能走完主链路**：至少 4 条故事线可以连续点击完成，不靠讲解人手动切页面。
3. **跨端同一套数据**：学生在 S1 提交的测评，能在 S3 预警、S4a 看板和 S2 报告里看到同一个人、同一件事。
4. **可重置**：演示前一条命令恢复到初始状态，重复演示结果稳定。
5. **明确是测试版**：全站“演示环境 · 合成数据”标识；不接真实学生数据。
6. **摄像头可控**：授权、预览、撤回、降级链路完整；本地处理、不录制、不上传，现场可验证。

**推荐路线：真实 API + 演示数据层混合。**

- 已实现的 38 个 API 操作直接接真实后端，保证测评、预警、个案、看板是真链路。
- 未实现的 233 个操作由与 OpenAPI 同形的 fixture 适配器承接，页面明确标注“演示数据”。
- 这样既能在短期做出完整观感，又不会把假接口伪装成真能力。

---

## 2. 现状盘点

### 2.1 线上与仓库事实（2026-12-19 核查）

| 项 | 现状 |
|---|---|
| `/student/` | 线上仍为静态原型；本地 `apps/s1-student` 已实现可点击版，待合并发布 |
| `/` | 线上仍为原型索引页；本地 `apps/portal` 已实现演示启动台 |
| API | `https://noopsy-dev.fornai.im/api/v1/meta/version` 返回 `env=test`、`ai_gateway=true`、`dev_sessions=false` |
| 登录 | 班级码登录已可用：学校码 `3301060001`、班级码 `7-3-2026`、姓名 `林小满` |
| 摄像头/麦克风 | 仓库 Caddy 已改为仅 `/student/` 放开；测试环境尚未应用 |
| 仓库 | `apps/portal`、`apps/s1-student` 与 `packages/*` 已落地；P2 改动已收拢到 `feat/demo-v0` |
| 发布 | `deploy.sh` 要求 `main` 分支且工作区干净，按 app 独立构建、原子切换、可回滚 |

### 2.2 各终端可演示程度

| 终端 | 路径 | 原型页面 | 后端已实现 | 演示判断 |
|---|---|---|---|---|
| Portal | `/` | 入口索引 | — | 改为演示启动台即可 |
| S1 学生端 | `/student/` | 首页、AI 对话、测评作答、一键求助、我的 | 测评任务/作答/提交/结果；视频会话 | **可做真实测评闭环**，AI 对话用演示数据 |
| S2 家长端 | `/parent/` | 首页、报告解读、家长课堂、授权管理 | 无 | 纯前端 + fixture，与 S1 报告同源 |
| S3 教职工端 | `/staff/` | 工作台、班级看板、个案详情 | 预警队列/详情/复核、个案/流转、看板 | **可做真实预警处置闭环** |
| S4a 校级端 | `/school/` | 驾驶舱、网关与导出 | 校级看板聚合 | 看板接真实数据，导出用 fixture |
| S4b 区级端 | `/district/` | 大屏、督办工作台 | 无 | 纯前端 + fixture，接 S4a 汇总口径 |
| S5 咨询端 | `/counselor/` | 咨询师今日、个案记录、机构工作台 | 视频信号只读 | 纯前端 + fixture，视频只做展示 |
| S6 运营端 | `/ops/` | 总览、内容审核 + 值守 | 无 | 纯前端 + fixture，演示期加访问保护 |

### 2.3 主要差距

1. **交互差距**：原型没有路由、状态、表单提交、加载/空/错状态、登录态。
2. **工程差距**：`apps/`、`packages/` 尚未初始化，没有可发布的真实前端产物。
3. **数据差距**：种子只有 3 名学生、1 个任务、1 条预警，撑不起大屏、看板和班级故事。
4. **一致性差距**：原型写“云栖实验中学 · 初二（3）班”，种子数据是“杭州市示范中学 · 七年三班”，演示时必须统一。
5. **发布差距**：发布脚本的健康检查仍按“S1 学生端”等原型标题匹配，真实前端需要新的页面标记。

---

## 3. 演示故事线

演示不按“页面清单”讲，按 4 条故事线讲。每条 3–5 分钟，可在同一浏览器里连续走完。

### 故事线 A：学生的一天（S1）

1. 打开 `/student/`，用演示账号一键填入学校码、班级码、姓名。
2. 首页完成心情打卡，看到待办“心理健康普查”。
3. 进入测评，8 道题作答，中途退出再进入，验证断点续答。
4. 提交后看到分数、维度、等级和“非诊断性结论”说明。
5. 点击“需要帮助”，展示分级求助入口。
6. 进入“AI 聊聊”，开启摄像头，展示本地自预览与端侧关注度/画面质量指标。
7. 展示“本地处理、不录制、不上传”状态，关闭摄像头后确认指示灯熄灭。
8. 对话使用脚本化回复，标注“演示回复”；拒绝摄像头授权时自动降级为语音/文本。

**真实接口**：班级码登录、任务列表、开始/恢复会话、保存答案、提交、结果、视频会话创建/信号上报/结束。
**演示数据**：AI 回复、成长记录、课程练习。

### 故事线 B：一次预警的处置（S3 → S4a）

1. `/staff/` 工作台看到待复核红色预警和 SLA 倒计时。
2. 打开预警详情，看到命中依据、时间线、关联个案。
3. 复核“确认”，创建个案；进入个案详情。
4. 执行一次状态流转，填写处置记录。
5. 切到 `/school/` 驾驶舱，看到待复核数、风险分布、完成率同步变化。

**真实接口**：`/staff/alerts`、`/staff/alerts/{id}`、`/staff/alerts/{id}/reviews`、`/staff/cases`、`/staff/cases/{id}/transitions`、`/staff/dashboard/school`。

### 故事线 C：家校协同（S2 ↔ S3）

1. `/parent/` 用“林女士”演示会话进入，看到林小满的状态摘要。
2. 打开报告解读，展示学生版/家长版/教师版口径差异，明确不含诊断。
3. 进入授权管理，展示 `video_capture` 与 `video_recording` 分开授权、默认关闭、可撤回。
4. 回到 `/staff/` 的班级看板，教师只能看到关注等级，看不到家长端原始作答。

**演示数据**：家长会话、报告、课程、授权记录；与 S1 的测评结果同源。

### 故事线 D：服务与监管闭环（S5 → S6 → S4b）

1. `/counselor/` 看到今日个案，打开咨询记录，展示视频信号摘要“只读、已审计”。
2. `/ops/` 看到服务量、内容审核、值守队列。
3. `/district/` 大屏看到全区学校风险分布、督办事项。
4. 督办事项下钻到某校，展示与 S4a 同口径的汇总数字。

**演示数据**：咨询履约、运营指标、区级汇总；全部 fixture，但字段与 OpenAPI 对齐。

### 3.1 预验收讲解重点

| 对象 | 关注点 | 演示侧重 | 需要拿出的证据 |
|---|---|---|---|
| 客户方（学校/区县） | 能不能用、是否合规、危机是否闭环 | S1 测评 → S3 预警 → S4a 看板 → S2 家长报告 | 真实 API 链路、处置台账、审计留痕、同意与撤回 |
| 投资方 | 市场覆盖、差异化、可复制性 | 7 端全景、AI + 端侧视频、区县统建与私有化形态 | 演示数据规模、部署路径、终端覆盖、后续商业化留数 |
| 内部领导 | 版本目标是否达成、风险是否可控 | 验收清单、视频闸门、发布与回滚 | W4 验收结果、Gate A/B 状态、风险台账 |

讲解纪律：不承诺未实现接口；演示数据块必须可见标识；摄像头链路现场演示“关闭即停”，不拿演示结论替代生产合规结论。

---

## 4. 技术方案

### 4.1 前端工程

按 `project-structure.md` 落地，不另起一套：

| 目录 | 内容 | 首发 |
|---|---|---|
| `apps/portal` | 演示启动台：角色入口、演示脚本、版本信息、重置按钮 | 是 |
| `apps/s1-student` | 学生端 | 是 |
| `apps/s3-staff` | 教职工端 | 是 |
| `apps/s4a-school` | 校级端 | 是 |
| `apps/s2-parent` | 家长端 | 第二阶段 |
| `apps/s5-counselor` | 咨询端 | 第二阶段 |
| `apps/s6-ops` | 运营端 | 第二阶段 |
| `apps/s4b-district` | 区级端与大屏 | 第二阶段 |
| `packages/ui` | 设计令牌、按钮/卡片/表格/图表主题，从现有原型 CSS 抽取 | 是 |
| `packages/api-client` | OpenAPI 生成的类型化客户端 + 统一错误处理 | 是 |
| `packages/demo-data` | fixture、相对时间、演示会话、mock fetch 适配器 | 是 |

技术选型：Vue 3 + Vite + TypeScript；每个 app 的 `vite.config.ts` 把 `base` 固定为对应部署路径（如 `/student/`），运行时读取 `import.meta.env.BASE_URL`；路由使用 History 模式；状态用 Pinia 管理会话、角色和演示开关。不引入重型组件库，避免和现有视觉语言打架。

### 4.2 数据访问分层

```text
页面 / store
   │
   ▼
packages/api-client
   ├── implemented 操作 → 真实 /api/v1
   └── planned 操作    → packages/demo-data fixture
```

规则：

1. 以 OpenAPI 的 `x-tap-status` 为准，不在页面里散落 `if (demo)`。
2. fixture 的字段名、枚举、分页结构必须与契约一致；契约变更时 fixture 同步改。
3. 真实接口失败时：已实现操作显示可重试错误；未实现操作直接走 fixture。禁止静默把真实失败伪装成成功。
4. 每个 fixture 响应带 `_demo: true` 与 `data_source: "demo"`，真实 API 响应标记 `data_source: "api"`；页面角标、列表过滤和调试面板都以该字段为准。
5. 数据源过滤支持 `all | api | demo` 三档：默认 `all`，列表与图表显示“演示数据”角标；开发自检时切到 `api`，即可看清还有哪些块尚未替换。

### 4.3 会话与角色

| 终端 | 方案 |
|---|---|
| S1 | 直接使用班级码登录，演示账号做“一键填入”，展示零注册链路 |
| S3 / S4a / S2 / S5 / S6 / S4b | test 环境专用演示会话：固定 persona、短 TTL、服务端审计 |

演示会话建议新增 `POST /api/v1/auth/demo-sessions`，由 `DEMO_MODE=true` 开启，要求 `X-Demo-Key`，只允许枚举内的 persona，TTL 2 小时，记录访问日志。不要直接打开 `AUTH_DEV_SESSIONS=true` 放任任意角色签发。

### 4.4 演示数据

新增 `scripts/seed-demo.sql`（或升级 `seed-dev.sql`，保留现有 UUID），要求：

- 幂等、可重复执行；所有时间相对 `D0` 生成，演示当天看起来是“最近两周”。
- 规模：1 个区、2 所学校、6 个班、约 180 名学生、3 个测评任务、12 条预警、6 个个案、3 名咨询师、2 门课程。
- 人物：林小满（S1）、王老师（S3）、校长/年级主任（S4a）、林女士（S2）、陈咨询师（S5）、运营值班员（S6）、区教育局管理员（S4b）。
- 种子中的学校/班级名称与默认 preset 保持一致；页面与 fixture 不写死校名，统一从品牌配置读取，避免 API 返回值与展示值冲突。
- 所有姓名、手机号、学籍号均为合成数据；手机号中间四位掩码；不出现身份证号。

新增 `scripts/demo-reset.sh`：先清理演示租户的作答、预警、个案、订单、会话等运行时数据，再重跑 `seed-dev.sql`；目标 60 秒内完成，供演示前使用。默认保留业务审计，`--clear-audit` 可同时清空 `auth.demo_session` 审计，`--no-seed` 只清理不回填。

```bash
DATABASE_URL=postgresql://... scripts/demo-reset.sh
DATABASE_URL=postgresql://... scripts/demo-reset.sh --clear-audit
```

演示租户默认 `22222222-2222-4222-8222-222222222222`，可用 `DEMO_TENANT_ID` 覆盖。脚本只清理该租户内的运行时数据，不触碰其他租户。

### 4.5 视频与 AI 的演示边界

本期要真实打开摄像头，用于预验收演示，但边界必须写死：**本地采集、本地推理、默认不上传原始帧、不录制、不落盘**。

**演示链路**

1. 进入 S1“AI 聊聊/视频咨询”，先展示摄像头用途与“本地处理、不录制、不上传”说明。
2. 用户点击“开启摄像头”，浏览器弹出权限；拒绝后自动降级为 2D 虚拟人 + 语音/文本，不阻断对话。
3. 授权后展示本地自预览，并启用端侧特征：人脸存在、眨眼、头部姿态、注视方向、画面质量。
4. 对话页显示“摄像头已开启 · 本地处理”状态；提供“暂停摄像头”“彻底关闭”两个动作。
5. 结束会话时立即 `track.stop()`，清理视频元素与模型缓存；页面回到无采集状态。
6. 派生特征可按现有 `/student/ai/video-sessions/{id}/signals` 上报，用于 S3 会话摘要演示；原始帧与原始视频不出端。

**技术实现**

- `packages/vision` 使用 MediaPipe Tasks Vision 或同级可离线方案，模型与 WASM 随产物发布到 `public/models/`，不依赖 CDN。
- 先做 W1 摄像头 spike：目标设备上的首帧、帧率、内存、发热实测；不达标就降级为“预览 + 人脸存在/画面质量”轻量指标。
- Caddy 只对 `/student/*` 覆盖 `Permissions-Policy: camera=(self), microphone=(self), geolocation=()`；其余终端继续保持 `camera=(), microphone=()`。使用 `header >Permissions-Policy` / `header >Content-Security-Policy` 的覆盖语法，避免与站点级 header 叠加成两个值。
- 为 WASM 与 Worker 调整该路径 CSP：`script-src 'self' 'unsafe-inline' 'wasm-unsafe-eval'`、`worker-src 'self' blob:`；不放开第三方域名。
- 不使用 `MediaRecorder`，不生成 Blob 上传；验收时用浏览器 Network 面板确认没有视频/音频请求。
- 授权数据是硬依赖：`POST /student/ai/video-sessions` 开启摄像头必须传有效 `consent_id`，但当前 `/student/me` 不返回授权列表。W1 已补 `GET /api/v1/student/consents`（支持 `consent_type`、`active_only`）；`CameraPanel` 启动时先取有效 `video_capture` 授权再建会话，取不到授权时降级为本地预览。
- `/student/me` 当前 `class_name` 为 `null`；S1 班级展示由 branding 配置或测评任务数据补齐，真实资料接口后续完善。

**合规边界**

- 预验收演示使用员工或知情同意的成年人出镜；现场如有未成年人，不将摄像头对准未成年人，改用合成示例片段。
- 预验收按“内部测试”处理：受控设备、演示账号、员工出镜；不向观众开放自助访问，不采集观众人脸或声音。
- 演示能力不等于真实学生灰度：Gate A 机型兼容与 Gate B 未成年人生物特征合规仍需单独通过，演示结论不外推为生产就绪。
- 页面固定显示“演示模式 · 本地处理 · 不录制 · 不上传”，并保留一键关闭与撤回入口。
- AI 对话仍以脚本化回复为主，明确标注“演示回复，非真实模型输出”；后续接入真实模型时替换同一组件。

### 4.6 品牌与学校配置

学校和班级名称不进入代码，也不作为 fixture 的硬编码字段，而是放在同源共享的 `/demo-config.json` 中，由所有终端运行时读取。

```json
{
  "defaultPreset": "hangzhou-demo",
  "presets": {
    "hangzhou-demo": {
      "platformName": "Noopsy",
      "districtName": "杭州市西湖区教育局",
      "schoolName": "杭州市示范中学",
      "schoolShortName": "示范中学",
      "className": "七年三班",
      "logoText": "示"
    },
    "yunqi-demo": {
      "platformName": "Noopsy",
      "districtName": "杭州市西湖区教育局",
      "schoolName": "云栖实验中学",
      "schoolShortName": "云栖实验",
      "className": "初二（3）班",
      "logoText": "云"
    }
  }
}
```

规则：

1. 解析顺序：URL `?preset=` > `localStorage.noopsy.demo.preset` > `defaultPreset`。
2. Portal 提供 preset 切换器；同域下所有终端共用 `localStorage`，切换后刷新即全站生效，不需要重新构建或发布。
3. 各 app 通过 `useBranding()` 读取配置；页面标题、头像旁文案、报告抬头、大屏标题统一走该 composable。
4. API 返回的组织名视为数据事实，配置只做展示别名；如果两者不一致，演示期以配置为准并在调试面板提示。
5. `demo-config.json` 放在 `apps/portal/public/`，随 Portal 产物发布；Caddy 根路径可直接读取，并加 `Cache-Control: no-store` 以便切换后立即生效。各 app 用绝对路径 `/demo-config.json` 读取。
6. S4a 增加“演示设置”入口（仅 `DEMO_MODE` 可见）：可编辑区县名、学校全称、学校简称、班级名，保存到 `localStorage.noopsy.demo.brandOverride`，全站即时生效；提供“恢复默认 preset”按钮。该设置只影响展示，不写入租户档案。
7. 跨设备一致性：S4a 的本地编辑只影响当前浏览器；多设备统一用 URL `?preset=` 或直接改 `demo-config.json`。如果预验收要求笔记本与手机实时同步，W2 增加 demo-only 的 `GET/PUT /api/v1/demo/branding`（仅 `DEMO_MODE`，内存 + 文件持久化），各端启动时拉取。

### 4.7 “演示数据”的过滤与替换

1. 数据层为每个响应附加 `data_source`，并生成 `demoInventory`：按终端、页面、接口列出仍为 demo 的块。
2. 页面上的 `<DemoBadge>` 只读取 `data_source`，不在业务组件里判断 `if (demo)`。
3. 开发调试模式（`?debug=data-source=1`）高亮所有 demo 块，并提供 `all | api | demo` 过滤。
4. 替换一个接口时：把 OpenAPI 的 `x-tap-status` 改为 `implemented` → 补契约测试 → 删除 fixture → `demoInventory` 自动少一项，页面不改。
5. W4 验收时要求 `demoInventory` 中 S1/S3/S4a 本期承诺接真实的 P0 块为 0；AI 对话、课程等明确划为演示块的除外。其余终端允许保留，但必须全部打标。

---

## 5. 页面范围与数据来源

| 终端 | 路由 | 数据来源 | 备注 |
|---|---|---|---|
| Portal | `/` | 本地配置 | 角色入口、演示脚本、构建信息、重置 |
| S1 | `/login` | 真实 | 学校码/班级码/姓名，一键填入 |
| S1 | `/` | 真实 + fixture | 首页、心情打卡、待办 |
| S1 | `/assessment`、`/assessment/:taskId` | 真实 | 任务、作答、断点续答、提交 |
| S1 | `/result/:sessionId` | 真实 | 分数、维度、等级、效度、预警 |
| S1 | `/help` | 本地 | 分级求助面板 |
| S1 | `/ai` | 真实 + fixture | 摄像头本地预览、端侧特征、视频会话；AI 回复为 fixture |
| S1 | `/me`、`/growth` | fixture | 成长记录、授权入口 |
| S3 | `/` | 真实 | 工作台、待复核、SLA |
| S3 | `/alerts`、`/alerts/:id` | 真实 | 队列、详情、复核 |
| S3 | `/cases`、`/cases/:id` | 真实 | 个案、流转、台账 |
| S3 | `/classes`、`/video` | fixture | 班级看板、视频摘要 |
| S4a | `/` | 真实 | 驾驶舱、风险分布、完成率 |
| S4a | `/exports`、`/grades` | fixture | 导出审批、年级对比 |
| S4a | `/settings` | 本地配置 | 演示设置：区县名、学校全称/简称、班级名；仅 `DEMO_MODE` |
| S2 | `/`、`/report`、`/courses`、`/consent` | fixture | 与 S1 结果同源 |
| S5 | `/counselor/`、`/app`、`/app/cases`、`/app/record`、`/app/profile`、`/web`、`/web/dispatch`、`/web/counselors`、`/web/quality` | fixture | 入口分流；咨询师今日/个案/记录/我的；机构工作台/派单排班/咨询师/质控 |
| S6 | `/`、`/tenants`、`/review`、`/models`、`/duty`、`/sla` | fixture | 总览、租户、审核、模型能力、值守、SLA |
| S4b | `/`、`/events`、`/supervisions`、`/schools`、`/reports` | fixture | 大屏、事件、督办、学校对比、上报导出 |

统一交互要求：每个页面都有加载态、空态、错误态；所有按钮要么可达，要么明确提示“演示版暂未开放”，不能出现死链接。

---

## 6. 工作分解与排期

### 6.1 已确认：4 周完整版

首发四端在 W2 末发布预览，W3 补齐其余四端，W4 做演示加固与正式彩排。

| 周 | 日期 | 范围 | 主要交付 | 退出标准 |
|---|---|---|---|---|
| W1 | 12/21–12/27 | 工程底座 + Portal + S1 | 分支与脚手架、设计令牌、应用壳、`demo-config.json`、数据源分层、演示会话、摄像头 spike、S1 登录/首页/测评/结果/求助 | S1 故事线可本地点通；摄像头在本机与一台演示手机上可用 |
| W2 | 12/28–1/3 | S3 + S4a + 首发发布 | 预警队列/详情/复核、个案/流转、校级看板、S1 摄像头会话、种子 v1；四端发布到测试环境 | 预警处置后 S4a 数字变化；首发四端公网可演示 |
| W3 | 1/4–1/10 | S2 + S5 + S6 + S4b | 家长报告与授权、咨询今日/记录、运营总览/审核、区级大屏/督办；跨端同源 fixture | 7 端路径全部可打开，C/D 故事线可连续讲完 |
| W4 | 1/11–1/17 | 演示加固 | 种子 v2、60 秒重置、离线 fixture、多设备回归、性能与可访问性、演示脚本、两次彩排、正式发布 | 第 8 节验收清单全过，回滚演练通过 |

**W1 详细任务**

1. 从 `main` 建 `feat/demo-v0`，先提交并验证现有 P2 改动，冻结发布基线。
2. 初始化 `apps/portal`、`apps/s1-student`、`packages/ui`、`packages/api-client`、`packages/demo-data`。
3. 落地 `/demo-config.json` 与 `useBranding()`，默认 preset 为“杭州市示范中学 · 七年三班”。
4. 落地 `data_source` 封装、`DemoBadge`、`demoInventory` 与 `?debug=data-source=1`。
5. 摄像头 spike：`getUserMedia`、本地预览、MediaPipe 模型加载、授权拒绝/撤回/降级、目标设备帧率与发热。
6. 补 `GET /api/v1/student/consents`（至少 `video_capture`），同步 OpenAPI 与测试；演示期可用固定合成授权兜底。
7. 打通 S1 班级码登录 → 任务 → 作答/断点续答 → 提交 → 结果 → 求助。

**W1 实施注记（12/19）**

- 已完成：Portal/S1 脚手架、branding preset、`DemoBadge`、`demoInventory` 与 `?debug=data-source=1`、班级码登录、测评作答/提交/结果、求助页、摄像头本地预览与授权会话链路、`GET /api/v1/student/consents`（含 OpenAPI 与路由测试）、Caddy `/student/*` 摄像头策略、`deploy.sh` 页面标记。
- 已验证：周可欣账号 8 题保存（PATCH 200）→ 提交（202）→ 结果（200）；摄像头以模拟媒体流验证预览、暂停、关闭与授权接口 404 时降级为本地预览。
- 待完成：MediaPipe 人脸模型加载与目标设备性能实测（并入 W2 端侧特征）；四端已于 2026-12-19 发布测试环境。

**W2 详细任务**

1. S1：接入摄像头会话、端侧特征、视频信号上报与结束清理；AI 回复继续用 fixture。
2. S3：预警队列、预警详情、复核确认、个案详情、状态流转、处置台账。
3. S4a：校级驾驶舱、风险分布、完成率、待复核与超时预警。
4. 种子 v1：把现有 3 名学生扩到能撑起班级看板与校级汇总的最小规模。
5. 改 `deploy.sh` 页面标记与健康检查，逐端发布 Portal/S1/S3/S4a；同步更新 Caddy 的摄像头策略。

**W3 详细任务**

1. S2：状态摘要、报告解读、家长课堂、授权管理，与 S1 测评结果同源。
2. S5：今日个案、咨询记录、机构工作台，视频信号只读展示。
3. S6：运营总览、内容审核、值守队列，演示期加访问保护。
4. S4b：区级大屏、督办工作台，汇总口径与 S4a 一致。

**W4 详细任务**

1. 种子 v2：1 个区、2 所学校、6 个班、约 180 名学生、3 个任务、12 条预警、6 个个案。
2. `scripts/demo-reset.sh`、离线模式、API 故障降级、演示数据过滤自检。
3. iPhone Safari、Android Chrome、桌面 Chrome、投屏分辨率回归；摄像头在演示机、备用机、投屏电脑上逐一实测。
4. 演示脚本定稿、讲解人彩排两次、录屏兜底、正式发布与回滚演练。

粗略工作量：底座 4 人日、S1 6 人日、S3 5 人日、S4a 3 人日、S2/S5/S6/S4b 各 3 人日、种子与重置 3 人日、QA 与彩排 4 人日，合计约 37 人日；2 名前端 + 0.5 名后端/运维可按 4 周排下。

### 6.2 角色分工建议

| 角色 | 职责 |
|---|---|
| 产品/演示负责人 | 冻结故事线、确认口径、写演示脚本、彩排 |
| 前端（2） | 应用壳、页面、数据层、移动适配 |
| 后端（0.5） | 演示会话、种子数据、重置接口、契约同步 |
| 设计（0.5） | 设计令牌、关键页面走查、演示视觉 |
| QA/运维（0.5） | 多设备回归、发布、回滚、网络兜底 |

---

## 7. 发布与切换

### 7.1 前置条件

- P2 与 W1 改动已在 `feat/demo-v0` 提交并推送。发布前必须完成评审并合入 `main`，否则 `deploy.sh` 会拒绝发布。
- 合并前跑通 `pnpm typecheck`、`pnpm build`、`go build ./...`、`go test ./internal/api/...`；合并后再跑 `deploy.sh` 的发布前检查。

### 7.2 构建与发布

```bash
# 构建真实前端产物
FRONTEND_SRC_PORTAL=apps/portal/dist \
FRONTEND_SRC_S1=apps/s1-student/dist \
FRONTEND_SRC_S3=apps/s3-staff/dist \
FRONTEND_SRC_S4A=apps/s4a-school/dist \
bash deploy/build-static.sh --app all

# 先 dry-run，再发布
bash deploy/deploy.sh -i test --app all --all --dry-run
bash deploy/deploy.sh -i test --app all --all
```

首发四端在 W2 逐端发布 `--app portal|s1|s3|s4a --frontend-only`。W3 起 S2/S5/S6/S4b 已具备可演示产物，同样逐端发布，避免 `--app all` 覆盖尚未走查的页面：

```bash
FRONTEND_SRC_S2=apps/s2-parent/dist bash deploy/deploy.sh -i test --app s2 --frontend-only
FRONTEND_SRC_S5=apps/s5-counselor/dist bash deploy/deploy.sh -i test --app s5 --frontend-only
FRONTEND_SRC_S6=apps/s6-ops/dist bash deploy/deploy.sh -i test --app s6 --frontend-only
FRONTEND_SRC_S4B=apps/s4b-district/dist bash deploy/deploy.sh -i test --app s4b --frontend-only
FRONTEND_SRC_PORTAL=apps/portal/dist bash deploy/deploy.sh -i test --app portal --frontend-only
```

2026-12-19 实发版本：S2 `20261219150148-1f7f5c8`、S5 `20261219150153-1f7f5c8`、S6 `20261219150154-1f7f5c8`、S4b `20261219150155-1f7f5c8`、Portal `20261219150156-1f7f5c8`。

发布脚本需要同步改三处：

1. `build-static.sh` 的 `FRONTEND_SRC_<APP>` 映射到各 app 的 `dist/`。
2. `deploy.sh` 的 `marker_for` 不再匹配“S1 学生端”，改为匹配每个 app 注入的 `<meta name="noopsy-app" content="s1">`。
3. `deploy.sh` 的健康检查除 HTTP 200 外，增加 `/api/v1/meta/version` 的能力检查。

### 7.3 演示环境策略

- 旧原型保留为上一个 release，出问题可 `bash deploy/admin.sh rollback s1` 立即回到画廊版。
- `/ops/`、`/district/` 演示期加 Basic Auth 或办公网 IP 限制；至少不能公网裸奔。
- 全站继续 `noindex`；页面顶部固定“演示环境 · 合成数据 · 非诊断用途”条。
- Portal 展示 `BUILD_INFO`（app、commit、built_at）和“重置演示数据”按钮；重置按钮需要 `DEMO_RESET_TOKEN`。
- 演示前检查网络：所有静态资源本地化，不依赖外部 CDN；准备 `?demo=offline` 全 fixture 模式，防止现场 API 不可用。

---

## 8. 验收清单

| 编号 | 验收项 | 通过标准 |
|---|---|---|
| V1 | 单屏应用 | 7 个路径打开即是应用壳，不出现原型画廊 |
| V2 | 故事线 A | 登录 → 测评 → 提交 → 结果 → 求助 → 摄像头会话，全程无手工切页 |
| V3 | 故事线 B | 预警复核 → 建个案 → 流转 → 看板数字变化 |
| V4 | 故事线 C/D | 家长报告、咨询记录、运营总览、区级大屏可连续演示 |
| V5 | 数据一致 | 同一学生在 S1/S2/S3/S4a 的姓名、班级、结果一致 |
| V6 | 可重置 | 一条命令 60 秒内恢复初始数据，连续演示两次结果一致 |
| V7 | 多设备 | iPhone Safari、Android Chrome、桌面 Chrome 均可用；390px 不横向滚动 |
| V8 | 降级 | 断开 API 时，已实现页显示可重试错误，展示页自动走 fixture，不白屏 |
| V9 | 合规 | 无真实学生数据；摄像头本地处理、不录制、不上传；无诊断结论；全站演示标识；出镜人员知情同意 |
| V10 | 性能 | 单 app 首屏 JS（gzip）≤300KB，LCP ≤2.5s（4G 模拟） |
| V11 | 演示脚本 | 10–12 分钟讲完，讲解人不需要打开开发者工具 |
| V12 | 摄像头链路 | 授权、预览、端侧特征、暂停、关闭、拒绝授权降级全部通过；Network 面板无视频/音频上传请求 |
| V13 | 预验收演示 | 面向客户方、投资方、内部领导各彩排一次；断网、API 故障、摄像头故障均有兜底 |

---

## 9. 风险与对策

| 风险 | 影响 | 对策 |
|---|---|---|
| 233 个 planned 接口短期做不完 | 页面只能演示不能真操作 | fixture 适配器 + 明确“演示数据”标识；优先保 S1/S3/S4a 真链路 |
| 演示会话被滥用 | 测试环境角色越权 | `DEMO_MODE` + `X-Demo-Key` + 固定 persona + 2h TTL + 审计 + IP 限制 |
| 当前 `main` 工作区不干净 | 无法按现有脚本发布 | 先完成 P2 评审提交，冻结发布基线 |
| 现场网络或 API 故障 | 演示中断 | `?demo=offline` 全 fixture 模式 + 本地录屏兜底 |
| 跨端数据口径不一致 | 讲解自相矛盾 | 单一 `seed-demo.sql` 与单一 fixture 源；UUID、姓名、班级、结果同源 |
| 摄像头机型兼容/性能 | 首帧慢、发热、卡顿 | W1 先 spike；不达标降级为预览 + 轻量画面质量指标；准备备用机 |
| 现场摄像头拍到无关人员 | 个人信息与合规风险 | 固定员工出镜并知情同意；不朝向观众席与未成年人；不录制、不上传；一键关闭 |
| 为演示放开摄像头影响全站 | 其他终端也被放开 | 只对 `/student/*` 覆盖 Permissions-Policy；其余路径保持禁用；发布后逐路径验证 |
| 演示能力被误认为生产合规 | 对外预期失控 | 页面与讲稿明确“演示模式”；Gate A/B 仍是真实学生灰度前置条件 |
| 视觉与原型漂移 | 评审认不出产品 | 先抽设计令牌，再写组件；关键页面对照原型走查 |
| 范围膨胀到 7 端全真接口 | 4 周变 3 个月 | 用“真实 API + fixture”分层，按故事线而不是按页面验收 |

---

## 10. 决策记录与执行前检查

### 已确认

| 议题 | 决策 |
|---|---|
| 版本节奏 | 4 周完整版 |
| 首发范围 | Portal + S1 + S3 + S4a，W2 末发布预览 |
| 未实现接口 | 先打“演示数据”标记并支持过滤，开发中逐接口替换 |
| 学校命名 | 配置化，运行时可切换 preset，S4a 可直接编辑；默认“杭州市示范中学 · 七年三班” |
| 登录方式 | S1 班级码真实登录；管理端固定 persona 演示会话 |
| 演示对象 | 客户方预验收、投资方、内部领导 |
| 版本目标 | 按 4 周版本目标交付，W4 末作为预验收演示，不按外部日期倒排 |
| 摄像头 | 本期真实打开；S1 本地预览 + 端侧特征；不录制、不上传；拒绝授权可降级 |

### 执行前检查（非决策）

1. **演示设备**：确定主用笔记本、备用笔记本、一台 iPhone、一台 Android；提前装好 Chrome/Safari 并测试摄像头。
2. **出镜人员**：确定 1–2 名知情同意的员工出镜；现场如有未成年人，不将摄像头对准观众席。
3. **现场网络**：准备手机热点与 `?demo=offline` 全 fixture 模式；摄像头链路本身不依赖外网。
4. **校名口径**：默认“杭州市示范中学 · 七年三班”；如 W2 前要换，只改配置和种子，不改页面代码。

---

## 11. 下一步

1. 冻结演示脚本、默认 preset 与出镜人员名单，按第 10 节执行前检查准备设备。
2. 从当前 `main` 建 `feat/demo-v0` 分支，先提交并验证现有 P2 改动。
3. 初始化 `apps/portal`、`apps/s1-student`、`packages/ui`、`packages/api-client`、`packages/demo-data`、`packages/vision`。
4. 先做摄像头 spike：本地预览、MediaPipe 模型、授权/拒绝/撤回、目标设备帧率与发热，再决定特征精度档位。
5. 落地 `demo-config.json`、`useBranding()`、`data_source`/`DemoBadge`/`demoInventory` 四项底座。
6. 打通 S1 班级码登录 → 测评 → 结果 → 摄像头会话，作为 W1/W2 退出标准。
7. 同步改 Caddy 摄像头策略与 `deploy.sh` 页面标记/健康检查，W2 末发布首发四端。
