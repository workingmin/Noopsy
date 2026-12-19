<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useBranding } from "@noopsy/config";
import { api, ApiError, type SchoolDashboard, type StaffAlertSummary } from "@noopsy/api-client";
import {
  formatDateTime,
  initials,
  levelClass,
  levelLabel,
  percent,
  slaText,
  sourceLabel,
} from "../lib/format";

const { branding } = useBranding();
const dashboard = ref<SchoolDashboard | null>(null);
const alerts = ref<StaffAlertSummary[]>([]);
const loading = ref(true);
const error = ref("");
const staffBase =
  window.location.port === "5176"
    ? `${window.location.protocol}//${window.location.hostname}:5175/`
    : "/staff/";

const riskRows = computed(() => {
  const levels = dashboard.value?.risk_levels ?? {};
  return [
    { key: "red", label: "红色风险" },
    { key: "orange", label: "橙色风险" },
    { key: "yellow", label: "黄色风险" },
    { key: "green", label: "平稳" },
  ].map((item) => ({ ...item, count: levels[item.key] ?? 0 }));
});
const riskMax = computed(() => Math.max(1, ...riskRows.value.map((row) => row.count)));

async function load() {
  loading.value = true;
  error.value = "";
  try {
    const [overview, queue] = await Promise.all([
      api.getSchoolConsoleDashboard(),
      api.listSchoolAlerts({ status: "pending_review", limit: 8 }),
    ]);
    dashboard.value = overview;
    alerts.value = queue.items;
  } catch (cause) {
    error.value = cause instanceof ApiError ? cause.message : "驾驶舱加载失败";
  } finally {
    loading.value = false;
  }
}

onMounted(load);
</script>

<template>
  <div>
    <div class="page-head">
      <h2>{{ branding.schoolName }} · 校级驾驶舱</h2>
      <p>测评完成率、风险分布与待复核预警；数字与 S3 同口径。</p>
    </div>

    <div v-if="error" class="error" style="margin-bottom: 12px">
      {{ error }}
      <button class="btn ghost small" type="button" style="margin-left: 8px" @click="load">重试</button>
    </div>
    <div v-if="loading" class="empty">正在加载驾驶舱…</div>

    <template v-else-if="dashboard">
      <section class="kpi-grid">
        <div class="kpi">
          <small>在校学生</small>
          <b>{{ dashboard.totals.students }}</b>
          <span>测评目标 {{ dashboard.totals.targets }} 人次</span>
        </div>
        <div class="kpi">
          <small>本学期测评完成率</small>
          <b>{{ percent(dashboard.totals.completion_rate, 1) }}</b>
          <span>已提交 {{ dashboard.totals.submitted }} · 待完成 {{ dashboard.totals.pending }}</span>
        </div>
        <div class="kpi">
          <small>待复核预警</small>
          <b :class="{ danger: dashboard.totals.alerts_pending > 0 }">{{ dashboard.totals.alerts_pending }}</b>
          <span :class="{ warn: dashboard.totals.alerts_overdue > 0 }">超时 {{ dashboard.totals.alerts_overdue }} 条</span>
        </div>
        <div class="kpi">
          <small>进行中测评</small>
          <b>{{ dashboard.totals.in_progress }}</b>
          <span>学生可断点续答</span>
        </div>
      </section>

      <section class="cols">
        <div class="stack">
          <div class="panel">
            <div class="panel-head">
              <h3>待复核与超时预警</h3>
              <a :href="staffBase">前往 S3 处置 ›</a>
            </div>
            <table>
              <thead>
                <tr><th>学生</th><th>等级</th><th>来源</th><th>时限</th><th>触发时间</th></tr>
              </thead>
              <tbody>
                <tr v-for="alert in alerts" :key="alert.id">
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
                  <td :style="{ color: alert.overdue ? 'var(--red)' : 'inherit', fontWeight: alert.overdue ? 700 : 400 }">
                    {{ slaText(alert.sla_due_at, alert.overdue) }}
                  </td>
                  <td>{{ formatDateTime(alert.created_at) }}</td>
                </tr>
                <tr v-if="alerts.length === 0">
                  <td colspan="5" class="muted">当前没有待复核预警。</td>
                </tr>
              </tbody>
            </table>
          </div>

          <div class="panel">
            <div class="panel-head"><h3>测评任务完成率</h3></div>
            <table>
              <thead>
                <tr><th>任务</th><th>状态</th><th>目标</th><th>已提交</th><th>完成率</th></tr>
              </thead>
              <tbody>
                <tr v-for="task in dashboard.tasks" :key="task.id">
                  <td>{{ task.title }}</td>
                  <td>{{ task.status }}</td>
                  <td>{{ task.targets }}</td>
                  <td>{{ task.submitted }}</td>
                  <td>{{ percent(task.completion_rate, 1) }}</td>
                </tr>
                <tr v-if="dashboard.tasks.length === 0">
                  <td colspan="5" class="muted">暂无测评任务。</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <div class="stack">
          <div class="panel">
            <div class="panel-head"><h3>风险分布</h3></div>
            <div class="bars">
              <div v-for="row in riskRows" :key="row.key" class="bar-row">
                <span class="name">{{ row.label }}</span>
                <div class="track">
                  <i
                    :style="{
                      width: `${Math.round((row.count / riskMax) * 100)}%`,
                      background:
                        row.key === 'red'
                          ? '#e5484d'
                          : row.key === 'orange'
                            ? '#f59e0b'
                            : row.key === 'yellow'
                              ? '#2f6bff'
                              : '#0fa98f',
                    }"
                  />
                </div>
                <b>{{ row.count }}</b>
              </div>
            </div>
          </div>

          <div class="panel">
            <div class="panel-head"><h3>预警等级</h3></div>
            <div class="bars">
              <div v-for="key in ['red', 'orange', 'yellow']" :key="key" class="bar-row">
                <span class="name">{{ levelLabel(key) }}</span>
                <div class="track">
                  <i
                    :style="{
                      width: `${Math.min(100, (dashboard.alert_levels[key] ?? 0) * 25)}%`,
                      background: key === 'red' ? '#e5484d' : key === 'orange' ? '#f59e0b' : '#2f6bff',
                    }"
                  />
                </div>
                <b>{{ dashboard.alert_levels[key] ?? 0 }}</b>
              </div>
            </div>
          </div>

          <div class="note">
            <strong>使用说明</strong>
            <br />
            校级端只看聚合与关注等级，不展示原始作答和咨询内容。数字截至
            {{ formatDateTime(dashboard.generated_at) }}，与 S3 使用同一聚合接口。
          </div>
        </div>
      </section>
    </template>
  </div>
</template>
