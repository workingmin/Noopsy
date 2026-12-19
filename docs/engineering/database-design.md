# TAP 心理援助系统 · 数据库设计

> 版本：v1.0　|　日期：2026-12-19
> 范围：v1.0 核心域（身份、测评、预警、咨询、内容、通知、AI、审计）
> 配套：`architecture.md`（部署与数据分级）、`api-spec.md`（接口契约）、`../../migrations/0001_init.sql`（初始化 DDL）

---

## 1. 设计基线

| 项 | 约定 |
|---|---|
| 数据库 | PostgreSQL 16+，UTF-8，时区 `Asia/Shanghai` |
| Schema | 业务对象统一置于 `app`，不散落 `public` |
| 命名 | 表与列 `snake_case`，表名用单数；索引 `idx_`、唯一 `uq_`、检查 `ck_`、外键 `fk_` |
| 主键 | `uuid`，应用生成 UUIDv7；数据库默认 `gen_random_uuid()` 兜底 |
| 租户 | 所有业务数据表含 `tenant_id`，并由 RLS 强制隔离；全局字典表除外 |
| 时间 | `timestamptz`；仅生日、排班日期使用 `date` |
| 枚举 | `text` + 域（DOMAIN）约束，取值 `lower_snake_case`，与接口一致 |
| 审计列 | `created_at`、`created_by`、`updated_at`、`updated_by`；只追加表仅有 `created_at` |
| 软删除 | 仅组织、账号、学生、内容等主数据使用 `deleted_at`；业务流水不删除 |
| 乐观锁 | 工单、个案、订单等含 `version integer`，每次更新 +1 |
| JSONB | 仅用于结构多变的配置、快照与外部载荷；稳定字段必须建列 |
| 金额 | v1.0 无支付与结算，不建金额列；计量只记录分钟、次数与 token |

### 1.1 数据库角色

| 角色 | 权限 | 用途 |
|---|---|---|
| `noopsy_owner` | 表所有者，执行迁移 | 仅迁移任务使用，不承载业务连接 |
| `noopsy_app` | 读写业务表，受 RLS 约束 | API 服务默认连接 |
| `noopsy_platform` | `BYPASSRLS`，只读跨租户聚合 | 运营报表、值守总览，操作留痕 |
| `noopsy_readonly` | 只读视图与报表库 | BI 与审计查询 |

业务服务禁止以所有者连接数据库；跨租户查询必须使用 `noopsy_platform` 并写明用途。

---

## 2. 分域模型

### 2.1 租户与身份

```mermaid
erDiagram
    TENANT ||--o{ ORG_UNIT : contains
    TENANT ||--o{ USER_ACCOUNT : owns
    TENANT ||--o{ TENANT_KEY : holds
    USER_ACCOUNT ||--o{ USER_IDENTITY : authenticates
    USER_ACCOUNT ||--o{ USER_ROLE : holds
    ROLE ||--o{ USER_ROLE : grants
    ROLE ||--o{ ROLE_PERMISSION : includes
    PERMISSION ||--o{ ROLE_PERMISSION : assigned
    USER_ACCOUNT ||--o| STUDENT : maps
    USER_ACCOUNT ||--o| STAFF_PROFILE : profiles
    STUDENT ||--o{ GUARDIAN_BINDING : bound
    USER_ACCOUNT ||--o{ GUARDIAN_BINDING : guards
    STUDENT ||--o{ STUDENT_CONSENT : consents
```

### 2.2 测评与档案

```mermaid
erDiagram
    INSTRUMENT ||--o{ INSTRUMENT_ITEM : contains
    INSTRUMENT ||--o{ ASSESSMENT_TASK : used_by
    ASSESSMENT_TASK ||--o{ ASSESSMENT_TASK_TARGET : targets
    STUDENT ||--o{ ASSESSMENT_TASK_TARGET : assigned
    ASSESSMENT_TASK ||--o{ ASSESSMENT_SESSION : generates
    STUDENT ||--o{ ASSESSMENT_SESSION : takes
    ASSESSMENT_SESSION ||--o{ ASSESSMENT_ANSWER : contains
    ASSESSMENT_SESSION ||--o| ASSESSMENT_RESULT : scores
    STUDENT ||--o| STUDENT_PROFILE : owns
    STUDENT ||--o{ STUDENT_EVENT : timeline
    STUDENT ||--o{ MOOD_ENTRY : records
    COURSE_ENROLLMENT ||--o{ PROGRAM_CHECKIN : checks
    ASSESSMENT_RESULT ||--o{ REPORT : explains
```

### 2.3 预警与个案

```mermaid
erDiagram
    ALERT_RULE ||--o{ ALERT : triggers
    STUDENT ||--o{ ALERT : raises
    ALERT ||--o{ ALERT_EVENT : logs
    ALERT ||--o| CASE_FILE : becomes
    CASE_FILE ||--o{ CASE_ACTION : records
    CASE_FILE ||--o{ CASE_MEETING : discusses
    CASE_FILE ||--o{ CASE_REFERRAL : refers
    CASE_FILE ||--o| CRISIS_EVENT : escalates
    CASE_FILE ||--o| SERVICE_ORDER : orders
    ALERT ||--o{ DUTY_ESCALATION : notifies
    ALERT ||--o| HELP_REQUEST : answers
    STUDENT ||--o{ TEACHER_REPORT : reported
    TEACHER_REPORT ||--o| ALERT : raises
    BREAK_GLASS_GRANT ||--o{ ANONYMOUS_LETTER : unlocks
    ANONYMOUS_LETTER ||--o{ LETTER_REPLY : replies
```

### 2.4 咨询与履约

```mermaid
erDiagram
    PROVIDER_ORG ||--o{ COUNSELOR : employs
    COUNSELOR ||--o{ COUNSELOR_QUALIFICATION : holds
    COUNSELOR ||--o{ COUNSELOR_AVAILABILITY : schedules
    SERVICE_ORDER ||--o{ APPOINTMENT : books
    SERVICE_ORDER ||--o{ SERVICE_SESSION : delivers
    SERVICE_SESSION ||--o{ SESSION_NOTE : documents
    SERVICE_SESSION ||--o| SERVICE_METERING : meters
    SERVICE_ORDER ||--o{ FOLLOW_UP : follows
    SERVICE_ORDER ||--o{ COMPLAINT : receives
    SERVICE_ORDER ||--o{ QUALITY_REVIEW : reviews
    COUNSELOR ||--o{ SUPERVISION_RECORD : supervises
```

### 2.5 内容、通知、AI 与审计

```mermaid
erDiagram
    CONTENT ||--o{ CONTENT_RELEASE : versions
    CONTENT_RELEASE ||--o{ CONTENT_REVIEW : reviews
    CONTENT ||--o{ CONTENT_ASSET : contains
    CONTENT ||--o{ COURSE_ENROLLMENT : enrolls
    NOTIFICATION_TEMPLATE ||--o{ NOTIFICATION : renders
    NOTIFICATION ||--o{ NOTIFICATION_DELIVERY : delivers
    MESSAGE_THREAD ||--o{ MESSAGE : contains
    AI_CAPABILITY ||--o{ AI_RELEASE : publishes
    AI_CONVERSATION ||--o{ AI_MESSAGE : contains
    AI_CONVERSATION ||--o{ VIDEO_SESSION : starts
    VIDEO_SESSION ||--o{ MULTIMODAL_SIGNAL : emits
    VIDEO_SESSION ||--o{ SESSION_CLIP : records
    TENANT ||--o{ AI_USAGE_DAILY : consumes
    APPROVAL_REQUEST ||--o| REPORT_EXPORT : approves
    TENANT ||--o{ SUBMISSION : submits
    TENANT ||--o{ POLICY_TASK : issues
    TENANT ||--o{ DISTRICT_SUPERVISION : supervises
```

