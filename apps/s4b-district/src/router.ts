import { createRouter, createWebHistory } from "vue-router";
import DistrictLayout from "./layouts/DistrictLayout.vue";
import OverviewView from "./views/OverviewView.vue";
import EventsView from "./views/EventsView.vue";
import SupervisionsView from "./views/SupervisionsView.vue";
import SchoolsView from "./views/SchoolsView.vue";
import ReportsView from "./views/ReportsView.vue";

export const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: "/",
      component: DistrictLayout,
      children: [
        { path: "", name: "region-overview", component: OverviewView, meta: { title: "区域态势总览" } },
        { path: "events", name: "region-events", component: EventsView, meta: { title: "预警与事件" } },
        { path: "supervisions", name: "region-supervisions", component: SupervisionsView, meta: { title: "督办工作台" } },
        { path: "schools", name: "region-schools", component: SchoolsView, meta: { title: "学校对比" } },
        { path: "reports", name: "region-reports", component: ReportsView, meta: { title: "上报与导出" } },
      ],
    },
    { path: "/:pathMatch(.*)*", redirect: "/" },
  ],
  scrollBehavior: () => ({ top: 0 }),
});
