import { createRouter, createWebHistory } from "vue-router";
import ParentLayout from "./layouts/ParentLayout.vue";
import HomeView from "./views/HomeView.vue";
import ReportView from "./views/ReportView.vue";
import CoursesView from "./views/CoursesView.vue";
import ConsentView from "./views/ConsentView.vue";

export const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: "/",
      component: ParentLayout,
      children: [
        { path: "", name: "home", component: HomeView, meta: { title: "首页" } },
        { path: "report", name: "report", component: ReportView, meta: { title: "成长报告" } },
        { path: "courses", name: "courses", component: CoursesView, meta: { title: "家长课堂" } },
        { path: "consent", name: "consent", component: ConsentView, meta: { title: "隐私与授权" } },
      ],
    },
    { path: "/:pathMatch(.*)*", redirect: "/" },
  ],
  scrollBehavior: () => ({ top: 0 }),
});