---

## 3. 表清单

### 3.1 租户与身份

| 表 | 用途 | 关键列 | 索引与约束 |
|---|---|---|---|
| `tenant` | 平台、区县、学校、机构租户 | `parent_id`、`type`、`code`、`status` | `uq_tenant_type_code`；`idx_tenant_parent` |
| `tenant_key` | 租户信封密钥与轮换 | `purpose`、`algorithm`、`public_key`、`private_key_ref` | `idx_tenant_key_active`；私钥仅存 KMS 引用 |
| `org_unit` | 组织树：区县、学校、年级、班级 | `parent_id`、`type`、`path`、`depth` | `uq_org_code`；`idx_org_path`（前缀查询） |
| `user_account` | 自然人账号 | `phone_hash`、`phone_enc`、`password_hash`、`status` | `uq_user_phone`；`uq_user_login` |
| `user_identity` | 微信、SSO、企微等外部身份 | `provider`、`external_id`、`union_id` | `uq_identity_provider` |
| `role` | 系统角色模板与租户自定义角色 | `code`、`scope_type`、`is_system` | 系统角色 `code` 唯一 |
| `permission` | 权限码字典 | `code`、`domain` | 主键 `code` |
| `role_permission` | 角色与权限映射 | `role_id`、`permission_code` | 复合主键 |
| `user_role` | 账号在组织内的角色与数据范围 | `user_id`、`role_id`、`org_unit_id`、`data_scope` | 活动角色唯一；`idx_user_role_user` |
| `student` | 学生主数据 | `student_no_hash`、`name_enc`、`school_id`、`org_unit_id` | `uq_student_no`；`idx_student_org` |
| `staff_profile` | 教职工扩展信息 | `user_id`、`school_id`、`title` | `uq_staff_user` |
| `guardian_binding` | 家长与学生的亲子绑定 | `student_id`、`guardian_user_id`、`status` | 有效绑定唯一 |
| `student_consent` | 监护人授权与撤回 | `consent_type`、`policy_version`、`status` | `idx_consent_student` |

### 3.2 测评与档案

| 表 | 用途 | 关键列 | 索引与约束 |
|---|---|---|---|
| `instrument` | 量表定义、六板块分类与计分规则 | `code`、`version`、`category`、`domains`、`scoring_rule`、`norm` | `uq_instrument_code_version`；`idx_instrument_category`；`idx_instrument_domains` |
| `instrument_item` | 题目、选项与限时 | `instrument_id`、`seq`、`dimension`、`time_limit_sec` | `uq_item_seq` |
| `assessment_task` | 普查与日常测评任务 | `scope`、`start_at`、`end_at`、`status` | `idx_task_school_status` |
| `assessment_task_target` | 任务应测名单 | `task_id`、`student_id`、`status` | `uq_task_target` |
| `assessment_session` | 一次作答会话 | `task_id`、`student_id`、`status`、`version` | `uq_session_task_student` |
| `assessment_answer` | 逐题作答 | `session_id`、`item_id`、`raw_value`、`score` | `uq_answer_item` |
| `assessment_result` | 计分结果（不可变） | `session_id`、`risk_level`、`validity` | `uq_result_session` |
| `student_profile` | 一生一档概要、数据中心与形象配置 | `risk_level`、`tags`、`summary_enc`、`avatar_config` | `uq_profile_student` |
| `student_event` | 档案时间轴事件索引与完整性校验 | `student_id`、`event_type`、`ref_id`、`source_version`、`payload_hash` | `idx_event_student_time` |
| `report` | 分角色报告快照 | `subject_type`、`subject_id`、`audience` | `idx_report_subject` |

### 3.3 预警与个案

| 表 | 用途 | 关键列 | 索引与约束 |
|---|---|---|---|
| `alert_rule` | 预警规则与阈值 | `source`、`level`、`condition` | `uq_alert_rule_code` |
| `alert` | 预警主记录 | `level`、`status`、`dedup_key`、`sla_due_at` | 活动预警去重；`idx_alert_queue` |
| `alert_event` | 预警状态流水（只追加） | `alert_id`、`action`、`from_status` | `idx_alert_event_alert` |
| `help_request` | 一键求助与进度 | `alert_id`、`scene`、`status`、`anonymous` | `uq_help_alert`；`idx_help_school_status` |
| `teacher_report` | 教师一键上报 | `student_id`、`category`、`status`、`alert_id` | `idx_teacher_report_school` |
| `case_file` | 个案主记录 | `status`、`owner_user_id`、`confidentiality` | `idx_case_school_status` |
| `case_action` | 处置台账（只追加） | `case_id`、`action_type`、`content_enc` | `idx_case_action_case` |
| `case_meeting` | 个案会商 | `case_id`、`scheduled_at`、`participants` | `idx_meeting_case` |
| `case_referral` | 机构与医疗转介 | `target_type`、`org_id`、`status` | `idx_referral_case` |
| `crisis_event` | 危机事件与区县上报 | `level`、`reported_at`、`status` | `idx_crisis_district_time` |
| `duty_roster` | 7×24 值守排班 | `roster_date`、`shift`、`user_id` | `uq_roster_slot` |
| `duty_escalation` | 升级触达记录 | `alert_id`、`channel`、`sent_at` | `idx_escalation_alert` |
| `anonymous_letter` | 匿名信箱与回信 SLA | `risk_level`、`status`、`assignee_id`、`first_reply_due_at`、`last_reply_at`、`closed_at`、`break_glass` | `idx_letter_school_status`；`idx_letter_assignee` |
| `letter_reply` | 信箱回信 | `letter_id`、`author_id`、`content_enc` | `idx_letter_reply_letter` |
| `break_glass_grant` | 破例与审批授权 | `subject_type`、`expires_at`、`status` | `idx_glass_subject` |

### 3.4 咨询与履约

| 表 | 用途 | 关键列 | 索引与约束 |
|---|---|---|---|
| `provider_org` | 入驻机构 | `credit_code`、`license_no`、`status` | `uq_provider_credit` |
| `counselor` | 咨询师 | `org_id`、`user_id`、`status`、`specialties` | `uq_counselor_user` |
| `counselor_qualification` | 资质与有效期 | `counselor_id`、`valid_to`、`status` | `idx_qualification_expiry` |
| `counselor_availability` | 周排班与容量 | `counselor_id`、`weekday`、`mode` | `idx_availability_counselor` |
| `service_order` | 转介订单 | `status`、`sla_due_at`、`counselor_id`、`student_snapshot` | `idx_order_queue`；`uq_order_case` |
| `appointment` | 预约与改约 | `order_id`、`scheduled_at`、`status` | `idx_appointment_counselor_time` |
| `service_session` | 单次履约 | `order_id`、`seq`、`status` | `uq_session_seq` |
| `session_note` | 咨询记录（L4 密文） | `session_id`、`content_cipher`、`risk_level` | `idx_note_session`；不可更新 |
| `follow_up` | 结案回访 | `order_id`、`due_at`、`status` | `idx_followup_due` |
| `complaint` | 投诉与处理 | `order_id`、`status`、`sla_due_at` | `idx_complaint_status` |
| `supervision_record` | 督导记录 | `counselor_id`、`supervisor_id` | `idx_supervision_counselor` |
| `service_metering` | 服务计量（不结算） | `order_id`、`minutes`、`modality` | `idx_metering_tenant_time` |

