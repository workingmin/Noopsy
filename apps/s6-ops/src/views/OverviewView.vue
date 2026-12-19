<script setup lang="ts">
import { DemoBadge } from "@noopsy/ui";
import { channels, funnel, opsKpis, releases } from "../lib/fixtures";
</script>

<template>
  <div class="page-head">
    <h2>运营总览</h2>
    <p>2026-12-19 · 实时 · 所有系统正常 · 平台运营与内容/模型运营视角</p>
  </div>

  <section class="kpi-grid">
    <div v-for="item in opsKpis" :key="item.label" class="kpi">
      <small>{{ item.label }}</small>
      <b :class="item.tone">{{ item.value }}</b>
      <span>{{ item.note }}</span>
    </div>
  </section>

  <section class="cols">
    <div class="panel">
      <div class="panel-head"><h3>L1 线路健康 <DemoBadge /></h3><span class="muted">模型网关 · 与业务隔离</span></div>
      <div class="lane-grid">
        <div class="lane">
          <span class="lane-title">fast <i class="dot green"></i></span>
          <b>1.2s</b><small>风险识别 · 今日 8,420 次</small>
        </div>
        <div class="lane">
          <span class="lane-title">standard <i class="dot green"></i></span>
          <b>1.4s</b><small>对话主链路 · 今日 3,960 次</small>
        </div>
        <div class="lane">
          <span class="lane-title">economy <i class="dot orange"></i></span>
          <b>2.1s</b><small>摘要 / 批处理 · 今日 106 次</small>
        </div>
      </div>
      <table>
        <thead><tr><th>渠道（脱敏）</th><th>协议</th><th>状态</th><th>成功率</th><th>占比</th></tr></thead>
        <tbody>
          <tr v-for="item in channels" :key="item.name">
            <td>{{ item.name }}</td>
            <td>{{ item.protocol }}</td>
            <td><span class="badge" :class="item.tone">{{ item.state }}</span></td>
            <td>{{ item.rate }}</td>
            <td class="muted">{{ item.share }}</td>
          </tr>
        </tbody>
      </table>
      <p class="panel-note">业务只认伞模型名与线路，不感知渠道；密钥、重试、熔断均在 L1 内完成。</p>
    </div>

    <div class="panel">
      <div class="panel-head"><h3>风险识别漏斗 <DemoBadge /></h3><RouterLink to="/models">评测集 ›</RouterLink></div>
      <div class="funnel">
        <div v-for="item in funnel" :key="item.label" class="funnel-row">
          <span class="funnel-label">{{ item.label }}</span>
          <span class="funnel-track"><i :style="{ width: item.width + '%' }"></i></span>
          <b>{{ item.count }}</b>
        </div>
      </div>
      <p class="panel-note">漏斗仅统计聚合数量，不展示对话原文；命中样本需经值守复核后才可转人工。</p>
    </div>
  </section>

  <section class="panel">
    <div class="panel-head"><h3>L2 能力发布 <DemoBadge /></h3><RouterLink to="/models">管理发布 ›</RouterLink></div>
    <table>
      <thead><tr><th>能力键</th><th>版本</th><th>状态</th><th>灰度</th><th>说明</th></tr></thead>
      <tbody>
        <tr v-for="item in releases" :key="item.capability">
          <td><code>{{ item.capability }}</code></td>
          <td>{{ item.version }}</td>
          <td><span class="badge" :class="item.state === '生效' ? 'green' : 'yellow'">{{ item.state }}</span></td>
          <td>{{ item.gray }}</td>
          <td class="muted">{{ item.note }}</td>
        </tr>
      </tbody>
    </table>
    <p class="panel-note">发布前需通过 500 条评测集与红队用例；新会话冻结版本，更新不影响进行中的会话。</p>
  </section>
</template>
