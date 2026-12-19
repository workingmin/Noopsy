<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { useRoute } from "vue-router";
import { api, ApiError, type AlertReviewInput, type StaffAlertDetail } from "@noopsy/api-client";
import {
  alertStatusLabel,
  formatDateTime,
  initials,
  levelClass,
  levelLabel,
  reasonText,
  slaText,
  sourceLabel,
} from "../lib/format";

const route = useRoute();
const id = computed(() => String(route.params.id));
const detail = ref<StaffAlertDetail | null>(null);
const loading = ref(true);
const submitting = ref(false);
const error = ref("");
const notice = ref("");

const decision = ref<AlertReviewInput["decision"]>("confirm");
const disposition = ref<NonNullable<AlertReviewInput["disposition"]>>("self_help");
const reason = ref("");

const canReview = computed(
  () => detail.value !== null && ["pending_review", "escalated"].includes(detail.value.status),
);

async function load() {
  loading.value = true;
  error.value = "";
  try {
    detail.value = await api.getStaffAlert(id.value);
  } catch (cause) {
    error.value = cause instanceof ApiError ? cause.message : "预警详情加载失败";
  } finally {
    loading.value = false;
  }
}

async function submit() {
  if (!detail.value || !canReview.value || submitting.value) return;
  if (!reason.value.trim()) {
    error.value = "复核依据必填";
    return;
  }
  submitting.value = true;
  error.value = "";
  notice.value = "";
  const payload: AlertReviewInput = { decision: decision.value, reason: reason.value.trim() };
  if (decision.value === "confirm") payload.disposition = disposition.value;
  try {
    const result = await api.reviewStaffAlert(id.value, payload, detail.value.version);
    notice.value =
      result.status === "confirmed" && result.case_id
        ? "已确认并建立个案，可在个案台账继续流转。"
        : `复核完成：${alertStatusLabel(result.status)}`;
    reason.value = "";
    await load();
  } catch (cause) {
    if (cause instanceof ApiError) {
      error.value = `${cause.message}${cause.code ? `（${cause.code}）` : ""}`;
      if (cause.status === 409) await load();
    } else {
      error.value = "复核提交失败";
    }
  } finally {
    submitting.value = false;
  }
}

watch(id, () => void load());
onMounted(load);
</script>

<template>
  <div>
    <div class="page-head">
      <h2>预警详情</h2>
      <p>查看命中依据与处置时间线，完成复核或升级。</p>
    </div>

    <div v-if="error" class="error" style="margin-bottom: 12px">{{ error }}</div>
    <div v-if="notice" class="note" style="margin-bottom: 12px">{{ notice }}</div>
    <div v-if="loading && !detail" class="empty">正在加载预警…</div>

    <template v-if="detail">
      <section class="detail-head">
        <div class="big">{{ initials(detail.student_name) }}</div>
        <div>
          <h3>
            {{ detail.student_name }}
            <span class="badge" :class="levelClass(detail.level)">{{ levelLabel(detail.level) }}预警</span>
            <span class="badge gray">{{ alertStatusLabel(detail.status) }}</span>
          </h3>
          <p>
            {{ detail.class_name }} · 来源 {{ sourceLabel(detail.source) }} · 触发
            {{ formatDateTime(detail.created_at) }}
          </p>
          <p v-if="detail.case">
            关联个案 {{ detail.case.id.slice(0, 8) }} · {{ detail.case.status }} ·
            {{ detail.case.owner_name || "未指派" }}
          </p>
        </div>
        <div class="right">
          <small>{{ canReview ? "剩余处置时限" : "当前状态" }}</small>
          <strong :style="{ color: detail.overdue ? 'var(--red)' : 'inherit' }">
            {{ canReview ? slaText(detail.sla_due_at, detail.overdue) : alertStatusLabel(detail.status) }}
          </strong>
          <div v-if="detail.case_id" style="margin-top: 8px">
            <RouterLink class="btn small" :to="{ name: 'case-detail', params: { id: detail.case_id } }">
              打开个案
            </RouterLink>
          </div>
        </div>
      </section>

      <section class="cols">
        <div class="stack">
          <div class="panel">
            <div class="panel-head"><h3>命中依据</h3></div>
            <div class="reason-list">
              <div v-for="(item, index) in detail.reasons" :key="index" class="reason">
                {{ reasonText(item) }}
                <small v-if="typeof item.code === 'string'">{{ item.code }}</small>
              </div>
              <div v-if="detail.reasons.length === 0" class="muted">暂无结构化依据。</div>
            </div>
          </div>

          <div class="panel">
            <div class="panel-head"><h3>处置时间线</h3></div>
            <div class="timeline">
              <div v-for="event in detail.events" :key="event.id" class="tl">
                <span class="dot" :class="event.to_status === 'excluded' ? 'green' : event.to_status === 'escalated' ? 'red' : ''" />
                <div>
                  <b>{{ event.action }} → {{ alertStatusLabel(event.to_status) }}</b>
                  <small>{{ formatDateTime(event.created_at) }} · {{ event.actor_name || "系统" }}</small>
                  <p v-if="event.note">{{ event.note }}</p>
                </div>
              </div>
              <div v-if="detail.events.length === 0" class="muted">暂无时间线记录。</div>
            </div>
          </div>
        </div>

        <div class="stack">
          <div class="panel">
            <div class="panel-head"><h3>复核处置</h3></div>
            <div v-if="!canReview" class="form-grid muted">
              当前预警已处于「{{ alertStatusLabel(detail.status) }}」，无需再次复核。
            </div>
            <form v-else class="form-grid" @submit.prevent="submit">
              <label class="field">
                <span>复核结论</span>
                <select v-model="decision">
                  <option value="confirm">确认风险并建立个案</option>
                  <option value="exclude">排除风险</option>
                  <option value="escalate">升级处置</option>
                </select>
              </label>
              <label v-if="decision === 'confirm'" class="field">
                <span>分流方向</span>
                <select v-model="disposition">
                  <option value="self_help">自助与观察</option>
                  <option value="refer_org">转介机构</option>
                  <option value="refer_medical">转介医疗</option>
                  <option value="follow_up">持续回访</option>
                </select>
              </label>
              <label class="field">
                <span>复核依据</span>
                <textarea v-model="reason" placeholder="记录核实方式、观察到的现象与处置判断" />
              </label>
              <button class="btn" type="submit" :disabled="submitting">
                {{ submitting ? "提交中…" : "提交复核" }}
              </button>
            </form>
          </div>

          <div class="note">
            <strong>权限提示</strong>
            <br />
            心理老师可复核与流转；班主任仅可查看本班关注等级。所有查看与操作都会写入审计日志。
          </div>
        </div>
      </section>
    </template>
  </div>
</template>
