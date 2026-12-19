import { createRouter, createWebHistory } from "vue-router";
import { ensureSession } from "./lib/session";
import LoginView from "./views/LoginView.vue";
import DashboardView from "./views/DashboardView.vue";
import AlertsView from "./views/AlertsView.vue";
import AlertDetailView from "./views/AlertDetailView.vue";
import CasesView from "./views/CasesView.vue";
import CaseDetailView from "./views/CaseDetailView.vue";
import ClassBoardView from "./views/ClassBoardView.vue";
import VideoView from "./views/VideoView.vue";

export const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    { path: "/login", name: "login", component: LoginView, meta: { plain: true } },
    { path: "/", name: "dashboard", component: DashboardView, meta: { title: "工作台" } },
    { path: "/alerts", name: "alerts", component: AlertsView, meta: { title: "预警队列" } },
    {
      path: "/alerts/:id",
      name: "alert-detail",
      component: AlertDetailView,
      meta: { title: "预警详情" },
    },
    { path: "/cases", name: "cases", component: CasesView, meta: { title: "个案" } },
    {
      path: "/cases/:id",
      name: "case-detail",
      component: CaseDetailView,
      meta: { title: "个案详情" },
    },
    { path: "/classes", name: "classes", component: ClassBoardView, meta: { title: "班级看板" } },
    { path: "/video", name: "video", component: VideoView, meta: { title: "视频摘要" } },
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
