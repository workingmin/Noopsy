<script setup lang="ts">
import { onMounted, ref } from "vue";
import { api, ApiError, type AssessmentTask } from "@noopsy/api-client";
import { DemoBadge } from "@noopsy/ui";

const tasks = ref<AssessmentTask[]>([]);
const loading = ref(true);
const error = ref("");

async function load() {
  loading.value = true;
  error.value = "";
  try {
    tasks.value = (await api.listAssessmentTasks()).items;
  } catch (cause) {
    error.value = cause instanceof ApiError ? cause.message : "测评任务加载失败";
  } finally {
    loading.value = false;
  }
}

function statusLabel(status: string) {
  if (status === "submitted") return "已完成";
  if (status === "in_progress") return "进行中";
  return "待完成";
}

onMounted(load);
</script>

<template>
  <div>
    <div class="page-head">
      <h1>心理测评</h1>
      <p>完成学校普查任务，结果仅用于支持你，不构成诊断。</p>
    </div>

    <div v-if="error" class="error">{{ error }}</div>
    <div v-if="loading" class="empty">正在加载测评任务…</div>
    <div v-else-if="tasks.length === 0" class="empty">当前没有待完成的测评。</div>

    <div v-for="task in tasks" :key="task.id" class="card task">
      <div class="row">
        <span class="tag">{{ task.instrument.name }}</span>
        <span class="status">{{ statusLabel(task.progress.status) }}</span>
      </div>
      <h2>{{ task.title }}</h2>
      <p>{{ task.instrument.item_count }} 题 · 约 10 分钟</p>
      <div class="foot">
        <span class="muted">{{ new Date(task.end_at).toLocaleDateString("zh-CN") }} 截止</span>
        <span v-if="task.progress.status === 'submitted'" class="btn done">已完成</span>
        <RouterLink
          v-else
          class="btn"
          :to="{ name: 'assessment', params: { taskId: task.id } }"
        >
          {{ task.progress.status === "in_progress" ? "继续作答" : "开始作答" }}
        </RouterLink>
      </div>
    </div>

    <div class="demo-note">
      <DemoBadge />
      <span>测评结果页中的 AI 解读与成长记录仍为演示数据，作答与计分已接真实接口。</span>
    </div>
  </div>
</template>

<style scoped>
.task h2 {
  margin: 10px 0 4px;
  font-size: 16px;
}

.task p {
  margin: 0;
  color: var(--sub);
  font-size: 11.5px;
}

.row,
.foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.foot {
  margin-top: 14px;
}

.tag {
  color: var(--brand);
  font-size: 10.5px;
  font-weight: 700;
}

.status {
  color: var(--sub);
  font-size: 11px;
}

.demo-note {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  margin-top: 18px;
  padding: 12px;
  border-radius: 12px;
  background: #fff;
  color: var(--sub);
  font-size: 10.5px;
}
</style>