### 3.5 内容与知识

| 表 | 用途 | 关键列 | 索引与约束 |
|---|---|---|---|
| `content` | 内容主记录 | `type`、`age_min`、`age_max`、`status` | `idx_content_status_type`；`idx_content_tags` |
| `content_release` | 冻结版本 | `content_id`、`version`、`body_hash` | `uq_release_version` |
| `content_review` | 审核记录 | `release_id`、`result`、`reviewer_id` | `idx_review_release` |
| `content_asset` | 图片、音频、视频、附件与转码状态 | `content_id`、`object_key`、`cover_key`、`manifest_key`、`transcript`、`transcode_status` | `idx_asset_content`；`idx_asset_transcode` |
| `resource_directory` | 医院、机构、热线地图 | `district_id`、`type`、`phone` | `idx_resource_region` |
| `course_enrollment` | 课程与练习报名 | `user_id`、`content_id`、`progress` | `uq_enrollment_user_content` |
| `mood_entry` | 情绪日记 | `student_id`、`mood`、`recorded_at` | `idx_mood_student_time` |
| `program_checkin` | 自助练习打卡 | `enrollment_id`、`checkin_date`、`content` | `uq_checkin_day` |

### 3.6 通知、消息与 AI

| 表 | 用途 | 关键列 | 索引与约束 |
|---|---|---|---|
| `notification_template` | 通道模板 | `code`、`channel`、`severity` | `uq_template_code_channel` |
| `notification` | 通知实例 | `recipient_user_id`、`status`、`dedup_key` | `idx_notification_inbox`；`uq_notification_dedup` |
| `notification_delivery` | 通道回执与重试 | `notification_id`、`channel`、`status` | `idx_delivery_notification` |
| `message_thread` | 家校沟通会话 | `student_id`、`type`、`last_message_at` | `idx_thread_school_time` |
| `message` | 沟通消息（按月分区） | `thread_id`、`sender_id`、`content_enc` | `idx_message_thread_time` |
| `ai_conversation` | AI 会话 | `user_id`、`capability_key`、`release_id` | `idx_ai_conv_user_time` |
| `ai_message` | 对话消息（按月分区，含语音引用） | `conversation_id`、`seq`、`content_enc`、`modality`、`audio_ref`、`audio_duration_ms` | `idx_ai_message_conv_seq` |
| `video_session` | 视频咨询会话与采集质量 | `conversation_id`、`student_id`、`consent_id`、`capture_mode`、`status` | `idx_video_session_student_time` |
| `multimodal_signal` | 端侧派生的时间窗特征 | `video_session_id`、`channel`、`feature_code`、`value_num`、`confidence` | `uq_signal_window`；`idx_signal_session_time` |
| `session_clip` | 单独授权的短片段与留存 | `video_session_id`、`consent_id`、`purpose`、`object_key`、`retention_until` | `uq_clip_object`；`idx_clip_retention` |
| `ai_capability` | 能力键登记 | `key`、`status` | 主键 `key` |
| `ai_release` | 能力发布物 | `capability_key`、`version`、`status` | `uq_ai_release_version` |
| `ai_usage_daily` | 按租户与能力的日用量 | `day`、`calls`、`tokens_in`、`cost` | `uq_usage_day` |
| `tenant_ai_policy` | 租户能力开关与配额 | `tenant_id`、`capability_key`、`daily_quota` | 复合主键 |

### 3.7 运营、集成与审计

| 表 | 用途 | 关键列 | 索引与约束 |
|---|---|---|---|
| `metric_snapshot` | 报表快照 | `metric_code`、`period_start`、`value` | `uq_metric_scope_period` |
| `report_export` | 导出任务与文件 | `resource`、`status`、`expires_at` | `idx_export_tenant_time` |
| `approval_request` | 导出、破例、资质审批 | `type`、`subject_id`、`status` | `idx_approval_status` |
| `audit_log` | 全量审计（按月分区） | `actor_id`、`action`、`resource_id` | `idx_audit_tenant_time`；不可更新 |
| `integration_account` | 教育云、微信、短信配置 | `provider`、`status` | `uq_integration_provider` |
| `integration_sync_log` | 同步游标与结果 | `integration_id`、`cursor`、`status` | `idx_sync_integration_time` |
| `outbox_event` | 事务消息发件箱 | `event_type`、`status`、`available_at` | `idx_outbox_pending` |
| `import_job` | 名册导入与组织同步任务 | `job_type`、`status`、`errors` | `idx_import_tenant_time` |
| `submission` | 学校向区县上报 | `type`、`period_start`、`status` | `idx_submission_school`；`idx_submission_district` |
| `district_supervision` | 区县督办 | `school_id`、`due_at`、`status` | `idx_supervision_school_status` |
| `policy_task` | 区县政策任务与专项 | `scope`、`due_at`、`status` | `idx_policy_task_district` |
| `quality_review` | SLA 与质控抽查 | `order_id`、`review_type`、`score` | `idx_quality_tenant_time` |

---

## 4. 核心表字段

### 4.1 `tenant`

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | `uuid` | PK | 租户 ID |
| `parent_id` | `uuid` | FK → `tenant.id` | 区县下挂学校；平台与区县为 `NULL` |
| `type` | `tenant_type` | NOT NULL | `platform`、`district`、`school`、`provider` |
| `code` | `text` | NOT NULL | 行政区划码、学校编码或机构编码 |
| `name` | `text` | NOT NULL | 租户名称 |
| `status` | `tenant_status` | NOT NULL | `active`、`suspended`、`closed` |
| `region_code` | `text` |  | 行政区划码 |
| `timezone` | `text` | NOT NULL | 默认 `Asia/Shanghai` |
| `settings` | `jsonb` | NOT NULL | 品牌、量表、流程与开关 |
| `created_at` / `updated_at` | `timestamptz` | NOT NULL | 审计时间 |
| `deleted_at` | `timestamptz` |  | 软删除 |

### 4.2 `org_unit`

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | `uuid` | PK | 组织节点 ID |
| `tenant_id` | `uuid` | FK → `tenant.id` | 所属租户 |
| `parent_id` | `uuid` | FK → `org_unit.id` | 父节点 |
| `type` | `org_type` | NOT NULL | `district`、`school`、`grade`、`class` |
| `code` | `text` | NOT NULL | 组织编码，租户内唯一 |
| `name` | `text` | NOT NULL | 名称 |
| `stage` | `text` |  | `junior`、`senior`、`vocational` |
| `path` | `text` | NOT NULL | 物化路径 `/id/id/`，前缀查询 |
| `depth` | `integer` | NOT NULL | 层级，区县为 0 |
| `sort_order` | `integer` | NOT NULL | 展示顺序 |
| `status` | `org_status` | NOT NULL | `active`、`inactive` |
| `created_at` / `updated_at` | `timestamptz` | NOT NULL | 审计时间 |

### 4.3 `user_account`

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | `uuid` | PK | 账号 ID |
| `tenant_id` | `uuid` | FK → `tenant.id` | 所属租户 |
| `login_name` | `text` |  | 管理端登录名，租户内唯一 |
| `phone_hash` | `bytea` |  | HMAC-SHA256，用于登录检索 |
| `phone_enc` | `bytea` |  | 手机号密文 |
| `password_hash` | `text` |  | Argon2id；SSO 账号可为空 |
| `display_name` | `text` | NOT NULL | 显示名 |
| `status` | `account_status` | NOT NULL | `invited`、`active`、`disabled`、`locked` |
| `mfa_enabled` | `boolean` | NOT NULL | 是否启用双因素 |
| `last_login_at` | `timestamptz` |  | 最近登录 |
| `failed_attempts` | `integer` | NOT NULL | 连续失败次数 |
| `locked_until` | `timestamptz` |  | 锁定截止 |
| `created_at` / `updated_at` | `timestamptz` | NOT NULL | 审计时间 |
| `deleted_at` | `timestamptz` |  | 软删除 |

