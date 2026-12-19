<script setup lang="ts">
import { ConsoleLayout } from "@noopsy/ui";

const nav = [
  { to: "/", label: "区域总览", icon: "▦" },
  { to: "/events", label: "预警与事件", icon: "◉" },
  { to: "/supervisions", label: "督办工作台", icon: "⚑" },
  { to: "/schools", label: "学校对比", icon: "▤" },
  { to: "/reports", label: "上报与导出", icon: "⇩" },
];
</script>

<template>
  <ConsoleLayout
    :nav="nav"
    brand-sub="云栖区教育局"
    crumb="区级管理 · 默认聚合 · 样本 <10 自动抑制"
    user="陈"
    role="德育科"
    logo-text="区"
    demo-note="演示环境 · 合成数据 · 默认聚合 · 不下钻个人 · 事件级脱敏"
  />
</template>
