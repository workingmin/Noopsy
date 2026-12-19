<script setup lang="ts">
import { computed } from "vue";
import { useRoute } from "vue-router";
import { useBranding } from "@noopsy/config";
import { inventoryFor } from "@noopsy/demo-data";
import { useSession } from "./lib/session";

const route = useRoute();
const { branding } = useBranding();
const { me } = useSession();

const plain = computed(() => Boolean(route.meta.plain));
const className = computed(() => me.value?.class_name || branding.value.className);
const debugData = computed(() => {
  const params = new URLSearchParams(window.location.search);
  const debug = params.get("debug");
  return params.get("data-source") === "1" || debug === "data-source" || debug === "data-source=1";
});
const inventory = inventoryFor("s1");

const tabs = [
  { name: "home", label: "首页", icon: "⌂" },
  { name: "assessments", label: "测评", icon: "▤" },
  { name: "ai", label: "聊聊", icon: "◍" },
  { name: "help", label: "求助", icon: "!" },
  { name: "me", label: "我的", icon: "◎" },
] as const;
</script>

<template>
  <div class="shell" :class="{ plain }">
    <div v-if="!plain" class="demo-strip">
      演示环境 · 合成数据 · 非诊断用途
    </div>

    <header v-if="!plain" class="topbar">
      <div class="identity">
        <div class="logo">{{ branding.logoText }}</div>
        <div>
          <strong>{{ branding.schoolName }}</strong>
          <span>{{ className }} · S1 学生端</span>
        </div>
      </div>
      <div class="avatar">{{ (me?.display_name || "同").slice(0, 1) }}</div>
    </header>

    <main class="content">
      <RouterView />
    </main>

    <nav v-if="!plain" class="tabbar" aria-label="学生端主导航">
      <RouterLink v-for="tab in tabs" :key="tab.name" :to="{ name: tab.name }">
        <span class="tab-icon">{{ tab.icon }}</span>
        <span>{{ tab.label }}</span>
      </RouterLink>
    </nav>

    <aside v-if="debugData" class="debug-panel" aria-label="演示数据源清单">
      <strong>演示数据源 · S1</strong>
      <ul>
        <li v-for="item in inventory" :key="item.endpoint">
          <code>{{ item.page }}</code>
          <span>{{ item.endpoint }}</span>
          <em>{{ item.status === "in-progress" ? "进行中" : "待接入" }}</em>
        </li>
      </ul>
    </aside>
  </div>
</template>

<style scoped>
.debug-panel {
  position: fixed;
  bottom: 72px;
  left: 8px;
  z-index: 40;
  max-width: min(320px, calc(100vw - 16px));
  max-height: 42vh;
  overflow: auto;
  padding: 8px 10px;
  border: 1px solid rgba(148, 163, 184, 0.35);
  border-radius: 10px;
  background: rgba(17, 24, 39, 0.94);
  color: #e5e7eb;
  font-size: 9.5px;
  line-height: 1.45;
  pointer-events: none;
}

.debug-panel strong {
  color: #f9fafb;
  font-size: 10px;
}

.debug-panel ul {
  display: grid;
  gap: 4px;
  margin: 6px 0 0;
  padding: 0;
  list-style: none;
}

.debug-panel li {
  display: grid;
  gap: 1px;
}

.debug-panel code {
  color: #93c5fd;
  font-size: 9px;
}

.debug-panel em {
  color: #fcd34d;
  font-style: normal;
}
</style>
