<script setup lang="ts">
import { ref } from "vue";
import { DemoBadge } from "@noopsy/ui";
import { recordDraft } from "../../lib/fixtures";

const risk = ref("低");
const notice = ref("");

function save(action: string) {
  notice.value =
    action === "draft"
      ? "草稿已保存在本机演示状态，刷新后恢复到初始合成数据。"
      : "演示版不写入真实档案；正式版提交后加密存储，仅本人与督导可见。";
}
</script>

<template>
  <section class="m-card">
    <span class="m-pill orange">{{ recordDraft.level }}</span>
    <h2 style="margin-top: 8px">咨询记录 · {{ recordDraft.client }}</h2>
    <p>{{ recordDraft.date }} · {{ recordDraft.duration }}</p>
    <DemoBadge />
  </section>

  <div class="voice-row">◉ 语音转写已开启 · 仅用于本机生成记录，不上传原始音频</div>

  <div class="m-section">主诉与目标</div>
  <section class="m-card"><p>{{ recordDraft.complaint }}</p></section>

  <div class="m-section">观察与评估</div>
  <section class="m-card"><p>{{ recordDraft.observation }}</p></section>

  <div class="m-section">本次干预</div>
  <section class="m-card"><p>{{ recordDraft.intervention }}</p></section>

  <div class="m-section">风险评估</div>
  <section class="m-card">
    <div class="risk-pick">
      <button
        v-for="item in ['低', '中', '高']"
        :key="item"
        class="risk-btn"
        :class="{ on: risk === item }"
        type="button"
        @click="risk = item"
      >
        {{ item }}
      </button>
    </div>
    <p class="m-note" style="margin-top: 10px">当前选择：{{ risk }}风险。高风险将触发平台危机值守流程。</p>
  </section>

  <div class="m-section">下次计划</div>
  <section class="m-card"><p>{{ recordDraft.nextPlan }}</p></section>

  <div class="m-actions">
    <button class="btn ghost" type="button" @click="save('draft')">保存草稿</button>
    <button class="btn" type="button" @click="save('submit')">提交并归档</button>
  </div>
  <p v-if="notice" class="m-note">{{ notice }}</p>
</template>
