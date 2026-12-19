<script setup lang="ts">
import { computed } from "vue";
import { useBranding } from "@noopsy/config";
import { DemoBadge } from "@noopsy/ui";

const { branding, presets, presetId, setPreset } = useBranding();

type Terminal = {
  app: string;
  title: string;
  path: string;
  desc: string;
  status: string;
  tone: string;
  links?: { label: string; path: string }[];
};

const terminals: Terminal[] = [
  {
    app: "S1",
    title: "学生端",
    path: "/student/",
    desc: "班级码登录、心理测评、AI 聊聊、摄像头会话、一键求助。",
    status: "首发",
    tone: "brand",
  },
  {
    app: "S3",
    title: "教职工端",
    path: "/staff/",
    desc: "预警队列、复核确认、个案流转与处置台账。",
    status: "首发",
    tone: "brand",
  },
  {
    app: "S4a",
    title: "校级管理端",
    path: "/school/",
    desc: "校级驾驶舱、风险分布、完成率与演示设置。",
    status: "首发",
    tone: "brand",
  },
  {
    app: "S2",
    title: "家长端",
    path: "/parent/",
    desc: "状态摘要、报告解读、家长课堂与授权管理。",
    status: "首发",
    tone: "teal",
  },
  {
    app: "S5",
    title: "咨询服务端",
    path: "/counselor/",
    desc: "咨询师 App 与机构 Web 工作台，分别位于 /counselor/app 与 /counselor/web。",
    status: "首发",
    tone: "purple",
    links: [
      { label: "咨询师 App", path: "/counselor/app" },
      { label: "机构 Web", path: "/counselor/web" },
    ],
  },
  {
    app: "S6",
    title: "运营后台",
    path: "/ops/",
    desc: "运营总览、租户管理、内容审核、模型能力与危机值守。",
    status: "首发",
    tone: "dark",
  },
  {
    app: "S4b",
    title: "区级管理端",
    path: "/district/",
    desc: "区级态势大屏、事件流、跨校对比与督办工作台。",
    status: "首发",
    tone: "amber",
  },
];

const presetOptions = computed(() =>
  Object.entries(presets.value).map(([id, preset]) => ({
    id,
    label: `${preset.schoolName} · ${preset.className}`,
  })),
);
const buildCommit = import.meta.env.VITE_BUILD_COMMIT ?? "dev";

function onPresetChange(event: Event) {
  setPreset((event.target as HTMLSelectElement).value);
}
</script>

<template>
  <div class="page">
    <header class="hero">
      <div>
        <div class="eyebrow">NOOPSY · PRE-ACCEPTANCE DEMO</div>
        <h1>可演示测试版</h1>
        <p class="lead">
          客户方、投资方与内部领导预验收入口。所有数据为合成数据，接口未实现的区块统一标记为
          <DemoBadge />。
        </p>
      </div>
      <div class="brand-card">
        <div class="logo">{{ branding.logoText }}</div>
        <div>
          <strong>{{ branding.schoolName }}</strong>
          <span>{{ branding.className }} · {{ branding.districtName }}</span>
        </div>
      </div>
    </header>

    <section class="toolbar">
      <label>
        <span>演示校名</span>
        <select :value="presetId" @change="onPresetChange">
          <option v-for="option in presetOptions" :key="option.id" :value="option.id">
            {{ option.label }}
          </option>
        </select>
      </label>
      <div class="build">构建 {{ buildCommit }}</div>
    </section>

    <section class="grid">
      <article
        v-for="terminal in terminals"
        :key="terminal.app"
        class="card"
        :class="terminal.tone"
      >
        <a class="card-link" :href="terminal.path">
          <div class="card-top">
            <span class="app">{{ terminal.app }}</span>
            <span class="status" :class="{ ready: terminal.status === '首发' }">
              {{ terminal.status }}
            </span>
          </div>
          <h2>{{ terminal.title }}</h2>
          <p>{{ terminal.desc }}</p>
          <span class="enter">进入 {{ terminal.path }} →</span>
        </a>
        <div v-if="terminal.links?.length" class="sublinks">
          <a v-for="link in terminal.links ?? []" :key="link.path" :href="link.path">
            {{ link.label }} <code>{{ link.path }}</code> →
          </a>
        </div>
      </article>
    </section>

    <footer class="foot">
      <strong>演示环境</strong>
      <span>合成数据 · 非诊断用途 · 摄像头画面仅在本地处理，不录制、不上传</span>
    </footer>
  </div>
</template>
