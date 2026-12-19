<script setup lang="ts">
import { reactive } from "vue";
import { DemoBadge } from "@noopsy/ui";
import { reviewQueue } from "../lib/fixtures";

const acted = reactive<Record<string, string>>({});

function act(id: string, action: string) {
  acted[id] = action;
}

function reset(id: string) {
  delete acted[id];
}
</script>

<template>
  <div class="page-head">
    <h2>内容审核</h2>
    <p>审核队列 6 待处理 · 超时 0 · 今日已审 28 · 今日漏放 0</p>
  </div>

  <div class="toolbar">
    <select aria-label="内容类型"><option>全部类型</option><option>练习包</option><option>科普内容</option><option>话术卡</option></select>
    <select aria-label="优先级"><option>全部优先级</option><option>高敏</option><option>P1</option><option>P2</option></select>
    <DemoBadge />
  </div>

  <section class="panel">
    <div class="panel-head"><h3>待审内容</h3><span class="muted">先审后发 · 可按版本回滚</span></div>
    <div class="review-list">
      <article v-for="item in reviewQueue" :key="item.id" class="review-item">
        <div class="review-head">
          <span class="badge" :class="item.level">{{ item.type }}</span>
          <b>{{ item.title }}</b>
          <span v-if="acted[item.id]" class="badge green">{{ acted[item.id] }}</span>
          <span v-else class="muted review-id">{{ item.id }}</span>
        </div>
        <p>{{ item.body }}</p>
        <div class="review-actions">
          <template v-if="!acted[item.id]">
            <button class="btn small" type="button" @click="act(item.id, '已通过')">通过</button>
            <button class="btn ghost small" type="button" @click="act(item.id, '已退回')">退回修改</button>
            <button class="btn ghost small" type="button" @click="act(item.id, '已下架')">下架</button>
          </template>
          <button v-else class="btn ghost small" type="button" @click="reset(item.id)">撤销演示操作</button>
        </div>
      </article>
    </div>
  </section>

  <p class="note-line">高风险内容需心理专家与运营双人复核；审核动作、版本差异与回滚记录全部留痕，演示版不写入真实内容库。</p>
</template>