### 4.4 `student`

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | `uuid` | PK | 学生 ID |
| `tenant_id` | `uuid` | FK → `tenant.id` | 学校租户 |
| `school_id` | `uuid` | FK → `tenant.id` | 学校租户，冗余便于范围过滤 |
| `org_unit_id` | `uuid` | FK → `org_unit.id` | 当前班级节点 |
| `user_id` | `uuid` | FK → `user_account.id` | 可空；零注册学生无账号 |
| `student_no_hash` | `bytea` |  | 学籍号 HMAC |
| `student_no_enc` | `bytea` |  | 学籍号密文 |
| `name_hash` | `bytea` |  | 姓名 SHA-256，用于班级码登录精确匹配；生产可升级为带租户密钥的 HMAC |
| `name_enc` | `bytea` |  | 姓名密文 |
| `name_masked` | `text` |  | 脱敏显示名，如「林*满」 |
| `gender` | `gender_type` |  | `male`、`female`、`unknown` |
| `birth_date` | `date` |  | 出生日期，仅用于学段校验 |
| `enrollment_year` | `integer` |  | 入学年份 |
| `status` | `student_status` | NOT NULL | `active`、`transferred`、`graduated` |
| `created_at` / `updated_at` | `timestamptz` | NOT NULL | 审计时间 |
| `deleted_at` | `timestamptz` |  | 软删除 |

班级码零注册登录在 `student` 与 `tenant` 启用 RLS 的前提下，通过 `0002_class_code_lookup.sql` 中的
`app.resolve_class_code(school_code, class_code, name_hash)` 受控查询完成。该函数以 `SECURITY DEFINER`
仅返回登录与任务所需字段，调用方仍需校验任务时间窗、同名冲突与设备风险。

### 4.5 `student_consent`

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | `uuid` | PK | 授权 ID |
| `tenant_id` | `uuid` | FK → `tenant.id` | 学校租户 |
| `student_id` | `uuid` | FK → `student.id` | 学生 |
| `guardian_user_id` | `uuid` | FK → `user_account.id` | 14 岁以上本人签署时为空 |
| `consent_type` | `consent_type` | NOT NULL | `assessment`、`ai_dialog`、`counseling`、`data_export`、`video_capture`、`video_recording` |
| `policy_version` | `text` | NOT NULL | 授权书版本 |
| `status` | `consent_status` | NOT NULL | `pending`、`signed`、`revoked`、`expired` |
| `granted_at` | `timestamptz` |  | 签署时间 |
| `revoked_at` | `timestamptz` |  | 撤回时间 |
| `expires_at` | `timestamptz` |  | 授权到期时间；视频采集按会话或学期到期 |
| `scope` | `jsonb` | NOT NULL | 采集通道、用途、留存天数、是否允许片段上传 |
| `evidence` | `jsonb` | NOT NULL | 签署方式、IP 摘要、文件 ID |
| `created_at` / `updated_at` | `timestamptz` | NOT NULL | 审计时间 |

### 4.6 `assessment_session`

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | `uuid` | PK | 作答会话 |
| `tenant_id` | `uuid` | FK → `tenant.id` | 学校租户 |
| `task_id` | `uuid` | FK → `assessment_task.id` | 测评任务 |
| `student_id` | `uuid` | FK → `student.id` | 学生 |
| `status` | `session_status` | NOT NULL | `in_progress`、`submitted`、`scoring`、`scored`、`abandoned` |
| `started_at` | `timestamptz` | NOT NULL | 开始时间 |
| `submitted_at` | `timestamptz` |  | 提交时间 |
| `duration_seconds` | `integer` |  | 作答时长 |
| `validity` | `jsonb` |  | 效度标记：极速、规律、缺答 |
| `device_fingerprint` | `text` |  | 设备指纹摘要 |
| `ip_hash` | `bytea` |  | IP HMAC |
| `version` | `integer` | NOT NULL | 乐观锁 |
| `created_at` / `updated_at` | `timestamptz` | NOT NULL | 审计时间 |

### 4.7 `assessment_result`

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | `uuid` | PK | 结果 ID |
| `tenant_id` | `uuid` | FK → `tenant.id` | 学校租户 |
| `session_id` | `uuid` | FK → `assessment_session.id` | 唯一，一次会话一条结果 |
| `instrument_id` | `uuid` | FK → `instrument.id` | 量表 |
| `total_score` | `numeric(8,2)` |  | 总分 |
| `dimension_scores` | `jsonb` | NOT NULL | 维度分与常模分 |
| `risk_level` | `risk_level` | NOT NULL | `green`、`yellow`、`orange`、`red` |
| `validity` | `jsonb` | NOT NULL | 效度结论 |
| `scoring_version` | `text` | NOT NULL | 计分规则版本 |
| `scored_at` | `timestamptz` | NOT NULL | 计分时间 |
| `created_at` | `timestamptz` | NOT NULL | 写入时间 |

### 4.8 `alert`

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | `uuid` | PK | 预警 ID |
| `tenant_id` | `uuid` | FK → `tenant.id` | 学校租户 |
| `school_id` | `uuid` | FK → `tenant.id` | 学校 |
| `student_id` | `uuid` | FK → `student.id` | 学生；匿名求助可为空 |
| `source` | `alert_source` | NOT NULL | `assessment`、`dialog`、`teacher_report`、`help_request`、`absence`、`letter` |
| `rule_id` | `uuid` | FK → `alert_rule.id` | 命中规则 |
| `level` | `alert_level` | NOT NULL | `yellow`、`orange`、`red` |
| `status` | `alert_status` | NOT NULL | `pending_review`、`excluded`、`confirmed`、`escalated`、`closed` |
| `assignee_id` | `uuid` | FK → `user_account.id` | 当前处置人，用于工作台分派与超时升级 |
| `reviewed_at` | `timestamptz` |  | 复核完成时间 |
| `score` | `numeric(6,2)` |  | 风险分 |
| `reasons` | `jsonb` | NOT NULL | 命中原因与证据摘要 |
| `first_detected_at` | `timestamptz` | NOT NULL | 首次发现 |
| `sla_due_at` | `timestamptz` | NOT NULL | 复核截止 |
| `current_case_id` | `uuid` | FK → `case_file.id` | 关联个案 |
| `dedup_key` | `text` |  | 去重键：学生 + 来源 + 时间窗 |
| `version` | `integer` | NOT NULL | 乐观锁 |
| `created_at` / `updated_at` | `timestamptz` | NOT NULL | 审计时间 |

### 4.9 `case_file`

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | `uuid` | PK | 个案 ID |
| `tenant_id` | `uuid` | FK → `tenant.id` | 学校租户 |
| `school_id` | `uuid` | FK → `tenant.id` | 学校 |
| `student_id` | `uuid` | FK → `student.id` | 学生 |
| `alert_id` | `uuid` | FK → `alert.id` | 来源预警，唯一 |
| `level` | `alert_level` | NOT NULL | 当前风险等级 |
| `status` | `case_status` | NOT NULL | `self_help`、`retest`、`referred_org`、`referred_medical`、`serving`、`follow_up`、`closed` |
| `owner_user_id` | `uuid` | FK → `user_account.id` | 当前责任人 |
| `opened_at` | `timestamptz` | NOT NULL | 建案时间 |
| `closed_at` | `timestamptz` |  | 结案时间 |
| `closure_reason` | `text` |  | 结案原因 |
| `confidentiality` | `text` | NOT NULL | `standard`、`restricted` |
| `version` | `integer` | NOT NULL | 乐观锁 |
| `created_at` / `updated_at` | `timestamptz` | NOT NULL | 审计时间 |

