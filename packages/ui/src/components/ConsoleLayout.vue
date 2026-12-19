<script setup lang="ts">
import { computed } from "vue";
import { useRoute } from "vue-router";
import { initials } from "../format";
import type { ConsoleNavItem } from "../layout";

const props = withDefaults(
  defineProps<{
    nav: ConsoleNavItem[];
    brandSub: string;
    crumb: string;
    user: string;
    role: string;
    logoText?: string;
    demoNote?: string;
  }>(),
  {
    logoText: "N",
    demoNote: "演示环境 · 合成数据 · 非诊断用途",
  },
);

const route = useRoute();
const title = computed(() => String(route.meta.title ?? ""));
</script>

<template>
  <div class="app-shell">
    <div class="demo-strip">{{ demoNote }}</div>

    <aside class="side">
      <div class="brand">
        <div class="logo">{{ logoText }}</div>
        <div>
          Noopsy
          <span class="school">{{ brandSub }}</span>
        </div>
      </div>

      <nav class="nav" aria-label="演示导航">
        <RouterLink
          v-for="item in nav"
          :key="item.to"
          :to="item.to"
          active-class="is-section"
          exact-active-class="router-link-active"
        >
          <span class="i">{{ item.icon }}</span>{{ item.label }}
        </RouterLink>
      </nav>

      <div class="foot">
        {{ user }}
        <br />
        {{ role }}
        <br />
        <a href="/" style="color: #93c5fd; font-size: 10px; text-decoration: none">返回演示入口</a>
      </div>
    </aside>

    <div class="main">
      <header class="topbar">
        <h1>{{ title }}</h1>
        <span class="crumb">{{ crumb }}</span>
        <div class="me">
          <span>{{ user }} · {{ role }}</span>
          <div class="avatar">{{ initials(user) }}</div>
        </div>
      </header>
      <main class="content">
        <RouterView />
      </main>
    </div>
  </div>
</template>
