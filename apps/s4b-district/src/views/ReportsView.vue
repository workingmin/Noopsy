<script setup lang="ts">
import { ref } from "vue";
import { DemoBadge } from "@noopsy/ui";
import { reportHistory } from "../lib/fixtures";

const notice = ref("");

function generate() {
  notice.value = "演示版不生成真实文件；正式版将按当前口径生成 PDF 与 Excel，并记录导出人、范围与用途。";
}
</script>

<template>
  <div class="page-head">
    <h2>上报与导出</h2>
    <p>面向区教育局与信息中心的标准报表；导出内容默认聚合，敏感字段自动脱敏。</p>
  </div>

  <section class="report-grid">
    <article class="report-card">
      <span class="badge blue">月报</span>
      <h3>区级心理健康月报</h3>
      <p>普查覆盖、预警处置、咨询履约、督办闭环与下月计划。</p>
      <button class="btn small" type="button" @click="generate">生成 12 月月报</button>
    </article>
    <article class="report-card">
      <span class="badge green">学期报</span>
      <h3>学期心理健康工作报告</h3>
      <p>按学段与学校对比，含趋势、重点案例类型与改进建议。</p>
      <button class="btn ghost small" type="button" @click="generate">生成学期报</button>
    </article>
    <article class="report-card">
      <span class="badge orange">专项</span>
      <h3>红色预警处置复盘</h3>
      <p>仅事件级时间线与处置动作，不含学生身份与对话原文。</p>
      <button class="btn ghost small" type="button" @click="generate">生成复盘材料</button>
    </article>
  </section>

  <section class="panel">
    <div class="panel-head"><h3>上报记录 <DemoBadge /></h3><span class="muted">近 4 期</span></div>
    <table>
      <thead><tr><th>周期</th><th>范围</th><th>生成时间</th><th>状态</th><th>操作</th></tr></thead>
      <tbody>
        <tr v-for="item in reportHistory" :key="item.period + item.generated">
          <td><b>{{ item.period }}</b></td>
          <td>{{ item.scope }}</td>
          <td class="muted">{{ item.generated }}</td>
          <td><span class="badge" :class="item.state === '待生成' ? 'gray' : 'green'">{{ item.state }}</span></td>
          <td><button class="btn ghost small" type="button" @click="generate">下载</button></td>
        </tr>
      </tbody>
    </table>
  </section>

  <p v-if="notice" class="note-line">{{ notice }}</p>
  <p v-else class="note-line">导出审批：跨区县导出、含敏感字段导出与批量导出需信息中心审批；所有导出动作写入审计日志。</p>
</template>
