<script setup lang="ts">
import { DemoBadge } from "@noopsy/ui";
import { qualityMetrics, qualityRecords } from "../../lib/fixtures";
</script>

<template>
  <div class="page-head">
    <h2>履约质控</h2>
    <p>首访及时率、记录归档、履约完成率与危机预案；本月无超时升级事件。</p>
  </div>

  <section class="kpi-grid">
    <div v-for="item in qualityMetrics" :key="item.label" class="kpi">
      <small>{{ item.label }}</small>
      <b :class="{ danger: !item.ok }">{{ item.value }}</b>
      <span>目标 {{ item.target }}</span>
    </div>
  </section>

  <section class="cols">
    <div class="panel">
      <div class="panel-head"><h3>记录抽检 <DemoBadge /></h3><span class="muted">本周抽检 12 份</span></div>
      <div class="record-list">
        <div v-for="item in qualityRecords" :key="item.client" class="record-item">
          <span class="badge" :class="item.tone">{{ item.state }}</span>
          <div><b>{{ item.client }}</b><small>{{ item.note }}</small></div>
        </div>
      </div>
    </div>
    <div class="panel">
      <div class="panel-head"><h3>质控规则</h3></div>
      <div class="note-list">
        <p>首访须在派单后 48 小时内完成，超时自动升级至机构负责人。</p>
        <p>咨询记录须在会话结束后 24 小时内归档，逾期计入质控。</p>
        <p>橙色及以上个案每周复核一次，红色个案需督导会签。</p>
        <p>家长与学校只能看到预约与风险摘要，不能查看咨询逐字记录。</p>
      </div>
    </div>
  </section>
</template>
