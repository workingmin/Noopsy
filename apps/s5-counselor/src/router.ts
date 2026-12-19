import { createRouter, createWebHistory } from "vue-router";
import EntryView from "./views/EntryView.vue";
import AppLayout from "./layouts/AppLayout.vue";
import WebLayout from "./layouts/WebLayout.vue";
import TodayView from "./views/app/TodayView.vue";
import CasesView from "./views/app/CasesView.vue";
import RecordView from "./views/app/RecordView.vue";
import ProfileView from "./views/app/ProfileView.vue";
import OverviewView from "./views/web/OverviewView.vue";
import DispatchView from "./views/web/DispatchView.vue";
import CounselorsView from "./views/web/CounselorsView.vue";
import QualityView from "./views/web/QualityView.vue";

export const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    { path: "/", name: "entry", component: EntryView, meta: { title: "咨询服务端" } },
    {
      path: "/app",
      component: AppLayout,
      children: [
        { path: "", name: "app-today", component: TodayView, meta: { title: "今日" } },
        { path: "cases", name: "app-cases", component: CasesView, meta: { title: "我的个案" } },
        { path: "record", name: "app-record", component: RecordView, meta: { title: "咨询记录" } },
        { path: "profile", name: "app-profile", component: ProfileView, meta: { title: "我的" } },
      ],
    },
    {
      path: "/web",
      component: WebLayout,
      children: [
        { path: "", name: "web-overview", component: OverviewView, meta: { title: "机构工作台" } },
        { path: "dispatch", name: "web-dispatch", component: DispatchView, meta: { title: "派单与排班" } },
        { path: "counselors", name: "web-counselors", component: CounselorsView, meta: { title: "咨询师管理" } },
        { path: "quality", name: "web-quality", component: QualityView, meta: { title: "履约质控" } },
      ],
    },
    { path: "/:pathMatch(.*)*", redirect: "/" },
  ],
  scrollBehavior: () => ({ top: 0 }),
});
