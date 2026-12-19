<script setup lang="ts">
import { onMounted, reactive, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useBranding } from "@noopsy/config";
import { ApiError } from "@noopsy/api-client";
import { useSession } from "../lib/session";

const router = useRouter();
const route = useRoute();
const { branding } = useBranding();
const { loggedIn, login } = useSession();

const form = reactive({
  school_code: "3301060001",
  class_code: "7-3-2026",
  student_name: "林小满",
});
const submitting = ref(false);
const error = ref("");

onMounted(() => {
  if (loggedIn.value) {
    void router.replace((route.query.redirect as string) || "/");
  }
});

async function submit() {
  if (submitting.value) return;
  submitting.value = true;
  error.value = "";
  try {
    await login({ ...form });
    await router.replace((route.query.redirect as string) || "/");
  } catch (cause) {
    error.value =
      cause instanceof ApiError
        ? `${cause.message}${cause.code ? `（${cause.code}）` : ""}`
        : "登录失败，请稍后重试";
  } finally {
    submitting.value = false;
  }
}
</script>

<template>
  <div class="login">
    <div class="brand">
      <div class="logo">{{ branding.logoText }}</div>
      <div class="eyebrow">NOOPSY · S1 STUDENT</div>
      <h1>零注册进入</h1>
      <p>使用学校码、班级码和姓名即可开始。演示账号已预填，直接进入即可。</p>
    </div>

    <form class="form card" @submit.prevent="submit">
      <label>
        <span>学校码</span>
        <input v-model.trim="form.school_code" autocomplete="off" required />
      </label>
      <label>
        <span>班级码</span>
        <input v-model.trim="form.class_code" autocomplete="off" required />
      </label>
      <label>
        <span>姓名</span>
        <input v-model.trim="form.student_name" autocomplete="name" required />
      </label>

      <div v-if="error" class="error">{{ error }}</div>

      <button class="btn" type="submit" :disabled="submitting">
        {{ submitting ? "正在进入…" : "进入学生端" }}
      </button>

      <div class="hint">
        <strong>演示账号</strong>
        <span>{{ branding.schoolName }} · {{ branding.className }} · 林小满</span>
      </div>
    </form>

    <div class="privacy">
      演示环境使用合成数据；不会收集真实学生信息。
    </div>
  </div>
</template>

<style scoped>
.login {
  display: flex;
  min-height: 100vh;
  flex-direction: column;
  justify-content: center;
  padding: 28px 20px;
}

.brand {
  margin-bottom: 22px;
  text-align: center;
}

.logo {
  display: grid;
  width: 58px;
  height: 58px;
  margin: 0 auto 14px;
  place-items: center;
  border-radius: 18px;
  background: var(--brand);
  color: #fff;
  font-size: 26px;
  font-weight: 800;
  box-shadow: 0 12px 26px rgba(47, 107, 255, 0.28);
}

.eyebrow {
  color: var(--brand);
  font-size: 10.5px;
  font-weight: 800;
  letter-spacing: 0.16em;
}

h1 {
  margin: 6px 0 6px;
  font-size: 27px;
  letter-spacing: -0.03em;
}

.brand p {
  margin: 0 auto;
  max-width: 320px;
  color: var(--sub);
  font-size: 12px;
}

.form {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 18px;
}

label {
  display: flex;
  flex-direction: column;
  gap: 5px;
  font-size: 12px;
  font-weight: 700;
}

input {
  width: 100%;
  padding: 11px 12px;
  border: 1px solid var(--line);
  border-radius: 11px;
  background: #f9fafc;
  color: var(--ink);
  font-size: 14px;
  outline: none;
}

input:focus {
  border-color: var(--brand);
  background: #fff;
  box-shadow: 0 0 0 3px rgba(47, 107, 255, 0.12);
}

.hint {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 8px;
  padding-top: 4px;
  color: var(--sub);
  font-size: 10.5px;
}

.hint strong {
  color: var(--ink);
}

.privacy {
  margin-top: 18px;
  color: #98a2b3;
  font-size: 10.5px;
  text-align: center;
}
</style>
