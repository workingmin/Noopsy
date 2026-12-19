<script setup lang="ts">
import { onMounted, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useBranding } from "@noopsy/config";
import { ApiError } from "@noopsy/api-client";
import { useSession } from "../lib/session";

const route = useRoute();
const router = useRouter();
const { branding } = useBranding();
const { loggedIn, loginDemo, loading } = useSession();

const error = ref("");

onMounted(() => {
  if (loggedIn.value) void router.replace((route.query.redirect as string) || "/");
});

async function enter() {
  error.value = "";
  try {
    await loginDemo();
    await router.replace((route.query.redirect as string) || "/");
  } catch (cause) {
    error.value =
      cause instanceof ApiError
        ? `${cause.message}${cause.code ? `（${cause.code}）` : ""}`
        : "演示登录失败，请稍后重试";
  }
}
</script>

<template>
  <div class="login">
    <form class="card" @submit.prevent="enter">
      <div style="margin-bottom: 16px">
        <div style="color: var(--brand); font-size: 10.5px; font-weight: 800; letter-spacing: 0.14em">
          NOOPSY · S4A SCHOOL
        </div>
        <h1>校级管理端演示登录</h1>
        <p>{{ branding.schoolName }} · {{ branding.districtName }}。进入后查看校级驾驶舱与风险分布。</p>
      </div>

      <div v-if="error" class="error" style="margin-bottom: 10px">{{ error }}</div>

      <button class="persona" type="submit" :disabled="loading">
        <span class="mini">赵</span>
        <span>
          <strong>赵校长 · 校领导</strong>
          <small>校级范围只读驾驶舱；导出与配置演示入口</small>
        </span>
      </button>

      <p class="muted" style="margin: 14px 0 0; font-size: 10.5px">
        使用合成数据。若提示演示模式未开启，请运维在测试环境配置
        <code>DEMO_MODE=true</code> 与 <code>DEMO_KEY</code>。
      </p>
    </form>
  </div>
</template>
