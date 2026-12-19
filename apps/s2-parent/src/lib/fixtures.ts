export const guardian = {
  name: "林女士",
  relation: "母亲",
  student: "林小满",
};

export const weekSummary = {
  attention: 3,
  moodDownDays: 3,
  averageSleep: 6.5,
  activeTalks: 2,
  suggestion: "先听孩子说，不急着问排名。可以一起散步 15 分钟，只聊他愿意聊的。",
};

export const report = {
  period: "2026 秋季学期 · 期中",
  title: "小满最近有点累，需要被看见",
  summary:
    "学习压力与睡眠是主要困扰，暂未发现高风险信号。你的倾听比追问更有帮助。",
  dimensions: [
    { name: "情绪状态", level: "轻度紧张", tone: "yellow", note: "近两周多数时候能自我调节，考试前明显紧张。" },
    { name: "睡眠", level: "略不足", tone: "orange", note: "平均 6.5 小时，入睡时间偏晚，建议固定作息。" },
    { name: "人际支持", level: "良好", tone: "green", note: "有 2–3 位可倾诉的朋友，愿意主动表达。" },
  ],
  say: ["这次考完你好像挺累的，想聊聊吗？", "我看到你最近睡得晚，需要我帮你调整一下吗？"],
  avoid: ["为什么又没考好？别人都行。", "你就是不够努力。"],
};

export const courses = [
  { id: 1, title: "考后沟通，先别问排名", type: "音频 · 8 分钟", state: "已学完", tone: "green" },
  { id: 2, title: "识别孩子的求助信号", type: "视频 · 12 分钟", state: "继续", tone: "blue" },
  { id: 3, title: "当孩子说「不想上学」", type: "音频 · 9 分钟", state: "未开始", tone: "" },
  { id: 4, title: "如何面对孩子的沉默", type: "互动 · 10 分钟", state: "未开始", tone: "" },
  { id: 5, title: "发现自伤痕迹时怎么办", type: "视频 · 15 分钟", state: "重要", tone: "red" },
];

export const consents = [
  { key: "assessment", title: "测评结果摘要", note: "用于了解孩子状态，查看分级建议", granted: true },
  { key: "alert", title: "预警通知", note: "孩子出现中高风险时，第一时间通知你", granted: true },
  { key: "appointment", title: "咨询预约信息", note: "仅包含时间、地点与咨询师，不含咨询内容", granted: true },
  { key: "growth", title: "成长记录摘要", note: "情绪趋势与练习完成情况", granted: true },
];
