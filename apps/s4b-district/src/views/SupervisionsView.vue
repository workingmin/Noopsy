<script setup lang="ts">
import { reactive } from "vue";
import { DemoBadge } from "@noopsy/ui";
import { supervisions } from "../lib/fixtures";

const state = reactive<Record<string, string>>({});

function escalate(id: string) {
  state[id] = "已升级";
}

function close(id: string) {
  state[id] = "已闭环";
}
</script>

<template>
  <div class="page-head">
    <h2>督办工作台</h2>
    <p>2026 年 12 月 · 待督办 4 件 · 高 1 / 中 1 / 低 2 · 本月已闭环 31 · 平均闭环 2.4 天</p>
  </div>

  <section class="kpi-grid">
    <div class="kpi"><small>待督办</small><b class="warn">4</b><span>高 1 · 中 1 · 低 2</span></div>
    <div class="kpi"><small>本月已闭环</small><b>31</b><span>平均 2.4 天</span></div>
    <div class="kpi"><small>超时督办</small><b class="danger">1</b><span>云栖二中 · 橙色复核</span></div>
    <div class="kpi"><small>会商覆盖</small><b>84%</b><span>目标 ≥ 80%</span></div>
  </section>

  <div class="toolbar">
    <select aria-label="督办等级"><option>全部等级</option><option>高</option><option>中</option><option>低</option></select>
    <select aria-label="状态"><option>全部状态</option><option>待处理</option><option>跟进中</option><option>已闭环</option></select>
    <DemoBadge />
  </div>

  <section class="panel">
    <div class="panel-head"><h3>督办清单</h3><span class="muted">按超时风险排序</span></div>
    <div class="supervision-list">
      <article v-for="item in supervisions" :key="item.id" class="supervision-item">
        <span class="badge" :class="item.level">{{ item.due }}</span>
        <div class="supervision-main">
          <b>{{ item.school }}</b>
          <p>{{ item.subject }}</p>
          <small>{{ item.id }} · 责任部门 {{ item.owner }}</small>
        </div>
        <div class="supervision-side">
          <span class="badge" :class="state[item.id] === '已闭环' ? 'green' : state[item.id] === '已升级' ? 'red' : 'gray'">
            {{ state[item.id] || item.state }}
          </span>
          <template v-if="!state[item.id]">
            <button class="btn ghost small" type="button" @click="escalate(item.id)">升级</button>
            <button class="btn small" type="button" @click="close(item.id)">标记闭环</button>
          </template>
        </div>
      </article>
    </div>
  </section>

  <p class="note-line">督办对象是学校与责任部门，不针对学生个人。闭环需附处置摘要与佐证材料，敏感材料仅区级管理员可查看。</p>
</template>
