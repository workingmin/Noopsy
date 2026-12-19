<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { api, ApiError, type AssessmentResult } from "@noopsy/api-client";

const props = defineProps<{ sessionId: string }>();

const result = ref<AssessmentResult | null>(null);
const loading = ref(true);
const error = ref("");

const riskLabel: Record<string, string> = {
  green: "状态平稳",
  yellow: "需要关注",
  orange: "建议尽快沟通",
  red: "需要立即支持",
};

const riskClass = computed(() => result.value?.risk_level ?? "yellow");
const dimensions = computed(() =>
  Object.entries(result.value?.dimension_scores ?? {}).map(([key, value]) => ({
    key,
    value: Math.round(value),
  })),
);
const validityText = computed(() => {
  const value = result.value?.validity as { valid?: boolean; reason?: string } | undefined;
  if (!value || value.valid !== false) return null;
  return value.reason || "作答时长或一致性提示，建议老师复核。";
});

async function load(attempt = 0) {
  loading.value = !result.value;
  error.value = "";
  try {
    result.value = await api.getAssessmentResult(props.sessionId);
  } catch (cause) {
    if (attempt < 4) {
      setTimeout(() => void load(attempt + 1), 700);
      return;
    }
    error.value = cause instanceof ApiError ? cause.message : "结果加载失败";
  } finally {
    loading.value = false;
  }
}

onMounted(() => load());
</script>

<template>
  <div>
    <div class="page-head">
      <h1>测评结果</h1>
      <p>结果用于支持你，不构成诊断，也不代表你“有问题”。</p>
    </div>

    <div v-if="loading" class="empty">正在生成结果…</div>
    <div v-else-if="error" class="error">{{ error }}</div>

    <template v-if="result">
      <div class="score-card" :class="riskClass">
        <span class="risk">{{ riskLabel[result.risk_level] || result.risk_level }}</span>
        <strong>{{ Math.round(result.total_score) }}</strong>
        <small>总分 · 仅供支持参考</small>
      </div>

      <div class="card">
        <div class="card-title">维度分数</div>
        <div v-for="item in dimensions" :key="item.key" class="dimension">
          <div class="dimension-head">
            <span>{{ item.key }}</span>
            <strong>{{ item.value }}</strong>
          </div>
          <div class="track"><i :style="{ width: `${Math.min(100, item.value)}%` }"></i></div>
        </div>
      </div>

      <div v-if="validityText" class="notice">
        <strong>效度提示</strong>
        <span>{{ validityText }}</span>
      </div>

      <div v-if="result.alert_level" class="alert" :class="result.alert_level">
        已为你安排一次老师沟通；值班老师会尽快联系。你不必一个人扛着。
      </div>

      <div class="actions">
        <RouterLink class="btn" :to="{ name: 'ai' }">和 AI 聊聊</RouterLink>
        <RouterLink class="btn danger" :to="{ name: 'help' }">我现在需要帮助</RouterLink>
        <RouterLink class="btn ghost" :to="{ name: 'home' }">回到首页</RouterLink>
      </div>

      <div class="foot-note">
        本页分数、维度与预警来自真实测评链路；AI 解读与成长曲线仍为演示数据。
      </div>
    </template>
  </div>
</template>

<style scoped>
.score-card {
  display: flex;
  align-items: center;
  flex-direction: column;
  gap: 2px;
  padding: 24px 16px;
  border-radius: 20px;
  background: linear-gradient(180deg, #eaf0ff, #fff);
  color: var(--brand);
  text-align: center;
}

.score-card.yellow {
  background: linear-gradient(180deg, #fff5e5, #fff);
  color: #b45309;
}

.score-card.orange {
  background: linear-gradient(180deg, #ffedd5, #fff);
  color: #c2410c;
}

.score-card.red {
  background: linear-gradient(180deg, #fee2e2, #fff);
  color: #b91c1c;
}

.risk {
  font-size: 12px;
  font-weight: 700;
}

.score-card strong {
  font-size: 48px;
  line-height: 1.1;
  letter-spacing: -0.04em;
}

.score-card small {
  color: var(--sub);
  font-size: 10.5px;
}

.card {
  margin-top: 12px;
}

.card-title {
  margin-bottom: 12px;
  font-size: 12.5px;
  font-weight: 700;
}

.dimension + .dimension {
  margin-top: 10px;
}

.dimension-head {
  display: flex;
  justify-content: space-between;
  color: var(--sub);
  font-size: 11px;
}

.dimension-head strong {
  color: var(--ink);
}

.track {
  height: 6px;
  margin-top: 5px;
  border-radius: 99px;
  background: #eef1f6;
  overflow: hidden;
}

.track i {
  display: block;
  height: 100%;
  border-radius: inherit;
  background: var(--brand);
}

.notice {
  display: flex;
  flex-direction: column;
  gap: 2px;
  margin-top: 12px;
  padding: 12px 14px;
  border-radius: 12px;
  background: #fff5e5;
  color: #92400e;
  font-size: 11px;
}

.alert {
  margin-top: 12px;
  padding: 14px;
  border-radius: 12px;
  background: #fef2f2;
  color: #991b1b;
  font-size: 12px;
  font-weight: 600;
}

.actions {
  display: grid;
  gap: 8px;
  margin-top: 16px;
}

.actions .btn {
  width: 100%;
}

.foot-note {
  margin-top: 16px;
  color: #98a2b3;
  font-size: 10px;
  text-align: center;
}
</style>
