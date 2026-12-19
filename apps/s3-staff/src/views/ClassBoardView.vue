<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { api, ApiError, type SchoolDashboard, type StaffAlertSummary } from "@noopsy/api-client";
import { alertStatusLabel, initials, levelLabel, sourceLabel } from "../lib/format";

const alerts = ref<StaffAlertSummary[]>([]);
const dashboard = ref<SchoolDashboard | null>(null);
const loading = ref(true);
const error = ref("");

const active = computed(() =>
  alerts.value.filter((item) => ["pending_review", "confirmed", "escalated"].includes(item.status)),
);
const columns = computed(() => {
  const build = (level: string) => active.value.filter((item) => item.level === level);
  return [
    { level: "red", title: "需关注", tone: "hot", items: build("red") },
    { level: "orange", title: "留意", tone: "warm", items: build("orange") },
    { level: "yellow", title: "观察", tone: "warm", items: build("yellow") },
  ];
});
const calmCount = computed(() => dashboard.value?.risk_levels.green ?? 0);

async function load() {
  loading.value = true;
  error.value = "";
  try {
    const [page, overview] = await Promise.all([
      api.listStaffAlerts({ limit: 50 }),
      api.getSchoolDashboard(),
    ]);
    alerts.value = page.items;
    dashboard.value = overview;
  } catch (cause) {
    error.value = cause instanceof ApiError ? cause.message : "班级看板加载失败";
  } finally {
    loading.value = false;
  }
}

onMounted(load);
</script>

<template>
  <div>
    <div class="page-head">
      <h2>班级看板</h2>
      <p>按关注等级汇总；教师只看到等级与处置状态，不展示原始作答或咨询内容。</p>
    </div>

    <div v-if="error" class="error" style="margin-bottom: 12px">{{ error }}</div>
    <div v-if="loading" class="empty">正在加载班级看板…</div>

    <template v-else>
      <div class="board">
        <div v-for="column in columns" :key="column.level" class="board-col">
          <h3>
            <span class="badge" :class="column.level">{{ levelLabel(column.level) }}</span>
            {{ column.title }}
            <span>{{ column.items.length }} 人</span>
          </h3>
          <div
            v-for="item in column.items"
            :key="item.id"
            class="stu-card"
            :class="column.tone"
          >
            <div class="name">
              <span class="initials">{{ initials(item.student_name) }}</span>
              {{ item.student_name }}
              <span class="badge gray">{{ alertStatusLabel(item.status) }}</span>
            </div>
            <p>{{ sourceLabel(item.source) }}触发 · {{ item.class_name }}</p>
            <RouterLink class="btn ghost small" :to="{ name: 'alert-detail', params: { id: item.id } }">
              查看处置进度 ›
            </RouterLink>
          </div>
          <div v-if="column.items.length === 0" class="muted" style="font-size: 10.5px">暂无学生</div>
        </div>
      </div>

      <div class="note" style="margin-top: 12px">
        <strong>状态平稳 {{ calmCount }} 人</strong>
        <br />
        平稳人数来自最近一次测评风险分布，不含未完成测评学生。班主任视角不展示原始作答、AI 对话全文或家长报告原文。
      </div>
    </template>
  </div>
</template>
