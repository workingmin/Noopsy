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
const title = computed(() => String(route.meta.title ?? "工作台"));

const nav = [
  { name: "dashboard", label: "工作台", icon: "▦" },
  { name: "alerts", label: "预警与个案", icon: "◉" },
  { name: "cases", label: "个案台账", icon: "▤" },
  { name: "classes", label: "班级看板", icon: "☺" },
  { name: "video", label: "视频摘要", icon: "▣" },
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
          <span class="school">{{ branding.schoolShortName }} · 教职工端</span>
        </div>
      </div>

      <nav class="nav" aria-label="教职工端导航">
        <RouterLink v-for="item in nav" :key="item.name" :to="{ name: item.name }">
          <span class="i">{{ item.icon }}</span>{{ item.label }}
        </RouterLink>
      </nav>

      <div class="foot">
        {{ session?.display_name || "演示身份" }}
        <br />
        {{ roleName }}
        <br />
        <button type="button" @click="onLogout">退出演示会话</button>
      </div>
    </aside>

    <div class="main">
      <header class="topbar">
        <h1>{{ title }}</h1>
        <span class="crumb">{{ branding.schoolName }} · {{ branding.className }}</span>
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
