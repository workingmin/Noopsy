<script setup lang="ts">
import { DemoBadge } from "@noopsy/ui";
import { slaMetrics, tickets } from "../lib/fixtures";
</script>

<template>
  <div class="page-head">
    <h2>工单与 SLA</h2>
    <p>进行中 5 · 今日新增 3 · 本周关闭 21 · 超时 1（已升级）</p>
  </div>

  <section class="kpi-grid">
    <div v-for="item in slaMetrics" :key="item.label" class="kpi">
      <small>{{ item.label }}</small>
      <b :class="{ danger: item.label === '本周超时' }">{{ item.value }}</b>
      <span>{{ item.note }}</span>
    </div>
  </section>

  <div class="toolbar">
    <select aria-label="优先级"><option>全部优先级</option><option>P1</option><option>P2</option><option>P3</option></select>
    <select aria-label="状态"><option>进行中</option><option>全部状态</option><option>已关闭</option></select>
    <DemoBadge />
  </div>

  <section class="panel">
    <div class="panel-head"><h3>工单列表</h3><span class="muted">按剩余 SLA 排序</span></div>
    <table>
      <thead><tr><th>工单</th><th>来源</th><th>主题</th><th>优先级</th><th>负责人</th><th>剩余 SLA</th><th>操作</th></tr></thead>
      <tbody>
        <tr v-for="item in tickets" :key="item.id">
          <td class="muted">{{ item.id }}</td>
          <td>{{ item.source }}</td>
          <td>{{ item.subject }}</td>
          <td><span class="badge" :class="item.level === 'P1' ? 'red' : item.level === 'P2' ? 'orange' : 'gray'">{{ item.level }}</span></td>
          <td>{{ item.owner }}</td>
          <td :class="item.overdue ? 'overdue' : 'muted'">{{ item.due }}</td>
          <td><button class="btn ghost small" type="button">查看</button></td>
        </tr>
      </tbody>
    </table>
  </section>

  <p class="note-line">P1 15 分钟首响 / 4 小时解决；P2 30 分钟首响 / 8 小时解决；P3 1 个工作日首响 / 3 个工作日解决。演示版操作不写入工单系统。</p>
</template>
