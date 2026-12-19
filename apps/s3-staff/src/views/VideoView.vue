<script setup lang="ts">
import { DemoBadge } from "@noopsy/ui";

const sessions = [
  { student: "林**", time: "今天 10:20", duration: "12 分钟", quality: "良好", signals: "人脸存在 96% · 画面质量 82" },
  { student: "周**", time: "昨天 16:05", duration: "18 分钟", quality: "一般", signals: "人脸存在 88% · 画面质量 71" },
  { student: "陈**", time: "昨天 09:40", duration: "9 分钟", quality: "良好", signals: "人脸存在 94% · 画面质量 86" },
];
</script>

<template>
  <div>
    <div class="page-head">
      <h2>
        视频会话摘要 <DemoBadge />
      </h2>
      <p>只读展示端侧派生信号；原始视频不出端，不在此页面回放。</p>
    </div>

    <div class="panel">
      <table>
        <thead>
          <tr><th>学生</th><th>时间</th><th>时长</th><th>画面质量</th><th>端侧信号</th><th>访问</th></tr>
        </thead>
        <tbody>
          <tr v-for="session in sessions" :key="session.student + session.time">
            <td>{{ session.student }}</td>
            <td>{{ session.time }}</td>
            <td>{{ session.duration }}</td>
            <td>{{ session.quality }}</td>
            <td>{{ session.signals }}</td>
            <td><button class="btn ghost small" type="button" disabled>演示版暂未开放</button></td>
          </tr>
        </tbody>
      </table>
    </div>

    <div class="note" style="margin-top: 12px">
      <strong>演示说明</strong>
      <br />
      本页为 W2 预览 fixture，字段与 OpenAPI 对齐；真实视频会话摘要接口在 W3 接入。所有视频访问都需要授权与访问理由，
      原始视频不出端。
    </div>
  </div>
</template>