### 4.10 `service_order`

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | `uuid` | PK | 订单 ID |
| `tenant_id` | `uuid` | FK → `tenant.id` | 学校租户 |
| `school_id` | `uuid` | FK → `tenant.id` | 学校 |
| `case_id` | `uuid` | FK → `case_file.id` | 唯一，一个案一单 |
| `student_id` | `uuid` | FK → `student.id` | 学生 |
| `org_id` | `uuid` | FK → `provider_org.id` | 承接机构 |
| `counselor_id` | `uuid` | FK → `counselor.id` | 接单咨询师 |
| `source` | `text` | NOT NULL | `smart_match`、`manual`、`parent_booking` |
| `problem_type` | `text[]` | NOT NULL | 问题类型标签 |
| `student_snapshot` | `jsonb` | NOT NULL | 提供给机构的必要信息：年龄段、性别、风险等级、禁忌事项，不含身份与测评明细 |
| `match_evidence` | `jsonb` | NOT NULL | 智能分类输出的分流建议与依据，人工可覆盖 |
| `risk_level` | `risk_level` | NOT NULL | 下单时风险 |
| `status` | `order_status` | NOT NULL | 见状态机 |
| `priority` | `order_priority` | NOT NULL | `normal`、`high`、`urgent` |
| `sla_due_at` | `timestamptz` | NOT NULL | 派单截止 |
| `accepted_at` | `timestamptz` |  | 接单时间 |
| `closed_at` | `timestamptz` |  | 结案时间 |
| `version` | `integer` | NOT NULL | 乐观锁 |
| `created_at` / `updated_at` | `timestamptz` | NOT NULL | 审计时间 |

### 4.11 `session_note`

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | `uuid` | PK | 记录 ID |
| `tenant_id` | `uuid` | FK → `tenant.id` | 学校租户 |
| `session_id` | `uuid` | FK → `service_session.id` | 履约会话 |
| `author_id` | `uuid` | FK → `user_account.id` | 咨询师 |
| `note_type` | `text` | NOT NULL | `soap`、`dap`、`free` |
| `content_cipher` | `bytea` | NOT NULL | AES-256-GCM 密文 |
| `content_dek_id` | `text` | NOT NULL | 信封密钥引用 |
| `content_hash` | `bytea` | NOT NULL | 密文摘要，用于完整性校验 |
| `risk_level` | `alert_level` |  | 结构化风险等级，便于不含明文检索 |
| `locked_at` | `timestamptz` | NOT NULL | 写入即锁定 |
| `created_at` | `timestamptz` | NOT NULL | 写入时间 |

### 4.12 `audit_log`

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | `uuid` |  | 日志 ID |
| `tenant_id` | `uuid` | NOT NULL | 所属租户 |
| `actor_id` | `uuid` |  | 操作人 |
| `actor_role` | `text` |  | 活动角色 |
| `terminal` | `text` | NOT NULL | `s1`–`s6`、`open` |
| `action` | `text` | NOT NULL | 如 `alert.review`、`export.download` |
| `resource_type` | `text` | NOT NULL | 资源类型 |
| `resource_id` | `uuid` |  | 资源 ID |
| `before_digest` | `bytea` |  | 变更前摘要 |
| `after_digest` | `bytea` |  | 变更后摘要 |
| `ip_hash` | `bytea` |  | IP HMAC |
| `ua` | `text` |  | 客户端 UA |
| `trace_id` | `text` |  | 链路 ID |
| `access_reason` | `text` |  | L3/L4 访问理由 |
| `created_at` | `timestamptz` | NOT NULL | 分区键 |

分区主键为 `(id, created_at)`；表只允许 `INSERT` 与 `SELECT`。

### 4.13 `video_session` / `multimodal_signal` / `session_clip`

**`video_session`**

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | `uuid` | PK | 视频会话 ID |
| `tenant_id` | `uuid` | FK → `tenant.id` | 学校租户 |
| `conversation_id` | `uuid` | FK → `ai_conversation.id` | 关联 AI 对话 |
| `student_id` | `uuid` | FK → `student.id` | 学生 |
| `consent_id` | `uuid` | FK → `student_consent.id` | 视频采集授权，可空表示仅语音 |
| `render_mode` | `text` | NOT NULL | v1 固定 `client_avatar` |
| `capture_mode` | `capture_mode` | NOT NULL | `off`、`on_device`、`clip_upload` |
| `status` | `video_session_status` | NOT NULL | `active`、`ended`、`failed` |
| `client_platform` | `text` |  | iOS/Android/Web 与版本 |
| `avatar_model_version` | `text` |  | 端侧形象模型版本 |
| `vision_model_version` | `text` |  | 端侧视觉模型版本 |
| `quality` | `jsonb` | NOT NULL | 帧率、丢帧、光照、人脸可见率 |
| `analysis_status` | `text` | NOT NULL | `pending`、`processing`、`ready`、`failed` |
| `started_at` / `ended_at` | `timestamptz` |  | 会话起止 |
| `created_at` / `updated_at` | `timestamptz` | NOT NULL | 审计时间 |

**`multimodal_signal`**

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | `uuid` | PK | 信号 ID |
| `tenant_id` | `uuid` | FK → `tenant.id` | 学校租户 |
| `video_session_id` | `uuid` | FK → `video_session.id` | 视频会话 |
| `channel` | `multimodal_channel` | NOT NULL | `face`、`voice`、`behavior` |
| `feature_code` | `text` | NOT NULL | 白名单特征码 |
| `window_start` / `window_end` | `timestamptz` | NOT NULL | 聚合时间窗 |
| `value_num` / `value_text` | `numeric` / `text` | 二选一 | 特征值 |
| `confidence` / `quality` | `numeric(5,4)` | 0–1 | 置信度与采集质量 |
| `model_name` / `model_version` | `text` |  | 端侧或服务端模型标识 |
| `on_device` | `boolean` | NOT NULL | 是否端侧计算 |
| `raw_uploaded` | `boolean` | NOT NULL | 是否包含原始帧，默认 false |
| `created_at` | `timestamptz` | NOT NULL | 写入时间 |

**`session_clip`**

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| `id` | `uuid` | PK | 片段 ID |
| `tenant_id` | `uuid` | FK → `tenant.id` | 学校租户 |
| `video_session_id` | `uuid` | FK → `video_session.id` | 视频会话 |
| `consent_id` | `uuid` | FK → `student_consent.id` | `video_recording` 授权 |
| `purpose` | `text` | NOT NULL | `risk_review`、`quality_review`、`student_review` |
| `object_key` | `text` | UNIQUE | 对象存储键，禁止裸桶访问 |
| `duration_seconds` | `integer` | 5–60 | 片段时长 |
| `byte_size` | `bigint` |  | 文件大小 |
| `sha256` | `bytea` |  | 完整性校验 |
| `status` | `session_clip_status` | NOT NULL | `uploaded`、`scanned`、`deleted` |
| `retention_until` | `timestamptz` | NOT NULL | 到期自动删除 |
| `created_at` / `deleted_at` | `timestamptz` |  | 上传与删除时间 |

