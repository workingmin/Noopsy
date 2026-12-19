<script setup lang="ts">
import { computed, nextTick, ref } from "vue";
import { demoConversation, type DemoConversationMessage } from "@noopsy/demo-data";
import { DemoBadge } from "@noopsy/ui";
import CameraPanel from "../components/CameraPanel.vue";
import { useSession } from "../lib/session";

const { me } = useSession();
const companionName = computed(() => me.value?.display_name || "小满");

const messages = ref<DemoConversationMessage[]>([...demoConversation]);
const input = ref("");
const sending = ref(false);
const list = ref<HTMLElement | null>(null);

const replies = [
  "我听见了。要不要先给这份担心起个名字，看看它最怕什么？",
  "我们先不急着解决全部问题，只挑一件今晚能做的小事，好吗？",
  "如果愿意，可以试着把呼吸放慢一点；我在这里陪你走完这一分钟。",
];

async function scrollToBottom() {
  await nextTick();
  list.value?.scrollTo({ top: list.value.scrollHeight, behavior: "smooth" });
}

async function send() {
  const text = input.value.trim();
  if (!text || sending.value) return;
  messages.value.push({ id: `u-${Date.now()}`, role: "user", text, source: "demo" });
  input.value = "";
  sending.value = true;
  await scrollToBottom();
  window.setTimeout(async () => {
    messages.value.push({
      id: `a-${Date.now()}`,
      role: "assistant",
      text: replies[Math.floor(Math.random() * replies.length)],
      source: "demo",
    });
    sending.value = false;
    await scrollToBottom();
  }, 650);
}
</script>

<template>
  <div>
    <div class="page-head">
      <h1>AI 聊聊</h1>
      <p>摄像头画面只在本地处理；回复为脚本化演示内容，非真实模型输出。</p>
    </div>

    <CameraPanel />

    <div class="chat-card">
      <div class="chat-head">
        <div>
          <strong>{{ companionName }}的陪伴对话</strong>
          <span>演示会话 · 端侧渲染</span>
        </div>
        <DemoBadge />
      </div>

      <div ref="list" class="messages">
        <div v-for="message in messages" :key="message.id" class="message" :class="message.role">
          <div class="bubble">{{ message.text }}</div>
        </div>
        <div v-if="sending" class="message assistant">
          <div class="bubble typing">正在输入…</div>
        </div>
      </div>

      <form class="composer" @submit.prevent="send">
        <input v-model="input" placeholder="说点什么…" maxlength="120" />
        <button class="btn" type="submit" :disabled="!input.trim() || sending">发送</button>
      </form>
    </div>

    <div class="disclaimer">
      如果你现在很难受，请直接使用「求助」入口；AI 不能替代老师、咨询师或紧急服务。
    </div>
  </div>
</template>

<style scoped>
.chat-card {
  margin-top: 12px;
  overflow: hidden;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: #fff;
  box-shadow: 0 4px 14px rgba(16, 24, 40, 0.05);
}

.chat-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 12px 14px;
  border-bottom: 1px solid var(--line);
}

.chat-head strong,
.chat-head span {
  display: block;
}

.chat-head strong {
  font-size: 12.5px;
}

.chat-head span {
  color: var(--sub);
  font-size: 10px;
}

.messages {
  display: flex;
  height: 280px;
  flex-direction: column;
  gap: 8px;
  overflow-y: auto;
  padding: 14px;
}

.message {
  display: flex;
}

.message.user {
  justify-content: flex-end;
}

.bubble {
  max-width: 82%;
  padding: 9px 12px;
  border-radius: 13px;
  background: #f2f4f7;
  color: var(--ink);
  font-size: 12px;
  line-height: 1.55;
}

.message.assistant .bubble {
  border-bottom-left-radius: 4px;
}

.message.user .bubble {
  border-bottom-right-radius: 4px;
  background: var(--brand);
  color: #fff;
}

.typing {
  color: var(--sub);
}

.composer {
  display: flex;
  gap: 8px;
  padding: 10px 12px 12px;
  border-top: 1px solid var(--line);
}

.composer input {
  min-width: 0;
  flex: 1;
  padding: 10px 12px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: #f9fafc;
  outline: none;
}

.composer input:focus {
  border-color: var(--brand);
  background: #fff;
}

.disclaimer {
  margin-top: 14px;
  color: #98a2b3;
  font-size: 10px;
  text-align: center;
}
</style>
