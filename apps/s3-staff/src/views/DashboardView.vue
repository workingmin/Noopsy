<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { api, ApiError, type SchoolDashboard, type StaffAlertSummary } from "@noopsy/api-client";
import {
  alertStatusLabel,
  formatDateTime,
  initials,
  levelClass,
  levelLabel,
  percent,
  slaText,
  sourceLabel,
} from "../lib/format";

const dashboard = ref<SchoolDashboard | null>(null);
const alerts = ref<StaffAlertSummary[]>([]);
const loading = ref(true);
const error = ref("");

const riskRows = computed(() => {
  const levels = dashboard.value?.risk_levels ?? {};
  const items = [
    { key: "red", label: "红色风险" },
    { key: "orange", label: "橙色风险" },
    { key: "yellow", label: "黄色风险" },
    { key: "green", label: "平稳" },
  ];
  return items.map((item) => ({ ...item, count: levels[item.key] ?? 0 }));
});

const riskMax = computed(() => Math.max(1, ...riskRows.value.map((row) => row.count)));

async function load() {
  loading.value = true;
  error.value = "";
  try {
    const [overview, queue] = await Promise.all([
      api.getSchoolDashboard(),
      api.listStaffAlerts({ status: "pending_review", limit: 6 }),
    ]);
    dashboard.value = overview;
    alerts.value = queue.items;
  } catch (cause) {
    error.value = cause instanceof ApiError ? cause.message : "工作台加载失败";
  } finally {
    loading.value = false;
  }
}

onMounted(load);
</script>

<template>
  <div>
    <div class="page-head">
      <h2>工作台</h2>
      <p>预警处置、测评完成率与今日待办；数据来自真实接口。</p>
    </div>

    <div v-if="error" class="error" style="margin-bottom: 12px">
      {{ error }}
      <button class="btn ghost small" type="button" style="margin-left: 8px" @click="load">重试</button>
    </div>
    <div v-if="loading" class="empty">正在加载工作台…</div>

    <template v-else-if="dashboard">
      <section class="kpi-grid">
        <div class="kpi">
          <small>在校学生</small>
          <b>{{ dashboard.totals.students }}</b>
          <span>测评目标 {{ dashboard.totals.targets }} 人次</span>
        </div>
        <div class="kpi">
          <small>测评完成率</small>
          <b>{{ percent(dashboard.totals.completion_rate, 1) }}</b>
          <span>已提交 {{ dashboard.totals.submitted }} · 进行中 {{ dashboard.totals.in_progress }}</span>
        </div>
        <div class="kpi">
          <small>待处置预警</small>
          <b :class="{ danger: dashboard.totals.alerts_pending > 0 }">{{ dashboard.totals.alerts_pending }}</b>
          <span :class="{ warn: dashboard.totals.alerts_overdue > 0 }">
            超时 {{ dashboard.totals.alerts_overdue }} 条
          </span>
        </div>
        <div class="kpi">
          <small>待完成学生</small>
          <b>{{ dashboard.totals.pending }}</b>
          <span>来自最近测评任务</span>
        </div>
      </section>

      <section class="cols">
        <div class="stack">
          <div class="panel">
            <div class="panel-head">
              <h3>待复核预警</h3>
              <RouterLink :to="{ name: 'alerts' }">查看全部 ›</RouterLink>
            </div>
            <table>
              <thead>
                <tr>
                  <th>学生</th>
                  <th>等级</th>
                  <th>来源</th>
                  <th>等待</th>
                  <th>状态</th>
                  <th></th>
                </tr>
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
                  <td :style="{ color: alert.overdue ? 'var(--red)' : 'inherit' }">
                    {{ slaText(alert.sla_due_at, alert.overdue) }}
                  </td>
                  <td>{{ alertStatusLabel(alert.status) }}</td>
                  <td>
                    <RouterLink class="btn small" :to="{ name: 'alert-detail', params: { id: alert.id } }">
                      处置
                    </RouterLink>
                  </td>
                </tr>
                <tr v-if="alerts.length === 0">
                  <td colspan="6" class="muted">当前没有待复核预警。</td>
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
            <div class="panel-head"><h3>预警等级分布</h3></div>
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
            <strong>演示说明</strong>
            <br />
            工作台、预警队列、个案与流转均为真实 API；班级看板只展示关注等级与处置状态，不展示家长端或学生端原始作答。
            数据截至 {{ formatDateTime(dashboard.generated_at) }}。
          </div>
        </div>
      </section>
    </template>
  </div>
</template>
