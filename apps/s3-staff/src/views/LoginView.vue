<script setup lang="ts">
import { onMounted, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useBranding } from "@noopsy/config";
import { ApiError } from "@noopsy/api-client";
import { useSession, type DemoPersona } from "../lib/session";

const route = useRoute();
const router = useRouter();
const { branding } = useBranding();
const { loggedIn, loginDemo, loading } = useSession();

const error = ref("");
const personas: Array<{ id: DemoPersona; name: string; role: string; note: string; mini: string }> = [
  {
    id: "s3-psy",
    name: "王老师",
    role: "心理老师 · 校级范围",
    note: "可查看预警、复核确认、建立个案并流转",
    mini: "王",
  },
  {
    id: "s3-head",
    name: "李老师",
    role: "班主任 · 班级范围",
    note: "只看本班关注等级与处置状态，不展示原始作答",
    mini: "李",
  },
];

onMounted(() => {
  if (loggedIn.value) void router.replace((route.query.redirect as string) || "/");
});

async function enter(persona: DemoPersona) {
  error.value = "";
  try {
    await loginDemo(persona);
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
    <form class="card" @submit.prevent>
      <div style="margin-bottom: 16px">
        <div style="color: var(--brand); font-size: 10.5px; font-weight: 800; letter-spacing: 0.14em">
          NOOPSY · S3 STAFF
        </div>
        <h1>教职工端演示登录</h1>
        <p>
          {{ branding.schoolName }} · {{ branding.className }}。选择固定演示身份进入，会话有效期 2 小时。
        </p>
      </div>

      <div v-if="error" class="error" style="margin-bottom: 10px">{{ error }}</div>

      <button
        v-for="persona in personas"
        :key="persona.id"
        type="button"
        class="persona"
        :disabled="loading"
        @click="enter(persona.id)"
      >
        <span class="mini">{{ persona.mini }}</span>
        <span>
          <strong>{{ persona.name }} · {{ persona.role }}</strong>
          <small>{{ persona.note }}</small>
        </span>
      </button>

      <p class="muted" style="margin: 14px 0 0; font-size: 10.5px">
        使用合成数据。若提示演示模式未开启，请运维在测试环境配置
        <code>DEMO_MODE=true</code> 与 <code>DEMO_KEY</code>。
      </p>
    </form>
  </div>
</template>
