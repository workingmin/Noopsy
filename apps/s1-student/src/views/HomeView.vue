<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useBranding } from "@noopsy/config";
import { api, ApiError, type AssessmentTask } from "@noopsy/api-client";
import { DemoBadge } from "@noopsy/ui";
import { useSession } from "../lib/session";

const { branding } = useBranding();
const { me } = useSession();

const moods = ["很好", "还行", "一般", "低落", "难受"];
const mood = ref("还行");
const tasks = ref<AssessmentTask[]>([]);
const loading = ref(true);
const error = ref("");
const demoTask = ref(false);

const fallbackTask: AssessmentTask = {
  id: "demo-task",
  title: "心理健康普查（演示）",
  status: "in_progress",
  start_at: new Date(Date.now() - 86400000).toISOString(),
  end_at: new Date(Date.now() + 86400000 * 5).toISOString(),
  instrument: {
    id: "demo-instrument",
    code: "TAP-YOUTH-8",
    name: "青少年心理状态快速筛查（演示）",
    version: "1.0",
    item_count: 8,
  },
  progress: { status: "not_started", submitted_at: null },
};

const className = computed(() => me.value?.class_name || branding.value.className);
const greeting = computed(() => {
  const hour = new Date().getHours();
  if (hour < 11) return "早上好";
  if (hour < 14) return "中午好";
  if (hour < 18) return "下午好";
  return "晚上好";
});

async function load() {
  loading.value = true;
  error.value = "";
  try {
    const result = await api.listAssessmentTasks();
    tasks.value = result.items;
    demoTask.value = false;
  } catch (cause) {
    tasks.value = [fallbackTask];
    demoTask.value = true;
    error.value =
      cause instanceof ApiError ? `${cause.message}，当前展示演示任务` : "接口暂不可用，当前展示演示任务";
  } finally {
    loading.value = false;
  }
}

function taskStatus(status: string) {
  if (status === "submitted") return "已完成";
  if (status === "in_progress") return "进行中";
  return "待完成";
}

function dueLabel(value: string) {
  const date = new Date(value);
  return `${date.getMonth() + 1} 月 ${date.getDate()} 日前`;
}

onMounted(load);
</script>

<template>
  <div>
    <div class="page-head">
      <h1>{{ greeting }}，{{ me?.display_name || "小满" }}</h1>
      <p>{{ className }} · {{ branding.schoolName }}</p>
    </div>

    <div class="card mood-card">
      <div class="card-title">今天心情怎么样？</div>
      <div class="moods">
        <button
          v-for="item in moods"
          :key="item"
          type="button"
          :class="{ active: mood === item }"
          @click="mood = item"
        >
          {{ item }}
        </button>
      </div>
    </div>

    <div class="quick">
      <RouterLink :to="{ name: 'assessments' }">
        <span>▤</span><b>心理测评</b>
      </RouterLink>
      <RouterLink :to="{ name: 'ai' }">
        <span class="teal">◍</span><b>AI 聊聊</b>
      </RouterLink>
      <RouterLink :to="{ name: 'help' }">
        <span class="red">!</span><b>需要帮助</b>
      </RouterLink>
      <RouterLink :to="{ name: 'me' }">
        <span class="amber">◎</span><b>成长记录</b>
      </RouterLink>
    </div>

    <div class="section-head">
      <span>近期待办</span>
      <RouterLink :to="{ name: 'assessments' }">全部 ›</RouterLink>
    </div>

    <div v-if="error" class="error">{{ error }}</div>

    <div v-if="loading" class="empty">正在加载测评任务…</div>
    <div v-else-if="tasks.length === 0" class="empty">当前没有待完成的测评。</div>

    <template v-else>
      <div v-for="task in tasks" :key="task.id" class="card task">
        <div class="task-top">
          <span class="task-tag">{{ task.instrument.name }}</span>
          <DemoBadge v-if="demoTask" />
        </div>
        <h2>{{ task.title }}</h2>
        <p>{{ task.instrument.item_count }} 题 · 约 10 分钟 · {{ dueLabel(task.end_at) }}截止</p>
        <div class="task-foot">
          <span v-if="task.progress.status !== 'submitted'" class="status">{{ taskStatus(task.progress.status) }}</span>
          <span v-if="!demoTask && task.progress.status === 'submitted'" class="btn done">已完成</span>
          <RouterLink
            v-else-if="!demoTask"
            class="btn"
            :to="{ name: 'assessment', params: { taskId: task.id } }"
          >
            {{ task.progress.status === "in_progress" ? "继续作答" : "去完成" }}
          </RouterLink>
          <button v-else class="btn ghost" type="button" @click="load">重试真实接口</button>
        </div>
      </div>
    </template>

    <div class="section-head">
      <span>继续练习</span>
      <span class="muted">演示</span>
    </div>
    <div class="card course">
      <div class="cover">练</div>
      <div class="course-body">
        <h3>考前放松 · 第 3 天</h3>
        <p>呼吸练习 · 8 分钟</p>
        <div class="bar"><i style="width: 43%"></i></div>
      </div>
      <DemoBadge />
    </div>

    <div class="privacy-note">
      你的记录只用于帮助你，可随时在「我的 · 隐私与授权」中调整。
    </div>
  </div>
