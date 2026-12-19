<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import {
  api,
  ApiError,
  type AssessmentSessionDetail,
  type AssessmentTaskDetail,
} from "@noopsy/api-client";
import { DemoBadge } from "@noopsy/ui";

const props = defineProps<{ taskId: string }>();
const router = useRouter();

const task = ref<AssessmentTaskDetail | null>(null);
const session = ref<AssessmentSessionDetail | null>(null);
const loading = ref(true);
const starting = ref(false);
const submitting = ref(false);
const error = ref("");
const clientSeq = ref(0);
const startedAt = ref(0);
const saving = ref<Record<string, boolean>>({});

const answered = computed(() => (session.value ? Object.keys(session.value.answers).length : 0));
const total = computed(() => session.value?.total ?? task.value?.items.length ?? 0);
const progress = computed(() => (total.value ? Math.round((answered.value / total.value) * 100) : 0));
const complete = computed(() => total.value > 0 && answered.value >= total.value);

function errorText(cause: unknown, fallback: string) {
  return cause instanceof ApiError
    ? `${cause.message}${cause.code ? `（${cause.code}）` : ""}`
    : fallback;
}

async function loadTask() {
  loading.value = true;
  error.value = "";
  try {
    task.value = await api.getAssessmentTask(props.taskId);
  } catch (cause) {
    error.value = errorText(cause, "测评任务加载失败");
  } finally {
    loading.value = false;
  }
}

async function start() {
  if (starting.value) return;
  starting.value = true;
  error.value = "";
  try {
    const summary = await api.startAssessmentSession(props.taskId);
    try {
      session.value = await api.getAssessmentSession(summary.id);
    } catch (cause) {
      if (!task.value) throw cause;
      session.value = {
        ...summary,
        items: task.value.items,
        answers: {},
        answered: 0,
        total: task.value.items.length,
      };
      error.value = errorText(cause, "会话详情暂时不可用") + "，已进入兼容作答模式";
    }
    startedAt.value = Date.now();
  } catch (cause) {
    error.value = errorText(cause, "开始作答失败");
  } finally {
    starting.value = false;
  }
}

async function choose(itemId: string, value: number) {
  if (!session.value || saving.value[itemId]) return;
  const previous = session.value.answers[itemId];
  session.value.answers = { ...session.value.answers, [itemId]: value };
  saving.value = { ...saving.value, [itemId]: true };
  clientSeq.value += 1;
  try {
    await api.saveAnswers(session.value.id, [{ item_id: itemId, value }], clientSeq.value);
  } catch (cause) {
    if (previous === undefined) {
      const next = { ...session.value.answers };
      delete next[itemId];
      session.value.answers = next;
    } else {
      session.value.answers = { ...session.value.answers, [itemId]: previous };
    }
    error.value = errorText(cause, "答案保存失败，请重试");
  } finally {
    saving.value = { ...saving.value, [itemId]: false };
  }
}

async function submit() {
  if (!session.value || submitting.value) return;
  if (!complete.value) {
    error.value = `还有 ${total.value - answered.value} 题未作答，请完成后再提交。`;
    return;
  }
  submitting.value = true;
  error.value = "";
  try {
    await api.submitAssessment(session.value.id, {
      submitted_at: new Date().toISOString(),
      duration_seconds: Math.max(1, Math.round((Date.now() - startedAt.value) / 1000)),
      client_seq: clientSeq.value,
    });
    await router.replace({ name: "result", params: { sessionId: session.value.id } });
  } catch (cause) {
    error.value = errorText(cause, "提交失败，请稍后重试");
  } finally {
    submitting.value = false;
  }
}

onMounted(loadTask);
</script>

