const levelLabels: Record<string, string> = {
  red: "红色",
  orange: "橙色",
  yellow: "黄色",
  green: "绿色",
};

const alertStatusLabels: Record<string, string> = {
  pending_review: "待复核",
  excluded: "已排除",
  confirmed: "已确认",
  escalated: "已升级",
  closed: "已关闭",
};

const caseStatusLabels: Record<string, string> = {
  self_help: "自助",
  retest: "复测",
  referred_org: "转介机构",
  referred_medical: "转介医疗",
  serving: "服务中",
  follow_up: "回访中",
  closed: "已结案",
};

const sourceLabels: Record<string, string> = {
  assessment: "量表",
  dialog: "AI 对话",
  teacher_report: "教师上报",
  help_request: "一键求助",
  absence: "缺勤行为",
  letter: "来信",
};

export function levelLabel(level: string): string {
  return levelLabels[level] ?? level;
}

export function levelClass(level: string): string {
  return ["red", "orange", "yellow", "green"].includes(level) ? level : "gray";
}

export function alertStatusLabel(status: string): string {
  return alertStatusLabels[status] ?? status;
}

export function caseStatusLabel(status: string): string {
  return caseStatusLabels[status] ?? status;
}

export function sourceLabel(source: string): string {
  return sourceLabels[source] ?? source;
}

export function formatDateTime(value: string | null | undefined): string {
  if (!value) return "—";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return date.toLocaleString("zh-CN", {
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
  });
}

export function percent(value: number, digits = 0): string {
  return `${(value * 100).toFixed(digits)}%`;
}

export function slaText(dueAt: string, overdue: boolean): string {
  const diff = new Date(dueAt).getTime() - Date.now();
  if (overdue || diff < 0) return "已超时";
  const minutes = Math.floor(diff / 60000);
  if (minutes < 60) return `${Math.max(minutes, 1)} 分钟`;
  const hours = Math.floor(minutes / 60);
  if (hours < 24) return `${hours} 小时`;
  return `${Math.floor(hours / 24)} 天`;
}

export function reasonText(reason: Record<string, unknown>): string {
  if (typeof reason.message === "string") return reason.message;
  if (typeof reason.text === "string") return reason.text;
  if (typeof reason.code === "string") return reason.code;
  return JSON.stringify(reason);
}

export function initials(name: string): string {
  return (name || "同").slice(0, 1);
}
