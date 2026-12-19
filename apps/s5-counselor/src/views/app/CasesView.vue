<script setup lang="ts">
import { DemoBadge } from "@noopsy/ui";
import { myCases } from "../../lib/fixtures";

const levelText: Record<string, string> = {
  red: "红色",
  orange: "橙色",
  yellow: "黄色",
  green: "平稳",
};
</script>

<template>
  <section class="m-card">
    <h2>我的个案</h2>
    <p>共 {{ myCases.length }} 个 · 咨询内容与身份信息均已脱敏展示。</p>
    <DemoBadge />
  </section>

  <div class="m-section">按最近预约排序</div>
  <div class="m-list">
    <RouterLink v-for="item in myCases" :key="item.id" class="m-row case-row" to="/app/record">
      <span class="m-pill" :class="item.level">{{ levelText[item.level] }}</span>
      <div class="case-main">
        <b>{{ item.name }} · {{ item.grade }}</b>
        <small>{{ item.note }}</small>
        <small>下次 {{ item.next }} · {{ item.status }}</small>
      </div>
      <span v-if="item.unread" class="unread">{{ item.unread }}</span>
    </RouterLink>
  </div>

  <p class="m-note">
    仅展示与当前咨询师建立服务关系的个案。学校端与家长端看不到咨询逐字记录；如需转介，系统只共享摘要与风险等级。
  </p>
</template>