---

## 5. 多租户与 RLS

### 5.1 租户层级

```mermaid
flowchart TD
    P["平台租户 platform"] --> D["区县租户 district"]
    D --> S1["学校租户 school A"]
    D --> S2["学校租户 school B"]
    P --> O["机构租户 provider"]
```

- 学校是数据归属主体，测评、预警、个案、订单的 `tenant_id` 均为学校租户。
- 区县租户不复制学校明细，通过 `app.tenant_scope = 'district'` 读取子租户数据。
- 机构租户独立于教育租户，只能看到被派单的订单与必要信息。
- 平台租户用于运营账号与全局配置，不能作为业务数据归属。

### 5.2 会话变量

```sql
SET LOCAL app.tenant_id = '0193a0c4-...';
SET LOCAL app.tenant_scope = 'school';
SET LOCAL app.actor_id = '0193f2c1-...';
```

`app.tenant_scope` 取值 `self`、`class`、`school`、`district`、`org`、`platform`，由鉴权中间件在事务内设置，事务结束即失效。

### 5.3 策略函数

```sql
CREATE FUNCTION app.current_tenant() RETURNS uuid
LANGUAGE sql STABLE AS $$
  SELECT nullif(current_setting('app.tenant_id', true), '')::uuid
$$;

CREATE FUNCTION app.tenant_scope() RETURNS text
LANGUAGE sql STABLE AS $$
  SELECT coalesce(nullif(current_setting('app.tenant_scope', true), ''), 'self')
$$;

CREATE FUNCTION app.can_access_tenant(target uuid) RETURNS boolean
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = app, pg_temp AS $$
  SELECT target = app.current_tenant()
      OR (app.tenant_scope() = 'district'
          AND EXISTS (
            SELECT 1 FROM app.tenant ct
            WHERE ct.id = app.current_tenant() AND ct.type = 'district'
          )
          AND EXISTS (
            SELECT 1 FROM app.tenant t
            WHERE t.id = target AND t.parent_id = app.current_tenant()
          ))
$$;
```

### 5.4 策略示例

```sql
ALTER TABLE app.student ENABLE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON app.student
  USING (app.can_access_tenant(tenant_id))
  WITH CHECK (app.can_access_tenant(tenant_id));
```

- 所有含 `tenant_id NOT NULL` 的业务表由迁移脚本统一启用 RLS，避免漏表。
- `tenant_id` 可空的全局配置表（`instrument`、`content`、`alert_rule`、`notification_template`）策略为 `tenant_id IS NULL OR app.can_access_tenant(tenant_id)`。
- `tenant` 表策略为 `app.can_access_tenant(id)`，区县可见自身与直属学校。
- 平台运营使用 `noopsy_platform` 连接，绕过 RLS；每次跨租户查询必须写入 `audit_log`。
- 应用层仍保留 `tenant_id` 条件，RLS 作为第二道防线，不替代业务校验。

### 5.5 机构侧的跨租户访问

订单与履约数据归属学校租户，机构不能因此失去访问能力。除租户策略外，机构相关表追加按 `org_id` 判定的访问策略：

```sql
CREATE POLICY provider_order_access ON app.service_order
  USING (EXISTS (
    SELECT 1 FROM app.provider_org po
    WHERE po.id = org_id AND po.tenant_id = app.current_tenant()
  ))
  WITH CHECK (EXISTS (
    SELECT 1 FROM app.provider_org po
    WHERE po.id = org_id AND po.tenant_id = app.current_tenant()
  ));

CREATE POLICY provider_access ON app.appointment
  USING (EXISTS (
    SELECT 1 FROM app.service_order o
    JOIN app.provider_org po ON po.id = o.org_id
    WHERE o.id = order_id AND po.tenant_id = app.current_tenant()
  ))
  WITH CHECK (EXISTS (
    SELECT 1 FROM app.service_order o
    JOIN app.provider_org po ON po.id = o.org_id
    WHERE o.id = order_id AND po.tenant_id = app.current_tenant()
  ));
```

| 表 | 机构访问条件 | 说明 |
|---|---|---|
| `service_order` | `org_id` 所属机构的 `tenant_id = 当前租户` | 接单、履约与结案 |
| `appointment`、`service_session`、`follow_up`、`complaint` | 关联订单的机构归属当前租户 | 排期与履约 |
| `session_note` | 关联会话所属订单的机构归属当前租户 | 咨询记录写入 |
| `service_metering` | `org_id` 所属机构的 `tenant_id = 当前租户` | 服务计量 |
| `case_referral` | `org_id` 所属机构的 `tenant_id = 当前租户` | 机构接收转介 |

机构不需要读取 `student` 表：订单写入时固化 `student_snapshot`，只含年龄段、性别、风险等级与禁忌事项。学校与家长也不会读取机构的资质材料，资质审核由 S6 使用平台账号完成。

机构目录通过只读策略开放：

```sql
CREATE POLICY directory_read ON app.provider_org
  FOR SELECT USING (status = 'active');

CREATE POLICY directory_read ON app.counselor
  FOR SELECT USING (status = 'active');
```

家长与学校只能看到处于 `active` 的机构、咨询师与可约时段；资质证书、证件号与审核意见仍受租户隔离。

### 5.6 越权防护

1. 请求中的 `tenant_id` 一律忽略，服务端从会话取值。
2. 任何按 ID 查询的单条资源都必须同时匹配 `tenant_id`，禁止「先查后判」。
3. 数据范围在 SQL 层收敛：班主任附加 `org_unit_id` 条件，心理老师附加 `school_id` 条件。
4. 统计接口使用聚合视图，样本量 <10 的单元格抑制返回。
5. 集成与导出使用独立数据库账号，只授予所需表与列。

---

## 6. 关键设计

### 6.1 组织树与学籍

- `org_unit.path` 存物化路径（如 `/district/school/grade/class/`），子树查询用 `path LIKE :prefix || '%'`，配合 `text_pattern_ops` 索引。
- 组织节点迁移（分班、升学）只改 `parent_id` 与 `path`，历史测评与个案保留原 `org_unit_id` 快照。
- 学生以 `student_no_hash` 为稳定锚点，姓名与学籍号均为密文；精确检索走 HMAC，模糊检索限定班级范围后在应用层解密。
- 转学不迁移 `tenant_id`：原校数据保留，新校建立新学生记录并关联 `transfer_ref`，跨校档案迁移需双方授权。
- 毕业归档将 `status` 置为 `graduated`，数据保留 3 年后进入冷归档。

### 6.2 测评与计分

- 量表 `instrument` 全局共享，租户可选择与启用；`instrument_item` 不随作答复制。
- `assessment_session` 一次任务一生一条；断点续答只更新答案，不新建会话。
- 答案按 `(session_id, item_id)` 唯一，重复保存覆盖分值并更新 `answered_at`。
- 计分在应用层完成，`assessment_result` 只写一次；重算视为新版本，写新结果并保留旧结果供审计。
- 效度结论与风险等级分离：效度差不等于高风险，避免误触发危机链路。
- `student_profile` 是派生缓存，可由事件重放重建，不作为事实来源。

### 6.3 预警去重与升级

- `dedup_key` 由「学生 + 来源 + 5 分钟窗口」生成；活动预警唯一索引阻止重复建单。
- 同一学生 24 小时内同来源再次命中时，累加 `score` 并升级 `level`，不新建预警。
- `sla_due_at` 按等级设定：红色 5 分钟、橙色 2 小时、黄色 24 小时。
- 超时由定时任务写入 `alert_event` 并发送 `alert.escalated`，不依赖用户操作。
- `alert_event` 与 `case_action` 只追加，状态字段在 `alert` / `case_file` 上物化，便于列表查询。

