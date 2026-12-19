<script setup lang="ts">
import { DemoBadge } from "@noopsy/ui";
import { report } from "../lib/fixtures";
</script>

<template>
  <section class="m-card">
    <span class="m-pill blue">{{ report.period }}</span>
    <h2 style="margin-top: 8px">{{ report.title }}</h2>
    <p>{{ report.summary }}</p>
    <DemoBadge />
  </section>

  <div class="m-section">三个维度</div>
  <div class="m-list">
    <div v-for="item in report.dimensions" :key="item.name" class="m-row">
      <span class="m-pill" :class="item.tone">{{ item.level }}</span>
      <div><b>{{ item.name }}</b><small>{{ item.note }}</small></div>
    </div>
  </div>

  <div class="m-section">可以这样说 / 先别这样说</div>
  <section class="m-card say-card">
    <h3 style="color: #0b7f6c">可以这样说</h3>
    <p v-for="line in report.say" :key="line">「{{ line }}」</p>
    <h3 style="margin-top: 12px; color: #c0392b">先别这样说</h3>
    <p v-for="line in report.avoid" :key="line">「{{ line }}」</p>
  </section>

  <div class="m-actions">
    <RouterLink class="btn" to="/courses">练习沟通话术</RouterLink>
    <RouterLink class="btn ghost" to="/consent">隐私说明</RouterLink>
  </div>
  <p class="m-note">报告不包含诊断结论。咨询内容属于孩子隐私，除危机情况外不会向家长披露。</p>
</template>
