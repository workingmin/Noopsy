<script setup lang="ts">
import { computed, ref } from "vue";
import { useRouter } from "vue-router";
import { useBranding } from "@noopsy/config";
import { demoGrowth } from "@noopsy/demo-data";
import { DemoBadge } from "@noopsy/ui";
import { useSession } from "../lib/session";

const router = useRouter();
const { branding } = useBranding();
const { me, logout } = useSession();
const busy = ref(false);
const notice = ref("");

const className = computed(() => me.value?.class_name || branding.value.className);
const maxGrowth = computed(() => Math.max(...demoGrowth.weeks.map((item) => item.value)));

async function signOut() {
  if (busy.value) return;
  busy.value = true;
  try {
    await logout();
    await router.replace({ name: "login" });
  } finally {
    busy.value = false;
  }
}

function showNotice(label: string) {
  notice.value = `${label}为演示版暂未开放`;
  window.setTimeout(() => {
    notice.value = "";
  }, 2400);
}
</script>

<template>
  <div>
    <div class="profile">
      <div class="avatar">{{ (me?.display_name || "林").slice(0, 1) }}</div>
      <div>
        <h1>{{ me?.display_name || "林小满" }}</h1>
        <p>{{ className }} · {{ branding.schoolName }}</p>
        <span class="guardian">已授权监护人：林女士</span>
      </div>
    </div>

    <div class="stats">
      <div><strong>12</strong><span>成长记录</span></div>
      <div><strong>3</strong><span>完成练习</span></div>
      <div><strong>2</strong><span>测评报告</span></div>
    </div>

    <div class="card">
      <div class="row">
        <strong>近 6 周心情趋势</strong>
        <span class="muted">平稳</span>
      </div>
      <div class="growth">
        <div v-for="week in demoGrowth.weeks" :key="week.label" class="bar-wrap">
          <i :style="{ height: `${(week.value / maxGrowth) * 100}%` }"></i>
          <span>{{ week.label.replace('第 ', '').replace(' 周', '') }}</span>
        </div>
      </div>
      <div class="demo-line"><DemoBadge /><span>趋势为演示数据</span></div>
    </div>

    <div class="section-head"><span>我的服务</span></div>
    <div class="card list">
      <RouterLink :to="{ name: 'assessments' }"><span>▤</span>我的测评报告<em>›</em></RouterLink>
      <RouterLink :to="{ name: 'ai' }"><span>◍</span>AI 对话记录<em>›</em></RouterLink>
      <RouterLink :to="{ name: 'help' }"><span>!</span>求助与信箱<em>›</em></RouterLink>
      <button type="button" @click="showNotice('隐私与授权')"><span>◎</span>隐私与授权<em>›</em></button>
      <button type="button" @click="showNotice('设备与安全')"><span>⚙</span>设备与安全<em>›</em></button>
    </div>

    <div class="consent-note">
      摄像头采集默认关闭，可随时暂停或彻底关闭；演示环境不录制、不上传。
    </div>

    <button class="btn ghost logout" type="button" :disabled="busy" @click="signOut">
      {{ busy ? "正在退出…" : "退出登录" }}
    </button>

    <Transition name="toast">
      <div v-if="notice" class="toast">{{ notice }}</div>
    </Transition>
  </div>
</template>

<style scoped>
.profile {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 18px;
  border-radius: var(--radius);
  background: linear-gradient(135deg, #2f6bff, #6e8bff);
  color: #fff;
  box-shadow: 0 12px 28px rgba(47, 107, 255, 0.24);
}

.avatar {
  display: grid;
  width: 52px;
  height: 52px;
  flex: none;
  place-items: center;
  border: 1px solid rgba(255, 255, 255, 0.4);
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.16);
  font-size: 20px;
  font-weight: 800;
}

.profile h1 {
  margin: 0;
  font-size: 20px;
}

.profile p {
  margin: 0;
  color: rgba(255, 255, 255, 0.82);
  font-size: 11px;
}

.guardian {
  display: inline-block;
  margin-top: 4px;
  padding: 1px 7px;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.16);
  font-size: 9.5px;
}

.stats {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 8px;
  margin-top: 12px;
}

.stats div {
  display: flex;
  align-items: center;
  flex-direction: column;
  padding: 12px 4px;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: #fff;
}

.stats strong {
  font-size: 18px;
}

.stats span {
  color: var(--sub);
  font-size: 9.5px;
}

.row {
  display: flex;
  justify-content: space-between;
  font-size: 12px;
}

.growth {
  display: flex;
  align-items: flex-end;
  gap: 8px;
  height: 110px;
  margin-top: 14px;
}

.bar-wrap {
  display: flex;
  height: 100%;
  flex: 1;
  align-items: center;
  flex-direction: column;
  justify-content: flex-end;
  gap: 4px;
}

.bar-wrap i {
  width: 100%;
  min-height: 6px;
  border-radius: 6px 6px 2px 2px;
  background: linear-gradient(180deg, #8fb3ff, #2f6bff);
}

.bar-wrap span {
  color: var(--sub);
  font-size: 8.5px;
}

.demo-line {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 8px;
  color: var(--sub);
  font-size: 9.5px;
}

.list {
  padding: 0;
}

.list a,
.list button {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 10px;
  padding: 13px 14px;
  border: 0;
  border-bottom: 1px solid var(--line);
  background: #fff;
  color: var(--ink);
  font-size: 12px;
  text-align: left;
  text-decoration: none;
  cursor: pointer;
}

.list > :last-child {
  border-bottom: 0;
}

.list span {
  display: grid;
  width: 28px;
  height: 28px;
  place-items: center;
  border-radius: 8px;
  background: var(--brand-soft);
  color: var(--brand);
  font-size: 12px;
}

.list em {
  margin-left: auto;
  color: #c4c9d4;
  font-style: normal;
}

.consent-note {
  margin-top: 14px;
  color: #98a2b3;
  font-size: 10px;
  text-align: center;
}

.logout {
  width: 100%;
  margin-top: 18px;
}

.toast {
  position: fixed;
  bottom: 92px;
  left: 50%;
  padding: 9px 14px;
  border-radius: 999px;
  background: #1f2937;
  color: #fff;
  font-size: 11px;
  transform: translateX(-50%);
}

.toast-enter-active,
.toast-leave-active {
  transition: opacity 0.2s ease, transform 0.2s ease;
}

.toast-enter-from,
.toast-leave-to {
  opacity: 0;
  transform: translate(-50%, 6px);
}
</style>
