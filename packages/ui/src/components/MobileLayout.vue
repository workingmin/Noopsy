<script setup lang="ts">
import { computed } from "vue";
import { useRoute } from "vue-router";
import type { MobileNavItem } from "../layout";

const props = defineProps<{
  title: string;
  subtitle: string;
  nav: MobileNavItem[];
  badge?: string;
}>();

const route = useRoute();
const heading = computed(() => String(route.meta.title ?? props.title));
</script>

<template>
  <div class="mobile-page">
    <div class="mobile-shell">
      <header class="mobile-top">
        <div>
          <span class="mobile-kicker">{{ badge || "演示环境 · 合成数据" }}</span>
          <h1>{{ heading }}</h1>
          <p>{{ subtitle }}</p>
        </div>
        <a class="mobile-home" href="/" aria-label="返回演示入口">⌂</a>
      </header>

      <main class="mobile-content">
        <RouterView />
      </main>

      <nav class="tabbar" aria-label="底部导航">
        <RouterLink
          v-for="item in nav"
          :key="item.to"
          :to="item.to"
          active-class="is-section"
          exact-active-class="router-link-active"
        >
          <span>{{ item.icon }}</span>
          {{ item.label }}
        </RouterLink>
      </nav>
    </div>
  </div>
</template>