### 6.4 个案与咨询记录加密

- L4 字段使用信封加密：每条记录生成 DEK，AES-256-GCM 加密，DEK 由租户密钥封装后存 KMS。
- 数据库只保存 `content_cipher`、`content_dek_id`、`content_hash`、`key_version`，不保存明文与 DEK 明文。
- `tenant_key` 只保存公钥与 KMS/HSM 的私钥引用，私钥不出硬件；轮换期间旧密钥标记为 `rotating`，到期后置 `retired`。
- `session_note` 独立于 `service_session`，便于单独授权、单独审计与单独归档。
- 督导与合规调阅通过 `break_glass_grant` 或 `approval_request`，限时、限字段、双人复核。
- 密钥轮换采用双密钥并行解密，历史记录不重加密；`key_version` 标识解密密钥版本。
- 备份加密与主库一致，备份恢复演练每季度一次。

### 6.5 内容版本冻结

- `content` 是逻辑对象，`content_release` 是不可变版本；发布后任何修改产生新版本。
- `content_review` 绑定 `release_id`，审核结论与版本一一对应。
- 会话与课程引用 `release_id`，内容更新不影响进行中的课程。
- 下线只改 `content.status` 与版本状态，不删除历史版本，保证可追溯。

### 6.6 通知与消息

- 通知采用「实例 + 多通道投递」模型：`notification` 一条，`notification_delivery` 按通道多条。
- 红色预警强制电话 + 短信双通道，任一通道失败进入重试与人工兜底队列。
- `dedup_key` 防止同一事件重复通知；重试采用指数退避，最多 5 次。
- `message` 按月分区，保存密文与附件引用；已读状态用 `read_by jsonb` 记录用户与时间。
- 站内信与家校沟通分离：前者是系统通知，后者是双人会话，审计口径不同。

### 6.7 AI 会话与用量

- `ai_conversation` 冻结 `capability_key` 与 `release_id`，保证会话内行为一致。
- `ai_message` 保存密文、风险信号、token 与延迟；不保存上游请求头与密钥。
- `ai_usage_daily` 按租户、能力、日期聚合，支撑配额与成本；明细留在 ClickHouse。
- 发布物 `ai_release` 与代码解耦：提示词、参数、输出 schema、评测报告均可追溯。
- 灰度按租户放量，`canary_percent` 控制比例；回滚只切换 `active` 指针。
- L1 渠道健康度、线路延迟与熔断状态由模型网关维护在 Redis 与指标系统，不进入业务主库；`GET /ops/ai/channels` 读取网关快照。

### 6.8 报表与导出

- 实时看板读 `metric_snapshot` 与轻量聚合，不直接扫明细大表。
- 快照按「范围 + 指标 + 周期」唯一，重算覆盖同一周期。
- 导出走 `report_export` 异步任务，字段清单、审批人、接收人、水印与有效期全部留痕。
- 区县导出使用区县公钥重新封装，平台不持有私钥；文件下载使用一次性签名 URL。
- 导出完成后原查询结果不落中间表，临时文件在对象存储加密保存并在过期后删除。
- 阅读、播放、搜索与页面埋点写入 ClickHouse，PostgreSQL 只保留报名、进度、完成状态与导出任务，避免明细事件拖慢业务库。

### 6.9 求助、信箱与自助练习

- `help_request` 与 `alert` 一对一：求助先建单，再由风险规则生成或关联预警；匿名求助允许 `student_id` 为空，但保留 `school_id` 以进入正确值守队列。
- `teacher_report` 是班主任与任课教师的低门槛上报入口，正文与附件加密；命中规则时关联 `alert`，未命中时仍保留记录供心理老师复核。
- 求助进度直接读 `help_request.status`，学生端只展示「已收到、处理中、已安排、已关闭」，不暴露处置人手机号与内部备注。
- 信箱正文与回信均为密文，`letter_reply` 按信件追加；高风险回信必须关联 `break_glass_grant`，否则只能使用模板话术。
- 情绪日记 `mood_entry` 与练习打卡 `program_checkin` 属于学生自填内容，默认仅本人与授权心理老师可见；打卡按「报名 + 日期」唯一，防止重复计入完成率。
- 练习报名复用 `course_enrollment`，`content.type = exercise`；完成率由打卡记录与课程进度共同计算。

### 6.10 区域治理与质控

- `submission` 承载学校向区县的月度统计与危机事件上报，`tenant_id` 为学校、`district_id` 为区县；区县通过 `tenant_scope = 'district'` 读取子租户上报。
- `district_supervision` 由区县创建、学校整改；学校侧策略按 `school_id = 当前租户` 放行，避免学校读取其他学校的督办。
- `policy_task` 是区县下发的专项任务与政策要求，学校按 `parent_id` 只读所属区县的任务；任务执行结果回到 `submission`。
- `quality_review` 记录 SLA、投诉与随机抽查结论，机构可见与本机构订单相关的质控结果，平台可见全量。
- 上报、督办、政策任务的每次状态变化写入 `audit_log`，并产生 `outbox_event` 供通知与报表消费。

### 6.11 短视频、语音与数字人

- 短视频原片、封面、字幕与 HLS 清单统一放对象存储；`content_asset` 只保存 `object_key`、`cover_key`、`subtitle_key`、`manifest_key`、`transcript`、`width/height`、`duration_seconds` 与 `transcode_status`。
- 自适应转码由对象存储媒体处理完成，不在业务服务内建转码集群；上传后置 `pending`，对象存储回调后更新 `ready` 或 `failed`，并发出 `content.asset_ready` 事件。
- `mime` 为 `video/*` 且 `transcode_status = 'ready'` 时必须有 `manifest_key`，由数据库约束兜底，避免播放地址指向空清单。
- 播放使用短时效签名 URL，学生端按内容与租户鉴权后获取 HLS 主清单；CDN 缓存已授权对象，禁止对象存储桶公网直读。
- 视频转写文本写入 `content_asset.transcript`，标题、摘要、标签与转写共同参与检索；v1 使用 PostgreSQL 模糊/全文检索，不引入独立搜索引擎。
- 数字人采用客户端渲染：`student_profile.avatar_config` 保存学生覆盖配置，`tenant.settings.avatar` 保存租户默认形象、音色与开关；服务端只提供 TTS 音频，不生成视频流。
- `ai_message.modality` 区分文字与语音，`audio_ref` 只保存短时效对象引用或 TTS 缓存键，不长期保存音频正文；语音转写文本仍按对话密文规则加密。

### 6.12 视频咨询与多模态信号

- `video_session` 一次视频咨询一行，关联 `ai_conversation`；`render_mode = 'client_avatar'` 表示虚拟人画面在端侧渲染，服务端不保存视频流。
- `multimodal_signal` 只存端侧时间窗聚合特征，不存原始帧、关键点序列或视频正文；`(video_session_id, channel, feature_code, window_start)` 唯一，客户端重试使用 `ON CONFLICT DO NOTHING` 保证幂等。
- 特征码采用白名单（如 `expression_valence`、`gaze_off_ratio`、`head_pose_variance`、`engagement_score`、`response_latency_ms`、`answer_revision_count`、`touch_path_entropy`），未知特征码拒绝写入，避免客户端塞入任意内容。
- `raw_uploaded` 默认 false；如未来引入服务端抽帧，必须单独评审并升级数据分级，不得复用本表存原始帧。
- `session_clip` 只在 `video_recording` 授权下创建，`retention_until` 由租户策略计算（默认 7 天、上限 30 天）；到期任务先删对象再置 `deleted`，删除动作写 `audit_log`。
- 授权撤回触发 `consent.revoked`，消费者立即停用会话并从缓存清除未上传片段；已上传片段按策略提前删除，不能继续用于分析。
- 视频信号只作为风险与摘要的辅助输入，不单独产生红色预警；`ai_message` 仍按文本/语音保存，视频会话通过 `video_session_id` 关联，不把视频帧塞进消息表。

