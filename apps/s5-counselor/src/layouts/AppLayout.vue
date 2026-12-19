<script setup lang="ts">
import { MobileLayout } from "@noopsy/ui";

const nav = [
  { to: "/app", label: "今日", icon: "⌂" },
  { to: "/app/cases", label: "个案", icon: "▤" },
  { to: "/app/record", label: "记录", icon: "✎" },
  { to: "/app/profile", label: "我的", icon: "◉" },
];
</script>

<template>
  <MobileLayout
    title="咨询师 App"
    subtitle="李老师 · 云栖心理中心 · 今日 3 节咨询"
    badge="S5 咨询师 App · 合成数据"
    :nav="nav"
  />
</template>
