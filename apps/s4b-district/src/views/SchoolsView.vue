<script setup lang="ts">
import { DemoBadge } from "@noopsy/ui";
import { schoolComparison, stageRows } from "../lib/fixtures";
</script>

<template>
  <div class="page-head">
    <h2>学校对比</h2>
    <p>按普查覆盖率、预警处置率与咨询履约对比；仅展示学校汇总，不展示个人明细。</p>
  </div>

  <section class="cols">
    <div class="panel">
      <div class="panel-head"><h3>学校指标 <DemoBadge /></h3><span class="muted">2026 年 12 月</span></div>
      <table>
        <thead><tr><th>学校</th><th>学生数</th><th>普查覆盖率</th><th>预警</th><th>闭环率</th><th>咨询</th></tr></thead>
        <tbody>
          <tr v-for="item in schoolComparison" :key="item.name">
            <td><b>{{ item.name }}</b></td>
            <td>{{ item.students }}</td>
            <td>{{ item.coverage }}%</td>
            <td>{{ item.alerts }}</td>
            <td>{{ item.closed }}%</td>
            <td>{{ item.consult }}</td>
          </tr>
        </tbody>
      </table>
    </div>

    <div class="panel">
      <div class="panel-head"><h3>学段对比</h3><span class="muted">覆盖率 / 处置率</span></div>
      <div class="stage-list">
        <div v-for="item in stageRows" :key="item.stage" class="stage-row">
          <b>{{ item.stage }}</b>
          <div class="stage-bars">
            <span class="bar-row"><span>普查</span><span class="track"><i :style="{ width: item.coverage + '%' }"></i></span><b>{{ item.coverage }}%</b></span>
            <span class="bar-row"><span>处置</span><span class="track"><i class="teal" :style="{ width: item.handling + '%' }"></i></span><b>{{ item.handling }}%</b></span>
          </div>
        </div>
      </div>
      <p class="panel-note">样本小于 10 的学校不参与学段均值计算，避免小样本反推个人。</p>
    </div>
  </section>
</template>
