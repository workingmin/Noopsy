<script setup lang="ts">
import { DemoBadge } from "@noopsy/ui";
import { useBranding } from "@noopsy/config";
import { weekSummary } from "../lib/fixtures";

const { branding } = useBranding();
</script>

<template>
  <section class="m-card hero-card">
    <div class="hero-top">
      <div>
        <span class="m-pill orange">需要关注</span>
        <h2>小满最近有点累</h2>
        <p>{{ branding.schoolName }} · {{ branding.className }} · 本周状态摘要</p>
      </div>
      <span class="avatar-lg">林</span>
    </div>
    <div class="m-grid-2" style="margin-top: 14px">
      <div class="m-stat"><small>本周情绪低落</small><b>{{ weekSummary.moodDownDays }}<em> 天</em></b></div>
      <div class="m-stat"><small>平均睡眠</small><b>{{ weekSummary.averageSleep }}<em> h</em></b></div>
      <div class="m-stat"><small>主动倾诉</small><b>{{ weekSummary.activeTalks }}<em> 次</em></b></div>
      <div class="m-stat"><small>待办提醒</small><b>{{ weekSummary.attention }}<em> 项</em></b></div>
    </div>
  </section>

  <div class="m-section">本周建议 <DemoBadge /></div>
  <section class="m-card tip-card">
    <p>{{ weekSummary.suggestion }}</p>
    <div class="m-actions">
      <RouterLink class="btn small" to="/courses">去家长课堂</RouterLink>
      <RouterLink class="btn ghost small" to="/report">查看报告</RouterLink>
    </div>
  </section>

  <div class="m-section">待办 <RouterLink to="/report">全部 ›</RouterLink></div>
  <div class="m-list">
    <div class="m-row">
      <span class="time">▤</span>
      <div><b>查看孩子期中成长报告</b><small>了解三个维度与可说/别说建议</small></div>
      <RouterLink class="btn small" to="/report">查看</RouterLink>
    </div>
    <div class="m-row">
      <span class="time">◈</span>
      <div><b>考后沟通，先别问排名</b><small>音频 · 8 分钟 · 本周主题</small></div>
      <RouterLink class="btn small ghost" to="/courses">去学习</RouterLink>
    </div>
  </div>

  <div class="m-section">需要时</div>
  <section class="m-card crisis-card">
    <h3>孩子出现危机时怎么办？</h3>
    <p>保持陪伴、移除危险物品、联系心理老师，必要时拨打 120。你不需要独自处理。</p>
    <a class="btn small ghost" href="/student/">打开学生端</a>
  </section>
</template>
