export const counselorProfile = {
  name: "李老师",
  org: "云栖心理中心",
  credential: "国家二级心理咨询师 · 从业 8 年",
  todayCount: 3,
  weeklyCount: 42,
  onTimeRate: "92.8%",
  contractRate: "96.4%",
};

export const nextSession = {
  time: "14:00–14:50",
  client: "林**",
  grade: "初二",
  type: "首访 · 情绪低落与学业压力 · 线上视频",
  duration: "50 分钟",
  confirm: "已确认",
  level: "橙色预警",
};

export const todaySchedule = [
  { time: "10:00", title: "陈** · 第 3 次", note: "已完成 · 记录待补", tone: "green" },
  { time: "14:00", title: "林** · 首访", note: "线上视频 · 提前 5 分钟提醒", tone: "orange" },
  { time: "16:30", title: "督导 · 团体案例讨论", note: "线上 · 45 分钟", tone: "" },
];

export const todos = [
  { title: "补填陈** 咨询记录", note: "需在 24 小时内完成", action: "去填写", to: "/app/record" },
  { title: "新派单 1 件", note: "高一 · 睡眠困扰 · 等待接单", action: "查看", to: "/web/dispatch" },
  { title: "林** 危机预案已更新", note: "由平台值守同步", action: "查看", to: "/app/cases" },
];

export const myCases = [
  {
    id: "C-2412-006",
    name: "林**",
    grade: "初二",
    level: "orange",
    status: "首访待进行",
    next: "12-19 14:00",
    note: "情绪低落与学业压力 · 学校转介",
    unread: 2,
  },
  {
    id: "C-2412-003",
    name: "陈**",
    grade: "高一",
    level: "yellow",
    status: "服务中 · 第 3 次",
    next: "12-26 10:00",
    note: "睡眠困扰 · 已建立关系",
    unread: 0,
  },
  {
    id: "C-2411-021",
    name: "周**",
    grade: "初三",
    level: "green",
    status: "回访中",
    next: "01-02 15:00",
    note: "考试焦虑 · 症状缓解",
    unread: 1,
  },
  {
    id: "C-2411-014",
    name: "吴**",
    grade: "高二",
    level: "red",
    status: "已转介医疗",
    next: "—",
    note: "危机个案 · 已联动家长与医院",
    unread: 0,
  },
];

export const recordDraft = {
  client: "林**",
  date: "2026-12-18 14:00",
  duration: "50 分钟",
  level: "橙色",
  complaint:
    "近期因月考排名与母亲追问产生冲突，情绪低落、入睡困难；希望缓解考前紧张，改善与母亲的沟通。",
  observation:
    "情绪略显紧绷，表达清晰，有求助意愿；无自伤意念与计划。睡眠约 6 小时，食欲正常。",
  intervention:
    "建立关系与安全感；情绪正常化；呼吸放松练习 5 分钟；共同制定「考后沟通」小目标。",
  nextPlan: "一周后同一时间；继续认知重构，邀请家长参与一次沟通练习（需学生同意）。",
};

export const orgKpis = [
  { label: "待接单", value: "3", note: "超 24 小时 0 · 平均响应 18 分钟" },
  { label: "本周服务", value: "42", note: "首访 12 · 续访 30" },
  { label: "首访及时率", value: "92.8%", note: "目标 ≥ 90% · 环比 +1.2pt" },
  { label: "履约完成率", value: "96.4%", note: "取消 2 · 爽约 1" },
];

export const dispatchPool = [
  {
    id: "D-2412-018",
    school: "云栖实验中学",
    grade: "高一",
    topic: "睡眠困扰",
    level: "yellow",
    age: "15",
    mode: "线上",
    wait: "2 小时",
    state: "待接单",
  },
  {
    id: "D-2412-017",
    school: "云栖二中",
    grade: "初二",
    topic: "同伴关系冲突",
    level: "orange",
    age: "13",
    mode: "线下面询",
    wait: "5 小时",
    state: "待接单",
  },
  {
    id: "D-2412-016",
    school: "滨江中学",
    grade: "高三",
    topic: "考前焦虑",
    level: "yellow",
    age: "17",
    mode: "线上",
    wait: "1 天",
    state: "待接单",
  },
];

export const weeklyShifts = [
  { day: "周一 12/15", items: ["10:00 陈** · 第 3 次", "14:00 周** · 第 2 次"] },
  { day: "周二 12/16", items: ["15:00 督导 · 个体督导", "17:00 机构例会"] },
  { day: "周三 12/17", items: ["10:00 陈** · 第 3 次"] },
  { day: "周四 12/18", items: ["14:00 林** · 首访", "16:30 督导 · 团体案例"] },
  { day: "周五 12/19", items: ["09:30 沈** · 复测反馈", "15:00 周** · 第 3 次"] },
];

export const orgCounselors = [
  { name: "李老师", credential: "国家二级", load: "3 / 5", schools: "云栖实验中学", state: "在岗" },
  { name: "王老师", credential: "注册系统", load: "4 / 5", schools: "云栖二中", state: "在岗" },
  { name: "周老师", credential: "国家三级", load: "2 / 4", schools: "滨江中学", state: "在岗" },
  { name: "陈老师", credential: "国家二级", load: "5 / 5", schools: "启航中职", state: "满负荷" },
  { name: "赵老师", credential: "实习咨询师", load: "1 / 3", schools: "青禾中学", state: "督导中" },
  { name: "孙老师", credential: "国家二级", load: "3 / 5", schools: "新城中学", state: "请假" },
];

export const qualityMetrics = [
  { label: "首访 48 小时内响应", value: "92.8%", target: "≥ 90%", ok: true },
  { label: "咨询记录 24 小时内归档", value: "88.4%", target: "≥ 85%", ok: true },
  { label: "履约完成率", value: "96.4%", target: "≥ 95%", ok: true },
  { label: "危机预案更新及时率", value: "100%", target: "100%", ok: true },
];

export const qualityRecords = [
  { client: "陈**", note: "第 3 次咨询记录待补，距时限 6 小时", tone: "orange", state: "待补" },
  { client: "林**", note: "首访记录已提交，风险等级：橙色", tone: "green", state: "已归档" },
  { client: "周**", note: "回访记录已归档，家长反馈良好", tone: "green", state: "已归档" },
  { client: "吴**", note: "转介医疗摘要已共享，逐字记录未共享", tone: "yellow", state: "已复核" },
];
