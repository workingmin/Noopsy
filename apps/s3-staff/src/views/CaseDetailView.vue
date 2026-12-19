<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { useRoute } from "vue-router";
import { api, ApiError, type StaffCaseDetail } from "@noopsy/api-client";
import { caseStatusLabel, formatDateTime, initials, levelClass, levelLabel } from "../lib/format";

type TransitionOption = { action: string; to: string; label: string };

const transitions: Record<string, TransitionOption[]> = {
  self_help: [
    { action: "submit_retest", to: "retest", label: "转入复测" },
    { action: "refer_org", to: "referred_org", label: "转介机构" },
  ],
  retest: [
    { action: "refer_org", to: "referred_org", label: "转介机构" },
    { action: "close", to: "closed", label: "结案" },
  ],
  referred_org: [{ action: "start_serving", to: "serving", label: "开始服务" }],
  referred_medical: [{ action: "start_serving", to: "serving", label: "开始服务" }],
  serving: [
    { action: "start_follow_up", to: "follow_up", label: "转入回访" },
    { action: "refer_medical", to: "referred_medical", label: "转介医疗" },
  ],
  follow_up: [{ action: "close", to: "closed", label: "结案" }],
  closed: [{ action: "reopen", to: "serving", label: "重新开启" }],
};

const actionLabels: Record<string, string> = {
  case_created: "建立个案",
  start_serving: "开始服务",
  start_follow_up: "转入回访",
  refer_org: "转介机构",
  refer_medical: "转介医疗",
  close: "结案",
  reopen: "重新开启",
  submit_retest: "转入复测",
};

const route = useRoute();
const id = computed(() => String(route.params.id));
const detail = ref<StaffCaseDetail | null>(null);
const loading = ref(true);
const submitting = ref(false);
const error = ref("");
const notice = ref("");

const selectedAction = ref("");
const reason = ref("");
const options = computed(() => (detail.value ? transitions[detail.value.status] ?? [] : []));

async function load() {
  loading.value = true;
  error.value = "";
  try {
    detail.value = await api.getStaffCase(id.value);
    selectedAction.value = transitions[detail.value.status]?.[0]?.action ?? "";
  } catch (cause) {
    error.value = cause instanceof ApiError ? cause.message : "个案详情加载失败";
  } finally {
    loading.value = false;
  }
}

async function submit() {
  if (!detail.value || !selectedAction.value || submitting.value) return;
  const option = options.value.find((item) => item.action === selectedAction.value);
  if (!option) return;
  submitting.value = true;
  error.value = "";
  notice.value = "";
  try {
    const result = await api.transitionStaffCase(
      id.value,
      { action: option.action, to_status: option.to, reason: reason.value.trim() },
      detail.value.version,
    );
    notice.value = `状态已更新为「${caseStatusLabel(result.status)}」`;
    reason.value = "";
    await load();
  } catch (cause) {
    if (cause instanceof ApiError) {
      error.value = `${cause.message}${cause.code ? `（${cause.code}）` : ""}`;
      if (cause.status === 409) await load();
    } else {
      error.value = "状态流转失败";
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
      <h2>个案详情</h2>
      <p>处置记录、状态流转与关联预警。</p>
    </div>

    <div v-if="error" class="error" style="margin-bottom: 12px">{{ error }}</div>
    <div v-if="notice" class="note" style="margin-bottom: 12px">{{ notice }}</div>
    <div v-if="loading && !detail" class="empty">正在加载个案…</div>

    <template v-if="detail">
      <section class="detail-head">
        <div class="big">{{ initials(detail.student_name) }}</div>
        <div>
          <h3>
            {{ detail.student_name }}
            <span class="badge" :class="levelClass(detail.level)">{{ levelLabel(detail.level) }}</span>
            <span class="badge gray">{{ caseStatusLabel(detail.status) }}</span>
          </h3>
          <p>{{ detail.class_name }} · 负责人 {{ detail.owner_name || "未指派" }}</p>
          <p>建立 {{ formatDateTime(detail.opened_at) }} · 更新 {{ formatDateTime(detail.updated_at) }}</p>
        </div>
        <div class="right">
          <small>关联预警</small>
          <div style="margin-top: 6px">
            <RouterLink class="btn small ghost" :to="{ name: 'alert-detail', params: { id: detail.alert_id } }">
              查看预警
            </RouterLink>
          </div>
        </div>
      </section>

      <section class="cols">
        <div class="stack">
          <div class="panel">
            <div class="panel-head"><h3>处置记录</h3></div>
            <div class="timeline">
              <div v-for="action in detail.actions" :key="action.id" class="tl">
                <span class="dot green" />
                <div>
                  <b>{{ actionLabels[action.action_type] || action.action_type }}</b>
                  <small>{{ formatDateTime(action.occurred_at) }} · 可见范围 {{ action.visibility }}</small>
                </div>
              </div>
              <div v-if="detail.actions.length === 0" class="muted">暂无处置记录。</div>
            </div>
          </div>
        </div>

        <div class="stack">
          <div class="panel">
            <div class="panel-head"><h3>状态流转</h3></div>
            <div v-if="options.length === 0" class="form-grid muted">当前状态没有可执行动作。</div>
            <form v-else class="form-grid" @submit.prevent="submit">
              <label class="field">
                <span>执行动作</span>
                <select v-model="selectedAction">
                  <option v-for="option in options" :key="option.action" :value="option.action">
                    {{ option.label }} → {{ caseStatusLabel(option.to) }}
                  </option>
                </select>
              </label>
              <label class="field">
                <span>流转说明</span>
                <textarea v-model="reason" placeholder="记录会商结论、转介对象或回访安排" />
              </label>
              <button class="btn" type="submit" :disabled="submitting">
                {{ submitting ? "提交中…" : "提交流转" }}
              </button>
            </form>
          </div>

          <div class="note">
            <strong>演示说明</strong>
            <br />
            个案状态、处置记录与预警关联均为真实 API。流转会写入审计日志；家长端可见范围不在此处展开。
          </div>
        </div>
      </section>
    </template>
  </div>
</template>
