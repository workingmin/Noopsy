<script setup lang="ts">
import { onMounted, ref, watch } from "vue";
import { api, ApiError, type StaffAlertSummary } from "@noopsy/api-client";
import {
  alertStatusLabel,
  formatDateTime,
  initials,
  levelClass,
  levelLabel,
  slaText,
  sourceLabel,
} from "../lib/format";

const status = ref("");
const level = ref("");
const items = ref<StaffAlertSummary[]>([]);
const cursor = ref<string | null>(null);
const hasMore = ref(false);
const loading = ref(true);
const error = ref("");

async function load(reset = true) {
  if (reset) {
    cursor.value = null;
    items.value = [];
  }
  loading.value = true;
  error.value = "";
  try {
    const page = await api.listStaffAlerts({
      status: status.value || undefined,
      level: level.value || undefined,
      limit: 20,
      cursor: reset ? undefined : cursor.value || undefined,
    });
    items.value = reset ? page.items : [...items.value, ...page.items];
    cursor.value = page.page.next_cursor;
    hasMore.value = page.page.has_more;
  } catch (cause) {
    error.value = cause instanceof ApiError ? cause.message : "预警队列加载失败";
  } finally {
    loading.value = false;
  }
}

watch([status, level], () => void load(true));
onMounted(() => void load(true));
</script>

<template>
  <div>
    <div class="page-head">
      <h2>预警队列</h2>
      <p>按等级、状态与来源筛选；红色与超时预警优先处置。</p>
    </div>

    <div class="toolbar">
      <select v-model="status" aria-label="状态筛选">
        <option value="">全部状态</option>
        <option value="pending_review">待复核</option>
        <option value="confirmed">已确认</option>
        <option value="escalated">已升级</option>
        <option value="excluded">已排除</option>
        <option value="closed">已关闭</option>
      </select>
      <select v-model="level" aria-label="等级筛选">
        <option value="">全部等级</option>
        <option value="red">红色</option>
        <option value="orange">橙色</option>
        <option value="yellow">黄色</option>
      </select>
      <button class="btn ghost small" type="button" :disabled="loading" @click="load(true)">刷新</button>
    </div>

    <div v-if="error" class="error" style="margin-bottom: 12px">{{ error }}</div>

    <div class="panel">
      <table>
        <thead>
          <tr>
            <th>学生</th>
            <th>等级</th>
            <th>来源</th>
            <th>状态</th>
            <th>处置时限</th>
            <th>触发时间</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="alert in items" :key="alert.id">
            <td>
              <div class="who">
                <span class="initials">{{ initials(alert.student_name) }}</span>
                <span>
                  {{ alert.student_name }}
                  <small>{{ alert.class_name }}</small>
                </span>
              </div>
            </td>
            <td><span class="badge" :class="levelClass(alert.level)">{{ levelLabel(alert.level) }}</span></td>
            <td>{{ sourceLabel(alert.source) }}</td>
            <td>{{ alertStatusLabel(alert.status) }}</td>
            <td :style="{ color: alert.overdue ? 'var(--red)' : 'inherit', fontWeight: alert.overdue ? 700 : 400 }">
              {{ slaText(alert.sla_due_at, alert.overdue) }}
            </td>
            <td>{{ formatDateTime(alert.created_at) }}</td>
            <td>
              <RouterLink class="btn small" :to="{ name: 'alert-detail', params: { id: alert.id } }">
                查看
              </RouterLink>
            </td>
          </tr>
          <tr v-if="!loading && items.length === 0">
            <td colspan="7" class="muted">没有符合条件的预警。</td>
          </tr>
          <tr v-if="loading && items.length === 0">
            <td colspan="7" class="muted">正在加载…</td>
          </tr>
        </tbody>
      </table>
    </div>

    <div v-if="hasMore" style="margin-top: 12px; text-align: center">
      <button class="btn ghost" type="button" :disabled="loading" @click="load(false)">
        {{ loading ? "加载中…" : "加载更多" }}
      </button>
    </div>
  </div>
</template>
