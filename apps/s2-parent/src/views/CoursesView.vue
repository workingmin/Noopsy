<script setup lang="ts">
import { ref } from "vue";
import { DemoBadge } from "@noopsy/ui";
import { courses } from "../lib/fixtures";

const situation = ref("");
const script = ref("");

function generate() {
  const text = situation.value.trim();
  script.value = text
    ? `可以这样开口：「我注意到你最近${text}，如果愿意的话，我们可以一起散步聊聊。你不想说也没关系，我在。」`
    : "先描述你观察到的具体情境，再表达陪伴，不急着给建议。";
}
</script>

<template>
  <section class="m-card">
    <span class="m-pill green">本周主题 · 3 节</span>
    <h2 style="margin-top: 8px">考后家庭沟通</h2>
    <p>先接住情绪，再谈方法。每节 10 分钟，随时可听。</p>
    <DemoBadge />
  </section>

  <div class="m-section">全部课程</div>
  <div class="m-list">
    <div v-for="course in courses" :key="course.id" class="m-row">
      <span class="time">{{ String(course.id).padStart(2, "0") }}</span>
      <div>
        <b>{{ course.title }}</b>
        <small>{{ course.type }}</small>
      </div>
      <span class="m-pill" :class="course.tone">{{ course.state }}</span>
    </div>
  </div>

  <div class="m-section">不知道该怎么开口？</div>
  <section class="m-card">
    <p>把情境描述给小暖，它会给你一段可以直接照着说的话。</p>
    <textarea
      v-model="situation"
      class="m-textarea"
      placeholder="例如：月考后一直把自己关在房间里"
    ></textarea>
    <button class="btn" type="button" style="margin-top: 8px" @click="generate">生成沟通话术</button>
    <p v-if="script" class="m-note">{{ script }}</p>
  </section>
</template>
