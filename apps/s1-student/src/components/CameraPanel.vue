<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { ApiError, api } from "@noopsy/api-client";
import { CameraSession, type CameraMetrics, type CameraState } from "@noopsy/vision";

const video = ref<HTMLVideoElement | null>(null);
const state = ref<CameraState>("idle");
const metrics = ref<CameraMetrics | null>(null);
const note = ref("");
const videoSessionId = ref<string | null>(null);
let session: CameraSession | null = null;

const active = computed(() => state.value === "active");
const stateText = computed(() => {
  switch (state.value) {
    case "requesting":
      return "等待授权…";
    case "active":
      return "摄像头已开启";
    case "denied":
      return "摄像头授权被拒绝";
    case "unsupported":
      return "当前浏览器不支持摄像头";
    case "error":
      return "摄像头启动失败";
    default:
      return "摄像头未开启";
  }
});
const quality = computed(() => {
  if (!metrics.value) return "等待画面";
  if (metrics.value.brightness < 0.18) return "光线偏暗";
  if (metrics.value.brightness > 0.9) return "画面过亮";
  return "画面可用";
});
const faceText = computed(() => {
  if (!metrics.value) return "—";
  if (metrics.value.faces === null) return "待接入";
  return metrics.value.faces > 0 ? `检测到 ${metrics.value.faces} 张人脸` : "未检测到人脸";
});

onMounted(() => {
  if (!video.value) return;
  session = new CameraSession(video.value);
  session.onState = (next) => {
    state.value = next;
  };
  session.onMetrics = (next) => {
    metrics.value = next;
  };
});

onBeforeUnmount(() => {
  session?.stop();
  session = null;
  void closeVideoSession();
});

async function resolveConsent(): Promise<string | null> {
  try {
    const { items } = await api.listStudentConsents({ consentType: "video_capture", activeOnly: true });
    if (!items[0]) {
      note.value = "未找到有效的视频采集授权，本次仅本地预览";
      return null;
    }
    return items[0].id;
  } catch (error) {
    const code = error instanceof ApiError ? error.code : "";
    if (code === "VIDEO_CONSENT_MISSING") {
      note.value = "采集授权未生效，本次仅本地预览";
    } else {
      note.value = "授权服务未连接，本次仅本地预览";
    }
    return null;
  }
}

async function createVideoSession(consentId: string) {
  try {
    const created = await api.createVideoSession({
      capture_mode: "on_device",
      consent_id: consentId,
      client: {
        platform: "web",
        app_version: "demo-w1",
        device_class: /Mobi|Android/i.test(navigator.userAgent) ? "mobile" : "desktop",
      },
    });
    videoSessionId.value = created.video_session_id;
    note.value = "已在授权范围内建立本地分析会话";
  } catch (error) {
    const code = error instanceof ApiError ? error.code : "";
    if (code === "VIDEO_DISABLED") {
      note.value = "学校未开通视频能力，本次仅本地预览";
    } else if (code === "VIDEO_CONSENT_MISSING") {
      note.value = "采集授权未生效，本次仅本地预览";
    } else {
      note.value = "视频会话未建立，本次仅本地预览";
    }
  }
}

async function closeVideoSession() {
  const id = videoSessionId.value;
  videoSessionId.value = null;
  if (!id) return;
  try {
    await api.closeVideoSession(id);
  } catch {
    // 本地预览仍需停止；会话可由服务端超时收敛。
  }
}

async function start() {
  if (state.value === "requesting") return;
  const consentId = videoSessionId.value ? null : await resolveConsent();
  await session?.start();
  if (state.value !== "active") return;
  if (consentId) await createVideoSession(consentId);
}

function pause() {
  session?.pause();
  metrics.value = null;
}

function stop() {
  session?.stop();
  metrics.value = null;
  note.value = "";
  void closeVideoSession();
}
</script>

