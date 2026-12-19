import { createRouter, createWebHistory } from "vue-router";
import { ensureSession } from "./lib/session";
import LoginView from "./views/LoginView.vue";
import HomeView from "./views/HomeView.vue";
import AssessmentListView from "./views/AssessmentListView.vue";
import AssessmentDetailView from "./views/AssessmentDetailView.vue";
import ResultView from "./views/ResultView.vue";
import HelpView from "./views/HelpView.vue";
import AiView from "./views/AiView.vue";
import MeView from "./views/MeView.vue";

export const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    { path: "/login", name: "login", component: LoginView, meta: { plain: true } },
    { path: "/", name: "home", component: HomeView },
    { path: "/assessment", name: "assessments", component: AssessmentListView },
    {
      path: "/assessment/:taskId",
      name: "assessment",
      component: AssessmentDetailView,
      props: true,
    },
    { path: "/result/:sessionId", name: "result", component: ResultView, props: true },
    { path: "/help", name: "help", component: HelpView },
    { path: "/ai", name: "ai", component: AiView },
    { path: "/me", name: "me", component: MeView },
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