---

## 7. 索引与性能

| 场景 | 索引 | 说明 |
|---|---|---|
| 预警值守队列 | `(tenant_id, level, status, sla_due_at)` 部分索引 | 仅活动预警，红色优先 |
| 个案列表 | `(tenant_id, school_id, status, updated_at DESC)` | 校级工作台 |
| 学生检索 | `(tenant_id, org_unit_id, status)` + `(tenant_id, student_no_hash)` | 班级浏览与精确检索 |
| 测评完成率 | `(task_id, status)` | 按任务统计 |
| 作答读取 | `(session_id, item_id)` 唯一 | 断点恢复 |
| 订单派单 | `(status, priority, sla_due_at)` 部分索引 | 仅待派单与已派单 |
| 预约冲突 | `(counselor_id, scheduled_at)` | 接单锁时段 |
| 通知收件箱 | `(recipient_user_id, status, created_at DESC)` | 未读优先 |
| 审计检索 | `(tenant_id, created_at DESC)` + `(actor_id, created_at DESC)` | 按月分区裁剪 |
| 内容检索 | `(status, type, age_min, age_max)`；`tags` GIN | 年龄与类型过滤 |
| 资源地图 | `(district_id, type, status)` | 区县维度 |
| 同步任务 | `(integration_id, started_at DESC)` | 最近失败排查 |

**约束**

- 单表在线数据超过 5,000 万行再考虑分片；优先分区与归档。
- 列表查询必须带租户与范围条件，禁止全表扫描。
- `jsonb` 字段不建通用 GIN，仅对确有检索需求的 `tags` 建索引。
- 计数类看板走快照；实时计数使用近似值并标注口径。

---

## 8. 分区、留存与归档

### 8.1 分区

| 表 | 分区键 | 粒度 | 原因 |
|---|---|---|---|
| `audit_log` | `created_at` | 月 | 只追加、按时间检索、便于合规保留 |
| `ai_message` | `created_at` | 月 | 量大、按会话与时间读取 |
| `message` | `created_at` | 月 | 家校沟通量大、按会话读取 |

- 分区提前 6 个月创建，默认分区兜底；运维任务每月检查并补建。
- 分区命名 `{table}_{YYYYMM}`；归档使用 `DETACH PARTITION`，不直接删除在线分区。
- 分区表主键包含分区键，例如 `(id, created_at)`；跨分区唯一性由应用与幂等键保证。
- `multimodal_signal` v1 不分区，按月归档并配合 2 年在线留存；单表超过 5 亿行或写入 p95 超过 50 ms 时按 `window_start` 月分区。

### 8.2 留存

| 数据 | 在线保留 | 归档保留 | 说明 |
|---|---|---|---|
| 测评与档案 | 在校 + 毕业 3 年 | 到期后删除 | 监护人授权与撤回记录同步保留 |
| 预警与个案 | 结案后 3 年 | 结案后 10 年 | 危机事件按监管要求延长 |
| 咨询记录 | 结案后 3 年 | 结案后 10 年 | 加密归档，仅合规调阅 |
| 对话与消息 | 2 年 | 3 年 | 高风险会话随个案延长 |
| 多模态信号 | 2 年 | 3 年 | 仅派生特征，随对话/个案归档 |
| 视频片段 | 7 天（上限 30 天） | 不保留 | 到期自动删除，删除动作审计 |
| 审计日志 | 6 个月在线 | 关键操作 3 年 | 导出、破例、权限变更单独归档 |
| 导出文件 | 7 天 | 不保留 | 过期即删除并记录 |

留存策略按合同与法规可配置，删除任务必须可审计、可暂停、可复核。

---

## 9. 约束、触发器与迁移

### 9.1 数据库约束

| 约束 | 实现 |
|---|---|
| 租户隔离 | RLS + 应用条件双保险 |
| 状态合法性 | DOMAIN 约束 + 应用状态机 |
| 版本冲突 | `version` 列 + `UPDATE ... WHERE version = :v` |
| 唯一作答 | `UNIQUE (session_id, item_id)` |
| 一次结果 | `UNIQUE (session_id)` |
| 一个案一单 | `UNIQUE (case_id)` |
| 一次求助一条预警 | `UNIQUE (alert_id)` |
| 每日打卡一次 | `UNIQUE (enrollment_id, checkin_date)` |
| 活动预警去重 | 部分唯一索引 |
| 活动绑定去重 | 部分唯一索引 |
| 审计不可改 | `BEFORE UPDATE OR DELETE` 触发器抛错 |

### 9.2 触发器

- `app.touch_updated_at()`：更新前写入 `updated_at = now()`，由迁移脚本为所有含该列的表自动挂载。
- `app.reject_mutation()`：对 `audit_log`、`alert_event`、`case_action`、`session_note` 拦截更新与删除。
- 业务状态机不在数据库触发器中实现，避免规则分散；数据库只保证字面合法与不可变。

### 9.3 迁移规范

1. 使用序号迁移文件，命名 `NNNN_description.sql`，只前进不回滚；回滚通过补偿迁移完成。
2. 采用 expand → migrate → contract：先加列与索引，再切流量，最后删旧列。
3. 大表加索引使用 `CREATE INDEX CONCURRENTLY`，迁移脚本与事务分离执行。
4. 每个迁移必须可重复执行于空库，并在预发环境跑完整回归。
5. 生产变更前执行 `EXPLAIN` 评估，禁止无超时的高锁表操作。
6. 初始化脚本 `0001_init.sql` 只负责空库建表、约束、索引、RLS 与基础字典。

---

## 10. 数据分级映射

| 级别 | 表与字段 | 存储 | 访问 |
|---|---|---|---|
| L1 公开 | `content`、`content_release`、`resource_directory` | 明文 | 无需授权，按年龄过滤 |
| L2 内部 | `tenant`、`org_unit`、`metric_snapshot`、`notification_template` | 明文 + 租户隔离 | 岗位权限 |
| L3 敏感 | `student`、`user_account`、`assessment_session`、`assessment_result`、`guardian_binding`、`student_consent`、`multimodal_signal` | 姓名/手机号/学籍号加密，HMAC 索引；信号表仅存派生值 | 最小必要 + 数据范围 + 审计 |
| L4 高敏 | `session_note`、`case_action.content_enc`、`anonymous_letter`、`letter_reply`、`help_request.message_enc`、`crisis_event.summary_enc`、`ai_message.content_enc`、`session_clip.object_key`、`tenant_key.private_key_ref` | 信封加密，DEK 与私钥存 KMS/HSM；片段对象加密 | 双人复核 + 限时授权 + 强审计 |

**字段规则**

- 所有 `_enc` 字段为密文，应用层解密，数据库不提供解密函数。
- 所有 `_hash` 字段为 HMAC-SHA256，按租户使用不同 pepper；不可逆。
- 日志、监控、错误上报禁止输出上述字段；仅允许输出 `id`、`trace_id` 与状态。
- 测试与演示环境使用合成数据，不导入真实学生信息。
