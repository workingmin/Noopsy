export type DemoConversationMessage = {
  id: string;
  role: "assistant" | "user";
  text: string;
  source: "demo";
};

export const demoConversation: DemoConversationMessage[] = [
  {
    id: "demo-1",
    role: "assistant",
    text: "我在。今天最让你心里放不下的一件事是什么？",
    source: "demo",
  },
  {
    id: "demo-2",
    role: "user",
    text: "下周要月考，我一想到就睡不着。",
    source: "demo",
  },
  {
    id: "demo-3",
    role: "assistant",
    text: "听起来考试像一块一直压在胸口的石头。我们先做一个 1 分钟的呼吸练习，再看看能不能把担心拆小一点。",
    source: "demo",
  },
];

export const demoGrowth = {
  source: "demo" as const,
  weeks: [
    { label: "第 1 周", value: 62 },
    { label: "第 2 周", value: 68 },
    { label: "第 3 周", value: 64 },
    { label: "第 4 周", value: 74 },
    { label: "第 5 周", value: 72 },
    { label: "第 6 周", value: 81 },
  ],
};