<template>
  <div class="camera-card">
    <div class="preview" :class="{ active }">
      <video ref="video" autoplay muted playsinline></video>
      <div v-if="!active" class="placeholder">
        <div class="icon">◍</div>
        <strong>{{ stateText }}</strong>
        <span>点击下方按钮开启本地摄像头</span>
      </div>
      <div v-if="active" class="privacy">本地处理 · 不录制 · 不上传</div>
      <div v-if="active" class="live"><i></i>LIVE</div>
    </div>

    <div class="metrics">
      <div><span>帧率</span><strong>{{ metrics ? `${metrics.fps} fps` : "—" }}</strong></div>
      <div><span>亮度</span><strong>{{ metrics ? `${Math.round(metrics.brightness * 100)}%` : "—" }}</strong></div>
      <div><span>动作</span><strong>{{ metrics ? `${Math.round(metrics.motion * 100)}%` : "—" }}</strong></div>
      <div><span>人脸</span><strong>{{ faceText }}</strong></div>
    </div>

    <div class="quality">
      <span>{{ quality }}</span>
      <span v-if="metrics">{{ metrics.width }}×{{ metrics.height }}</span>
      <span v-else>W1 spike：亮度/动作已采样，人脸模型 W2 接入</span>
    </div>

    <div v-if="note" class="session-note" :class="{ ready: videoSessionId }">{{ note }}</div>

    <div v-if="state === 'denied'" class="hint error-hint">
      你可以在浏览器地址栏的权限设置中重新开启；不开启也不影响文字对话。
    </div>
    <div v-else-if="state === 'unsupported'" class="hint error-hint">
      请使用 Chrome、Edge 或 Safari 的较新版本。
    </div>
    <div v-else-if="state === 'error'" class="hint error-hint">
      摄像头可能被其他应用占用，请关闭后重试。
    </div>

    <div class="actions">
      <button v-if="!active" class="btn" type="button" :disabled="state === 'requesting'" @click="start">
        {{ state === "requesting" ? "请求授权…" : "开启摄像头" }}
      </button>
      <button v-else class="btn ghost" type="button" @click="pause">暂停</button>
      <button class="btn ghost" type="button" :disabled="state === 'idle'" @click="stop">彻底关闭</button>
    </div>
  </div>
</template>

<style scoped>
.camera-card {
  overflow: hidden;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: #fff;
  box-shadow: 0 4px 14px rgba(16, 24, 40, 0.05);
}

.preview {
  position: relative;
  display: grid;
  min-height: 210px;
  place-items: center;
  background: radial-gradient(circle at 50% 20%, #25324a, #111827 70%);
  color: #e5e7eb;
}

.preview video {
  width: 100%;
  height: 230px;
  object-fit: cover;
  transform: scaleX(-1);
}

.preview:not(.active) video {
  display: none;
}

.placeholder {
  display: flex;
  align-items: center;
  flex-direction: column;
  gap: 3px;
  padding: 24px;
  text-align: center;
}

.placeholder .icon {
  display: grid;
  width: 46px;
  height: 46px;
  margin-bottom: 6px;
  place-items: center;
  border-radius: 14px;
  background: rgba(255, 255, 255, 0.12);
  font-size: 20px;
}

.placeholder strong {
  font-size: 13px;
}

.placeholder span {
  color: #9ca3af;
  font-size: 10.5px;
}

.privacy,
.live {
  position: absolute;
  padding: 3px 8px;
  border-radius: 999px;
  background: rgba(17, 24, 39, 0.72);
  color: #f9fafb;
  font-size: 9.5px;
  font-weight: 600;
  backdrop-filter: blur(6px);
}

.privacy {
  bottom: 10px;
  left: 10px;
}

.live {
  top: 10px;
  right: 10px;
  display: flex;
  align-items: center;
  gap: 5px;
}

.live i {
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: #22c55e;
}

.metrics {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 1px;
  background: var(--line);
}

.metrics div {
  display: flex;
  align-items: center;
  flex-direction: column;
  gap: 1px;
  padding: 9px 4px;
  background: #fff;
}

.metrics span {
  color: var(--sub);
  font-size: 9px;
}

.metrics strong {
  font-size: 10.5px;
  text-align: center;
}

.quality {
  display: flex;
  justify-content: space-between;
  gap: 8px;
  padding: 8px 12px;
  color: var(--sub);
  font-size: 9.5px;
}

.session-note {
  margin: 0 12px 10px;
  padding: 7px 10px;
  border-radius: 9px;
  background: #f3f4f6;
  color: var(--sub);
  font-size: 10px;
}

.session-note.ready {
  background: #ecfdf5;
  color: #047857;
}

.hint {
  margin: 0 12px 8px;
  padding: 8px 10px;
  border-radius: 9px;
  font-size: 10.5px;
}

.error-hint {
  background: #fef2f2;
  color: #b91c1c;
}

.actions {
  display: flex;
  gap: 8px;
  padding: 10px 12px 12px;
}

.actions .btn {
  flex: 1;
}
</style>
