<script setup lang="ts">
import { MobileLayout } from "@noopsy/ui";
import { useBranding } from "@noopsy/config";

const { branding } = useBranding();
const nav = [
  { to: "/", label: "首页", icon: "⌂" },
  { to: "/report", label: "报告", icon: "▤" },
  { to: "/courses", label: "课堂", icon: "◈" },
  { to: "/consent", label: "我的", icon: "◉" },
];
</script>

<template>
  <MobileLayout
    title="家长端"
    :subtitle="`林小满 · ${branding.className} · ${branding.schoolShortName}`"
    badge="S2 家长端 · 合成数据"
    :nav="nav"
  />
</template>
