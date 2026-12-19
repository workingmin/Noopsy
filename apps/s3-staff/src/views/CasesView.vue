<script setup lang="ts">
import { onMounted, ref, watch } from "vue";
import { api, ApiError, type StaffCaseSummary } from "@noopsy/api-client";
import { caseStatusLabel, formatDateTime, initials, levelClass, levelLabel } from "../lib/format";

const status = ref("");
const items = ref<StaffCaseSummary[]>([]);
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
    const page = await api.listStaffCases({
      status: status.value || undefined,
      limit: 20,
      cursor: reset ? undefined : cursor.value || undefined,
    });
    items.value = reset ? page.items : [...items.value, ...page.items];
    cursor.value = page.page.next_cursor;
    hasMore.value = page.page.has_more;
  } catch (cause) {
    error.value = cause instanceof ApiError ? cause.message : "个案列表加载失败";
  } finally {
    loading.value = false;
  }
}

watch(status, () => void load(true));
onMounted(() => void load(true));
</script>

<template>
  <div>
    <div class="page-head">
      <h2>个案台账</h2>
      <p>从预警确认生成的个案，按状态流转并保留处置记录。</p>
    </div>

    <div class="toolbar">
      <select v-model="status" aria-label="状态筛选">
        <option value="">全部状态</option>
        <option value="self_help">自助</option>
        <option value="retest">复测</option>
        <option value="referred_org">转介机构</option>
        <option value="referred_medical">转介医疗</option>
        <option value="serving">服务中</option>
        <option value="follow_up">回访中</option>
        <option value="closed">已结案</option>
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
            <th>状态</th>
            <th>负责人</th>
            <th>建立时间</th>
            <th>最近更新</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="item in items" :key="item.id">
            <td>
              <div class="who">
                <span class="initials">{{ initials(item.student_name) }}</span>
                <span>
                  {{ item.student_name }}
                  <small>{{ item.class_name }}</small>
                </span>
              </div>
            </td>
            <td><span class="badge" :class="levelClass(item.level)">{{ levelLabel(item.level) }}</span></td>
            <td>{{ caseStatusLabel(item.status) }}</td>
            <td>{{ item.owner_name || "未指派" }}</td>
            <td>{{ formatDateTime(item.opened_at) }}</td>
            <td>{{ formatDateTime(item.updated_at) }}</td>
            <td>
              <RouterLink class="btn small" :to="{ name: 'case-detail', params: { id: item.id } }">
                查看
              </RouterLink>
            </td>
          </tr>
          <tr v-if="!loading && items.length === 0">
            <td colspan="7" class="muted">没有符合条件的个案。</td>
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
