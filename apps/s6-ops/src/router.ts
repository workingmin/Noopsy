import { createRouter, createWebHistory } from "vue-router";
import OpsLayout from "./layouts/OpsLayout.vue";
import OverviewView from "./views/OverviewView.vue";
import TenantsView from "./views/TenantsView.vue";
import ReviewView from "./views/ReviewView.vue";
import ModelsView from "./views/ModelsView.vue";
import DutyView from "./views/DutyView.vue";
import SlaView from "./views/SlaView.vue";

export const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: "/",
      component: OpsLayout,
      children: [
        { path: "", name: "overview", component: OverviewView, meta: { title: "运营总览" } },
        { path: "tenants", name: "tenants", component: TenantsView, meta: { title: "租户与学校" } },
        { path: "review", name: "review", component: ReviewView, meta: { title: "内容审核" } },
        { path: "models", name: "models", component: ModelsView, meta: { title: "模型与能力" } },
        { path: "duty", name: "duty", component: DutyView, meta: { title: "危机值守" } },
        { path: "sla", name: "sla", component: SlaView, meta: { title: "工单与 SLA" } },
      ],
    },
    { path: "/:pathMatch(.*)*", redirect: "/" },
  ],
  scrollBehavior: () => ({ top: 0 }),
});
