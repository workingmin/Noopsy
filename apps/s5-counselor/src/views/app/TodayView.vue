<script setup lang="ts">
import { ref } from "vue";
import { DemoBadge } from "@noopsy/ui";
import { counselorProfile, nextSession, todaySchedule, todos } from "../../lib/fixtures";

const notice = ref("");
</script>

<template>
  <section class="m-card next-card">
    <div class="hello-row">
      <div>
        <h2>{{ counselorProfile.name }}，下午好</h2>
        <p>{{ counselorProfile.org }} · 今日 {{ counselorProfile.todayCount }} 节咨询</p>
      </div>
      <span class="m-pill green">在线</span>
    </div>

    <div class="next-box">
      <small>下一节 · {{ nextSession.time }}</small>
      <h3>{{ nextSession.client }} · {{ nextSession.grade }}</h3>
      <p>{{ nextSession.type }}</p>
      <div class="next-meta">
        <span>⏱ {{ nextSession.duration }}</span>
        <span>◉ {{ nextSession.confirm }}</span>
        <span>⚑ {{ nextSession.level }}</span>
      </div>
      <button class="btn" type="button" @click="notice = '咨询室为演示占位，真实视频链路将在下一阶段接入。'">
        进入咨询室
      </button>
    </div>
  </section>

  <div class="m-section">今日日程 <DemoBadge /></div>
  <div class="m-list">
    <div v-for="item in todaySchedule" :key="item.time + item.title" class="m-row">
      <span class="time">{{ item.time }}</span>
      <div>
        <b>{{ item.title }}</b>
        <small>{{ item.note }}</small>
      </div>
      <span class="m-pill" :class="item.tone">{{ item.tone === 'green' ? '已完成' : item.tone === 'orange' ? '待进行' : '内部' }}</span>
    </div>
  </div>

  <div class="m-section">待办</div>
  <div class="m-list">
    <div v-for="item in todos" :key="item.title" class="m-row">
      <span class="time">•</span>
      <div>
        <b>{{ item.title }}</b>
        <small>{{ item.note }}</small>
      </div>
      <RouterLink class="btn small" :to="item.to">{{ item.action }}</RouterLink>
    </div>
  </div>

  <p v-if="notice" class="m-note">{{ notice }}</p>
</template>
