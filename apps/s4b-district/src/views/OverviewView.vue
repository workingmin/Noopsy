<script setup lang="ts">
import { DemoBadge } from "@noopsy/ui";
import { boardKpis, districtEvents, districtKpis, schoolRisk, stageRows, supervisions } from "../lib/fixtures";
</script>

<template>
  <div class="page-head">
    <h2>区域态势总览</h2>
    <p>云栖区 · 42 所学校在线 · 数据延迟小于 3 分钟 · 默认聚合，样本小于 10 自动抑制。</p>
  </div>

  <section class="district-board">
    <header class="board-head">
      <div>
        <span class="board-kicker">YUNQI DISTRICT · MENTAL HEALTH OVERVIEW</span>
        <h3>云栖区心理健康态势</h3>
      </div>
      <div class="board-clock">
        <b>15:42:08</b>
        <span>2026-12-19 周六 · 实时</span>
      </div>
    </header>

    <div class="board-kpis">
      <div v-for="item in boardKpis" :key="item.label" class="board-kpi">
        <small>{{ item.label }}</small>
        <b :class="item.tone">{{ item.value }}</b>
        <span>{{ item.note }}</span>
      </div>
    </div>

    <div class="board-grid">
      <div class="board-panel">
        <div class="board-panel-head"><h4>学校风险分布</h4><span>按今日预警等级着色</span></div>
        <div class="school-grid">
          <div v-for="item in schoolRisk" :key="item.name" class="school-chip" :class="item.level">
            <b>{{ item.name }}</b>
            <i></i>{{ item.label }}
            <span class="school-status">{{ item.status }}</span>
          </div>
        </div>
      </div>
      <div class="board-panel">
        <div class="board-panel-head"><h4>今日事件</h4><span>已脱敏 · 仅事件级</span></div>
        <div class="board-events">
          <div v-for="item in districtEvents" :key="item.time + item.school" class="board-event">
            <span class="be-time">{{ item.time }}</span>
            <span class="be-badge" :class="item.level">{{ item.level === 'red' ? '红' : item.level === 'orange' ? '橙' : '蓝' }}</span>
            <span class="be-text"><b>{{ item.school }}</b> {{ item.note }}</span>
          </div>
        </div>
      </div>
    </div>

    <div class="board-ticker">
      实时 · 全区 42 所学校在线 · 今日 AI 对话 12,486 次 · 风险识别命中 37 次 · 转人工 12 次 · 咨询履约 96.4% · 平均首字响应 1.4s
    </div>
  </section>

  <section class="kpi-grid">
    <div v-for="item in districtKpis" :key="item.label" class="kpi">
      <small>{{ item.label }}</small>
      <b :class="item.tone">{{ item.value }}</b>
      <span>{{ item.note }}</span>
    </div>
  </section>

  <section class="cols">
    <div class="panel">
      <div class="panel-head"><h3>学段对比 <DemoBadge /></h3><span class="muted">普查覆盖率 / 处置率</span></div>
      <div class="stage-list">
        <div v-for="item in stageRows" :key="item.stage" class="stage-row">
          <b>{{ item.stage }}</b>
          <div class="stage-bars">
            <span class="bar-row"><span>普查</span><span class="track"><i :style="{ width: item.coverage + '%' }"></i></span><b>{{ item.coverage }}%</b></span>
            <span class="bar-row"><span>处置</span><span class="track"><i class="teal" :style="{ width: item.handling + '%' }"></i></span><b>{{ item.handling }}%</b></span>
          </div>
        </div>
      </div>
    </div>
    <div class="panel">
      <div class="panel-head"><h3>待督办 <DemoBadge /></h3><RouterLink to="/supervisions">督办工作台 ›</RouterLink></div>
      <div class="supervision-mini">
        <div v-for="item in supervisions.slice(0, 4)" :key="item.id" class="mini-row">
          <span class="badge" :class="item.level">{{ item.due }}</span>
          <div><b>{{ item.school }}</b><small>{{ item.subject }}</small></div>
        </div>
      </div>
    </div>
  </section>
</template>
