export const opsKpis = [
  { label: "活跃租户", value: "42", note: "学校 42 · 区县 3 · 本周 +2", tone: "" },
  { label: "今日 AI 调用", value: "12,486", note: "失败率 0.3% · 首字 p95 1.4s", tone: "" },
  { label: "风险命中", value: "37", note: "转人工 12 · 红色 2", tone: "danger" },
  { label: "值守响应", value: "3.2m", note: "目标 ≤5 分钟 · 达标 100%", tone: "warn" },
];

export const channels = [
  { name: "vendor-a · 主", protocol: "OpenAI 兼容", state: "健康", rate: "99.8%", share: "58%", tone: "green" },
  { name: "vendor-b · 备", protocol: "Anthropic", state: "健康", rate: "99.5%", share: "27%", tone: "green" },
  { name: "vendor-c · 经济", protocol: "DashScope", state: "限流", rate: "97.2%", share: "15%", tone: "orange" },
];

export const funnel = [
  { label: "对话总量", count: "12,486", width: 100 },
  { label: "规则命中", count: "2,246", width: 64 },
  { label: "分类器", count: "1,124", width: 44 },
  { label: "大模型判定", count: "37", width: 20 },
  { label: "转人工", count: "12", width: 10 },
];

export const releases = [
  { capability: "risk.detect.judge", version: "v12", state: "生效", gray: "100%", note: "危机判定主模型" },
  { capability: "dialog.companion", version: "v9", state: "灰度", gray: "30%", note: "陪伴对话，观察中" },
  { capability: "case.summarize", version: "v4", state: "生效", gray: "100%", note: "个案摘要" },
  { capability: "content.safety", version: "v7", state: "生效", gray: "100%", note: "内容安全前置过滤" },
];

export const tenants = [
  { name: "云栖区教育局", type: "区县", region: "浙江 · 杭州", schools: "42", students: "38,420", state: "正常", renewal: "2027-08-31" },
  { name: "云栖实验中学", type: "学校", region: "浙江 · 杭州", schools: "1", students: "2,860", state: "正常", renewal: "2027-08-31" },
  { name: "云栖二中", type: "学校", region: "浙江 · 杭州", schools: "1", students: "2,140", state: "正常", renewal: "2027-08-31" },
  { name: "启航中职", type: "学校", region: "浙江 · 杭州", schools: "1", students: "1,920", state: "试用", renewal: "2027-03-15" },
  { name: "明德中学", type: "学校", region: "江苏 · 南京", schools: "1", students: "1,680", state: "正常", renewal: "2027-07-31" },
  { name: "青禾中学", type: "学校", region: "江苏 · 南京", schools: "1", students: "1,240", state: "欠费提醒", renewal: "2026-12-31" },
];

export const reviewQueue = [
  {
    id: "R-1201",
    title: "练习包 · 考前放松 4 周",
    type: "P1 · AI 生成",
    level: "yellow",
    body: "第 3 周「最坏结果想象」引导语可能强化焦虑，建议改写为「可控性拆解」。",
    action: "退回修改",
  },
  {
    id: "R-1202",
    title: "科普文章 · 如何面对失眠",
    type: "敏感 · 医疗边界",
    level: "orange",
    body: "含药物名称与剂量描述，超出非医疗产品边界，需删除并改为就医建议。",
    action: "退回修改",
  },
  {
    id: "R-1203",
    title: "话术卡 · 发现自伤痕迹",
    type: "高敏 · 双人复核",
    level: "red",
    body: "危机话术需双人复核；当前版本已通过心理专家审核，可放行。",
    action: "通过",
  },
  {
    id: "R-1204",
    title: "家长课堂 · 考后沟通",
    type: "P2 · 人工撰写",
    level: "green",
    body: "内容无敏感表述，引用来源完整，建议通过并加入本周推荐位。",
    action: "通过",
  },
  {
    id: "R-1205",
    title: "测评说明 · 睡眠量表",
    type: "P1 · 授权待确认",
    level: "yellow",
    body: "量表授权文件缺少版本号，补齐前暂缓上线。",
    action: "下架",
  },
  {
    id: "R-1206",
    title: "科普视频 · 如何陪伴低落的朋友",
    type: "P2 · 外部作者",
    level: "green",
    body: "字幕与画面一致，未出现诊断性表述，可通过。",
    action: "通过",
  },
];

export const dutyEvents = [
  {
    id: "E-8831",
    time: "15:28",
    level: "red",
    title: "云栖实验中学 · 红色预警",
    note: "AI 对话命中自伤计划关键词，已自动通知监护人与学校心理老师。",
    timer: "已响应 1m12s",
    state: "处置中",
  },
  {
    id: "E-8829",
    time: "15:06",
    level: "red",
    title: "启航中职 · 红色预警",
    note: "学生一键求助，值守已建立三方通话，等待 120 反馈。",
    timer: "已响应 3m40s",
    state: "处置中",
  },
  {
    id: "E-8824",
    time: "14:52",
    level: "orange",
    title: "滨江中学 · 橙色预警",
    note: "情绪急剧波动，学校心理老师复核中，平台保持 30 分钟回访。",
    timer: "待回访 12m",
    state: "跟进中",
  },
  {
    id: "E-8818",
    time: "13:40",
    level: "orange",
    title: "新城中学 · 橙色预警",
    note: "连续缺勤 3 天并出现消极表达，已安排会商。",
    timer: "会商 16:30",
    state: "已安排",
  },
];

export const onCall = [
  { name: "周值班", role: "平台值守 · 主班", phone: "138****2016", state: "在线" },
  { name: "李督导", role: "心理督导 · 备班", phone: "139****8842", state: "在线" },
  { name: "陈老师", role: "合作机构 · 夜间", phone: "137****6610", state: "19:00 接班" },
];

export const tickets = [
  { id: "T-2412-031", source: "云栖二中", subject: "班主任账号无法查看班级看板", level: "P2", owner: "王工", due: "2 小时", overdue: false },
  { id: "T-2412-029", source: "启航中职", subject: "批量导入学生名单部分失败", level: "P1", owner: "刘工", due: "40 分钟", overdue: false },
  { id: "T-2412-026", source: "明德中学", subject: "希望增加区县口径的导出模板", level: "P3", owner: "产品", due: "3 天", overdue: false },
  { id: "T-2412-021", source: "云栖实验中学", subject: "昨日 22:10 短信通知延迟", level: "P2", owner: "王工", due: "已超时", overdue: true },
  { id: "T-2412-018", source: "青禾中学", subject: "网关证书 30 天后到期提醒", level: "P3", owner: "运维", due: "5 天", overdue: false },
];

export const slaMetrics = [
  { label: "工单首响", value: "8m", note: "目标 ≤ 15 分钟" },
  { label: "平均解决时长", value: "3.4h", note: "目标 ≤ 8 小时" },
  { label: "本周超时", value: "1", note: "已升级至值班负责人" },
  { label: "满意度", value: "4.8", note: "近 30 天 56 条评价" },
];
