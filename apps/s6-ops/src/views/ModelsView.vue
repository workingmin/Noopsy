<script setup lang="ts">
import { DemoBadge } from "@noopsy/ui";
import { channels, releases } from "../lib/fixtures";
</script>

<template>
  <div class="page-head">
    <h2>模型与能力</h2>
    <p>L1 渠道与线路、L2 能力版本、评测集与灰度；业务不直接依赖厂商模型名。</p>
  </div>

  <section class="l3-grid">
    <div class="l3-card">
      <span class="badge green">L1 · fast</span>
      <h3>风险识别线路</h3>
      <p>低延迟判定，服务测评答案与对话风险扫描；主备渠道自动切换。</p>
      <b>1.2s</b><small>p95 首字 · 今日 8,420 次</small>
    </div>
    <div class="l3-card">
      <span class="badge green">L1 · standard</span>
      <h3>对话主链路</h3>
      <p>承载学生 AI 聊聊与家长/咨询师辅助问答，按会话冻结能力版本。</p>
      <b>1.4s</b><small>p95 首字 · 今日 3,960 次</small>
    </div>
    <div class="l3-card">
      <span class="badge orange">L1 · economy</span>
      <h3>摘要 / 批处理</h3>
      <p>个案摘要、周报与离线评测；允许更长时延与更低单价。</p>
      <b>2.1s</b><small>p95 首字 · 今日 106 次</small>
    </div>
  </section>

  <section class="cols">
    <div class="panel">
      <div class="panel-head"><h3>L2 能力版本 <DemoBadge /></h3><span class="muted">新会话冻结版本</span></div>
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
    </div>

    <div class="panel">
      <div class="panel-head"><h3>评测闸门</h3></div>
      <div class="note-list">
        <p>上线前：500 条标注评测集 + 120 条红队用例，风险召回不低于 0.95。</p>
        <p>灰度期：按会话 5% → 30% → 100% 放量，每阶段观察 24 小时。</p>
        <p>回滚：任一阶段触发高危漏判或首字 p95 超 2.5s，自动回滚上一版本。</p>
        <p>审计：能力版本、渠道、提示词哈希与调用量的变更均写入审计日志。</p>
      </div>
    </div>
  </section>

  <section class="panel">
    <div class="panel-head"><h3>渠道状态</h3><span class="muted">脱敏展示</span></div>
    <table>
      <thead><tr><th>渠道</th><th>协议</th><th>状态</th><th>成功率</th><th>占比</th></tr></thead>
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
  </section>
</template>
