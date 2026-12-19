import { createRouter, createWebHistory } from "vue-router";
import { ensureSession } from "./lib/session";
import LoginView from "./views/LoginView.vue";
import DashboardView from "./views/DashboardView.vue";
import GradesView from "./views/GradesView.vue";
import ExportsView from "./views/ExportsView.vue";
import SettingsView from "./views/SettingsView.vue";

export const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    { path: "/login", name: "login", component: LoginView, meta: { plain: true } },
    { path: "/", name: "dashboard", component: DashboardView, meta: { title: "校级驾驶舱" } },
    { path: "/grades", name: "grades", component: GradesView, meta: { title: "年级对比" } },
    { path: "/exports", name: "exports", component: ExportsView, meta: { title: "导出审批" } },
    { path: "/settings", name: "settings", component: SettingsView, meta: { title: "演示设置" } },
    { path: "/:pathMatch(.*)*", redirect: "/" },
  ],
  scrollBehavior: () => ({ top: 0 }),
});

router.beforeEach(async (to) => {
  if (to.meta.plain) return true;
  if (!(await ensureSession())) {
    return { name: "login", query: { redirect: to.fullPath } };
  }
  return true;
});
