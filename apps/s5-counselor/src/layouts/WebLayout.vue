<script setup lang="ts">
import { ConsoleLayout } from "@noopsy/ui";

const nav = [
  { to: "/web", label: "机构工作台", icon: "▦" },
  { to: "/web/dispatch", label: "派单与排班", icon: "⇄" },
  { to: "/web/counselors", label: "咨询师管理", icon: "☺" },
  { to: "/web/quality", label: "履约质控", icon: "◉" },
];
</script>

<template>
  <ConsoleLayout
    :nav="nav"
    brand-sub="云栖心理中心"
    crumb="机构 Web · 合成数据"
    user="赵老师"
    role="机构管理员"
    logo-text="云"
    demo-note="演示环境 · 合成数据 · 咨询记录加密存储，仅本人与督导可见"
  />
</template>
