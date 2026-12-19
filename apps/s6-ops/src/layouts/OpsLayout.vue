<script setup lang="ts">
import { ConsoleLayout } from "@noopsy/ui";

const nav = [
  { to: "/", label: "运营总览", icon: "▦" },
  { to: "/tenants", label: "租户与学校", icon: "▣" },
  { to: "/review", label: "内容审核", icon: "▤" },
  { to: "/models", label: "模型与能力", icon: "◈" },
  { to: "/duty", label: "危机值守", icon: "◉" },
  { to: "/sla", label: "工单与 SLA", icon: "⚑" },
];
</script>

<template>
  <ConsoleLayout
    :nav="nav"
    brand-sub="TAP 运营"
    crumb="测试环境 · v1.0.3 演示构建"
    user="运"
    role="值班运营"
    logo-text="T"
    demo-note="演示环境 · 合成数据 · 后台不展示学生对话原文 · 敏感操作留痕"
  />
</template>