</template>

<style scoped>
.mood-card {
  padding: 14px 16px;
}

.card-title {
  margin-bottom: 10px;
  font-size: 12.5px;
  font-weight: 700;
}

.moods {
  display: grid;
  grid-template-columns: repeat(5, 1fr);
  gap: 6px;
}

.moods button {
  padding: 8px 0;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: #fff;
  color: var(--sub);
  font-size: 11px;
  cursor: pointer;
}

.moods button.active {
  border-color: var(--brand);
  background: var(--brand-soft);
  color: var(--brand);
  font-weight: 700;
}

.quick {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 8px;
  margin-top: 12px;
}

.quick a {
  display: flex;
  align-items: center;
  flex-direction: column;
  gap: 6px;
  padding: 12px 4px;
  border-radius: 14px;
  background: #fff;
  box-shadow: 0 4px 14px rgba(16, 24, 40, 0.05);
  color: var(--ink);
  font-size: 11px;
  text-decoration: none;
}

.quick span {
  display: grid;
  width: 30px;
  height: 30px;
  place-items: center;
  border-radius: 9px;
  background: var(--brand-soft);
  color: var(--brand);
  font-size: 14px;
}

.quick .teal {
  background: #e7f7f2;
  color: #0b7f6c;
}

.quick .red {
  background: #fef2f2;
  color: var(--red);
}

.quick .amber {
  background: #fff5e5;
  color: #b45309;
}

.task-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.task-tag {
  color: var(--brand);
  font-size: 10.5px;
  font-weight: 700;
}

.task h2 {
  margin: 10px 0 4px;
  font-size: 16px;
}

.task p {
  margin: 0;
  color: var(--sub);
  font-size: 11.5px;
}

.task-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 14px;
}

.status {
  color: var(--sub);
  font-size: 11px;
}

.course {
  display: flex;
  align-items: center;
  gap: 12px;
}

.cover {
  display: grid;
  width: 46px;
  height: 46px;
  flex: none;
  place-items: center;
  border-radius: 12px;
  background: var(--brand-soft);
  color: var(--brand);
  font-size: 18px;
  font-weight: 800;
}

.course-body {
  flex: 1;
}

.course-body h3 {
  margin: 0 0 2px;
  font-size: 13px;
}

.course-body p {
  margin: 0 0 8px;
  color: var(--sub);
  font-size: 11px;
}

.bar {
  height: 5px;
  border-radius: 99px;
  background: #eef1f6;
  overflow: hidden;
}

.bar i {
  display: block;
  height: 100%;
  border-radius: inherit;
  background: var(--brand);
}

.privacy-note {
  margin: 18px 0 0;
  padding: 12px 14px;
  border-radius: 12px;
  background: #f7f9ff;
  color: var(--sub);
  font-size: 10.5px;
  text-align: center;
}
</style>
