<script setup lang="ts">
import { computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useBranding } from "@noopsy/config";
import { useSession } from "./lib/session";
import { initials } from "./lib/format";

const route = useRoute();
const router = useRouter();
const { branding } = useBranding();
const { session, displayName, roleName, logout } = useSession();

const plain = computed(() => Boolean(route.meta.plain));
const title = computed(() => String(route.meta.title ?? "校级驾驶舱"));

const nav = [
  { name: "dashboard", label: "校级驾驶舱", icon: "▦" },
  { name: "grades", label: "年级对比", icon: "◫" },
  { name: "exports", label: "导出审批", icon: "▤" },
  { name: "settings", label: "演示设置", icon: "⚙" },
] as const;

async function onLogout() {
  await logout();
  await router.replace({ name: "login" });
}
</script>

<template>
  <RouterView v-if="plain" />

  <div v-else class="app-shell">
    <div class="demo-strip">演示环境 · 合成数据 · 非诊断用途</div>

    <aside class="side">
      <div class="brand">
        <div class="logo">{{ branding.logoText }}</div>
        <div>
          Noopsy
          <span class="school">{{ branding.schoolShortName }} · 校级端</span>
        </div>
      </div>

      <nav class="nav" aria-label="校级管理端导航">
        <RouterLink v-for="item in nav" :key="item.name" :to="{ name: item.name }">
          <span class="i">{{ item.icon }}</span>{{ item.label }}
        </RouterLink>
      </nav>

      <div class="foot">
        {{ session?.display_name || "演示身份" }}
        <br />
        {{ roleName }}
        <br />
        <a href="/" style="color: #93c5fd; font-size: 10px; text-decoration: none">返回演示入口</a>
        <br />
        <button type="button" @click="onLogout">退出演示会话</button>
      </div>
    </aside>

    <div class="main">
      <header class="topbar">
        <h1>{{ title }}</h1>
        <span class="crumb">{{ branding.schoolName }} · {{ branding.districtName }}</span>
        <div class="me">
          <span>{{ displayName }} · {{ roleName }}</span>
          <div class="avatar">{{ initials(displayName) }}</div>
        </div>
      </header>
      <main class="content">
        <RouterView />
      </main>
    </div>
  </div>
</template>
