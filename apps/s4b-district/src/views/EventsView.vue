<script setup lang="ts">
import { computed, ref } from "vue";
import { DemoBadge } from "@noopsy/ui";
import { districtEvents } from "../lib/fixtures";

const level = ref("all");
const rows = computed(() => (level.value === "all" ? districtEvents : districtEvents.filter((item) => item.level === level.value)));
</script>

<template>
  <div class="page-head">
    <h2>预警与事件</h2>
    <p>只展示事件级信息，不包含学生姓名、班级与对话原文；学校端完成处置后同步状态。</p>
  </div>

  <div class="toolbar">
    <select v-model="level" aria-label="按等级筛选">
      <option value="all">全部等级</option>
      <option value="red">红色</option>
      <option value="orange">橙色</option>
      <option value="blue">进度事件</option>
    </select>
    <select aria-label="时间范围"><option>今日</option><option>近 7 天</option><option>本月</option></select>
    <DemoBadge />
  </div>

  <section class="panel">
    <div class="panel-head"><h3>事件流</h3><span class="muted">{{ rows.length }} 条</span></div>
    <table>
      <thead><tr><th>时间</th><th>等级</th><th>学校</th><th>事件</th><th>说明</th><th>操作</th></tr></thead>
      <tbody>
        <tr v-for="item in rows" :key="item.time + item.school + item.type">
          <td class="muted">{{ item.time }}</td>
          <td><span class="badge" :class="item.level">{{ item.type }}</span></td>
          <td>{{ item.school }}</td>
          <td>{{ item.note.split(' · ')[0] }}</td>
          <td class="muted">{{ item.note.split(' · ').slice(1).join(' · ') || '—' }}</td>
          <td><button class="btn ghost small" type="button">查看学校汇总</button></td>
        </tr>
      </tbody>
    </table>
  </section>

  <p class="note-line">红色事件实时推送至区教育局值班手机；橙色事件按日汇总。任何下钻个人信息的请求都需区级管理员双人审批并留痕。</p>
</template>
