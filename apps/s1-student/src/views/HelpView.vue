<script setup lang="ts">
import { ref } from "vue";

const selected = ref("");
const sent = ref(false);

const options = [
  { id: "urgent", title: "我现在很难受", desc: "立即联系值班老师，5 分钟内响应", tone: "red" },
  { id: "talk", title: "想找人聊聊", desc: "AI 陪伴或心理热线，随时都在", tone: "brand" },
  { id: "counsel", title: "预约心理咨询", desc: "和咨询师约一个固定时间", tone: "teal" },
  { id: "letter", title: "只是想说说", desc: "匿名信箱，不用署名", tone: "amber" },
] as const;

function choose(id: string) {
  selected.value = id;
  sent.value = true;
  window.setTimeout(() => {
    sent.value = false;
  }, 2800);
}
</script>

<template>
  <div>
    <div class="page-head">
      <h1>你现在需要什么帮助？</h1>
      <p>选一个最接近的，我们会马上安排。演示环境不会真的派单。</p>
    </div>

    <div class="card options">
      <button
        v-for="option in options"
        :key="option.id"
        type="button"
        :class="[option.tone, { active: selected === option.id }]"
        @click="choose(option.id)"
      >
        <span class="ic">!</span>
        <span class="body">
          <strong>{{ option.title }}</strong>
          <small>{{ option.desc }}</small>
        </span>
        <span class="arrow">›</span>
      </button>
    </div>

    <div class="danger-note">如有立即危险，请拨打 110 / 120。</div>

    <Transition name="toast">
      <div v-if="sent" class="toast">
        演示已记录：{{ options.find((item) => item.id === selected)?.title }}
      </div>
    </Transition>
  </div>
</template>

<style scoped>
.options {
  display: grid;
  gap: 8px;
}

.options button {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: #fff;
  color: var(--ink);
  text-align: left;
  cursor: pointer;
}

.options button.active {
  border-color: var(--brand);
  background: var(--brand-soft);
}

.ic {
  display: grid;
  width: 34px;
  height: 34px;
  flex: none;
  place-items: center;
  border-radius: 10px;
  background: var(--brand-soft);
  color: var(--brand);
  font-size: 15px;
  font-weight: 800;
}

.red .ic {
  background: #fef2f2;
  color: var(--red);
}

.teal .ic {
  background: #e7f7f2;
  color: #0b7f6c;
}

.amber .ic {
  background: #fff5e5;
  color: #b45309;
}

.body {
  display: flex;
  flex: 1;
  flex-direction: column;
}

.body strong {
  font-size: 12.5px;
}

.body small {
  color: var(--sub);
  font-size: 10.5px;
}

.arrow {
  color: #c4c9d4;
}

.danger-note {
  margin-top: 14px;
  padding: 10px;
  border-radius: 10px;
  background: #fff;
  color: var(--sub);
  font-size: 10.5px;
  text-align: center;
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
