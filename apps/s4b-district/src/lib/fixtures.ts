export const districtKpis = [
  { label: "开通学校", value: "42 / 45", note: "覆盖率 93.3% · 3 所待开通", tone: "" },
  { label: "普查覆盖率", value: "96.2%", note: "应测 38,420 · 实测 36,960", tone: "" },
  { label: "今日红色预警", value: "2", note: "均已触达 · 平均响应 3.2 分钟", tone: "danger" },
  { label: "处置闭环率", value: "98.1%", note: "超时 0 件 · 会商覆盖 84%", tone: "" },
];

export const boardKpis = [
  { label: "开通学校", value: "42 / 45", note: "覆盖率 93.3%", tone: "" },
  { label: "普查覆盖率", value: "96.2%", note: "应测 38,420", tone: "teal" },
  { label: "今日红色预警", value: "2", note: "均已触达", tone: "red" },
  { label: "处置闭环率", value: "98.1%", note: "超时 0 件", tone: "teal" },
];

export const schoolRisk = [
  { name: "云栖实验中学", level: "red", label: "红色 1", status: "处置中" },
  { name: "云栖二中", level: "orange", label: "橙色 2", status: "复核中" },
  { name: "云栖三中", level: "green", label: "平稳", status: "正常" },
  { name: "滨江中学", level: "orange", label: "橙色 1", status: "跟进中" },
  { name: "青禾中学", level: "green", label: "平稳", status: "正常" },
  { name: "明德中学", level: "green", label: "平稳", status: "正常" },
  { name: "启航中职", level: "red", label: "红色 1", status: "处置中" },
  { name: "云栖四中", level: "green", label: "平稳", status: "正常" },
  { name: "育才中学", level: "green", label: "平稳", status: "正常" },
  { name: "新城中学", level: "orange", label: "橙色 1", status: "复核中" },
  { name: "文澜中学", level: "green", label: "平稳", status: "正常" },
  { name: "其他 31 所", level: "green", label: "无红色", status: "展开" },
];

export const stageRows = [
  { stage: "初中", coverage: 97.1, handling: 98.6 },
  { stage: "高中", coverage: 95.4, handling: 97.9 },
  { stage: "中职", coverage: 94.2, handling: 96.8 },
  { stage: "民办", coverage: 96.0, handling: 98.4 },
];

export const districtEvents = [
  { time: "15:28", level: "red", school: "云栖实验中学", note: "1 例 · 已联系监护人", type: "红色预警" },
  { time: "14:52", level: "orange", school: "滨江中学", note: "1 例 · 心理老师复核中", type: "橙色预警" },
  { time: "13:40", level: "blue", school: "青禾中学", note: "完成全校普查 · 覆盖率 99%", type: "进度" },
  { time: "11:15", level: "red", school: "启航中职", note: "1 例 · 已转介合作机构", type: "红色预警" },
  { time: "10:02", level: "orange", school: "新城中学", note: "1 例 · 会商已安排", type: "橙色预警" },
  { time: "09:30", level: "blue", school: "3 所学校", note: "完成账号开通", type: "进度" },
];

export const supervisions = [
  { id: "S-2412-07", level: "red", school: "云栖二中", subject: "橙色预警复核超 24h", due: "已超时", owner: "德育科 · 陈", state: "待处理" },
  { id: "S-2412-06", level: "orange", school: "育才中学", subject: "普查完成率 82%，低于区均", due: "剩余 6h", owner: "德育科 · 王", state: "待处理" },
  { id: "S-2412-05", level: "yellow", school: "文澜中学", subject: "会商记录未归档", due: "剩余 1d", owner: "信息中心 · 李", state: "跟进中" },
  { id: "S-2412-04", level: "yellow", school: "云栖四中", subject: "网关证书 30 天后到期", due: "剩余 2d", owner: "信息中心 · 赵", state: "跟进中" },
  { id: "S-2412-03", level: "green", school: "青禾中学", subject: "全校普查完成，待确认数据口径", due: "剩余 3d", owner: "德育科 · 陈", state: "已闭环" },
];

export const schoolComparison = [
  { name: "云栖实验中学", students: "2,860", coverage: 98.4, alerts: 7, closed: 100, consult: 8 },
  { name: "云栖二中", students: "2,140", coverage: 96.1, alerts: 5, closed: 96.2, consult: 6 },
  { name: "滨江中学", students: "1,980", coverage: 97.8, alerts: 4, closed: 100, consult: 5 },
  { name: "启航中职", students: "1,920", coverage: 94.2, alerts: 6, closed: 98.0, consult: 4 },
  { name: "育才中学", students: "1,760", coverage: 82.0, alerts: 2, closed: 97.4, consult: 3 },
  { name: "文澜中学", students: "1,540", coverage: 95.3, alerts: 3, closed: 98.2, consult: 3 },
];

export const reportHistory = [
  { period: "2026 年 11 月", scope: "全区 42 所学校", generated: "2026-12-03 09:12", state: "已上报" },
  { period: "2026 年 10 月", scope: "全区 41 所学校", generated: "2026-11-03 10:04", state: "已上报" },
  { period: "2026 秋季学期期中", scope: "全区 42 所学校", generated: "2026-11-18 16:40", state: "已归档" },
  { period: "2026 年 12 月", scope: "全区 42 所学校", generated: "—", state: "待生成" },
];
