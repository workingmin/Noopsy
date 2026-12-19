export type DemoBlock = {
  app: string;
  page: string;
  endpoint: string;
  owner: string;
  status: "planned" | "in-progress";
};

export const demoInventory: DemoBlock[] = [
  {
    app: "s1",
    page: "/ai",
    endpoint: "POST /student/ai/conversations/{id}/messages",
    owner: "ai",
    status: "in-progress",
  },
  {
    app: "s1",
    page: "/growth",
    endpoint: "GET /student/growth",
    owner: "assessment",
    status: "in-progress",
  },
  {
    app: "s3",
    page: "/classes",
    endpoint: "GET /staff/classes",
    owner: "reporting",
    status: "planned",
  },
  {
    app: "s4a",
    page: "/exports",
    endpoint: "GET /staff/exports",
    owner: "reporting",
    status: "planned",
  },
];

export function inventoryFor(app: string): DemoBlock[] {
  return demoInventory.filter((block) => block.app === app);
}