<template>
  <div>
    <RouterLink class="back" :to="{ name: 'assessments' }">‹ 返回测评列表</RouterLink>

    <div v-if="loading" class="empty">正在加载题目…</div>
    <div v-else-if="error && !task" class="error">{{ error }}</div>

    <template v-if="task && !session">
      <div class="card intro">
        <div class="row">
          <span class="tag">{{ task.instrument.name }}</span>
          <DemoBadge v-if="task.id === 'demo-task'" />
        </div>
        <h1>{{ task.title }}</h1>
        <p>{{ task.instrument.item_count }} 题 · 约 10 分钟 · 支持断点续答</p>
        <ul>
          <li>答案只用于生成支持建议，不构成诊断。</li>
          <li>可以随时退出，下次进入会从上次位置继续。</li>
          <li>如感到不适，可立即使用一键求助。</li>
        </ul>
        <button class="btn" type="button" :disabled="starting" @click="start">
          {{ starting ? "正在准备…" : "开始作答" }}
        </button>
      </div>
    </template>

    <template v-if="session">
      <div class="progress-card card">
        <div class="row">
          <strong>{{ session.task_title }}</strong>
          <span>{{ answered }}/{{ total }}</span>
        </div>
        <div class="track"><i :style="{ width: `${progress}%` }"></i></div>
      </div>

      <div v-if="error" class="error">{{ error }}</div>

      <div v-for="item in session.items" :key="item.id" class="card question">
        <div class="q-head">
          <span>第 {{ item.seq }} 题</span>
          <span v-if="saving[item.id]" class="saving">保存中…</span>
        </div>
        <h2>{{ item.stem }}</h2>
        <div class="options">
          <button
            v-for="option in item.options"
            :key="option.value"
            type="button"
            :class="{ active: Number(session.answers[item.id]) === option.value }"
            @click="choose(item.id, option.value)"
          >
            <span class="radio"></span>
            {{ option.label }}
          </button>
        </div>
      </div>

      <div class="submit-bar">
        <div>
          <strong>{{ answered }}/{{ total }}</strong>
          <span>已作答</span>
        </div>
        <button class="btn" type="button" :disabled="submitting || !complete" @click="submit">
          {{ submitting ? "提交中…" : "提交测评" }}
        </button>
      </div>
    </template>
  </div>
</template>

<style scoped>
.back {
  display: inline-block;
  margin: 4px 0 12px;
  color: var(--sub);
  font-size: 12px;
  text-decoration: none;
}

.row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.tag {
  color: var(--brand);
  font-size: 10.5px;
  font-weight: 700;
}

.intro h1 {
  margin: 12px 0 4px;
  font-size: 22px;
}

.intro p {
  margin: 0 0 12px;
  color: var(--sub);
  font-size: 12px;
}

.intro ul {
  margin: 0 0 18px;
  padding-left: 18px;
  color: var(--sub);
  font-size: 11.5px;
}

.intro li + li {
  margin-top: 4px;
}

.progress-card {
  position: sticky;
  top: 0;
  z-index: 2;
  margin-bottom: 12px;
  background: rgba(255, 255, 255, 0.96);
  backdrop-filter: blur(10px);
  font-size: 11px;
}

.track {
  height: 5px;
  margin-top: 8px;
  border-radius: 99px;
  background: #eef1f6;
  overflow: hidden;
}

.track i {
  display: block;
  height: 100%;
  border-radius: inherit;
  background: var(--brand);
  transition: width 0.2s ease;
}

.q-head {
  display: flex;
  justify-content: space-between;
  color: var(--sub);
  font-size: 10.5px;
}

.saving {
  color: var(--brand);
}

.question h2 {
  margin: 8px 0 12px;
  font-size: 15px;
  line-height: 1.55;
}

.options {
  display: grid;
  gap: 7px;
}

.options button {
  display: flex;
  align-items: center;
  gap: 9px;
  padding: 10px 12px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: #fff;
  color: var(--ink);
  font-size: 12.5px;
  text-align: left;
  cursor: pointer;
}

.options button.active {
  border-color: var(--brand);
  background: var(--brand-soft);
  color: var(--brand);
  font-weight: 700;
}

.radio {
  width: 14px;
  height: 14px;
  flex: none;
  border: 1.5px solid #c4c9d4;
  border-radius: 50%;
}

.options button.active .radio {
  border: 4px solid var(--brand);
  background: #fff;
}

.submit-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-top: 16px;
  padding: 12px 14px;
  border: 1px solid var(--line);
  border-radius: 14px;
  background: #fff;
}

.submit-bar strong,
.submit-bar span {
  display: block;
}

.submit-bar strong {
  font-size: 15px;
}

.submit-bar span {
  color: var(--sub);
  font-size: 10px;
}
</style>
