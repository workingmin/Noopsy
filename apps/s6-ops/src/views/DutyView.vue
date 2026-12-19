<script setup lang="ts">
import { reactive } from "vue";
import { DemoBadge } from "@noopsy/ui";
import { dutyEvents, onCall } from "../lib/fixtures";

const acked = reactive<Record<string, string>>({});
</script>

<template>
  <div class="page-head">
    <h2>危机值守</h2>
    <p>进行中 2 红 2 橙 · 平均响应 3.2 分钟 · 今日已闭环 9 · 升级 0</p>
  </div>

  <section class="kpi-grid">
    <div class="kpi"><small>进行中红色</small><b class="danger">2</b><span>均已建立联系</span></div>
    <div class="kpi"><small>进行中橙色</small><b class="warn">2</b><span>1 待回访 · 1 已安排会商</span></div>
    <div class="kpi"><small>平均响应</small><b>3.2m</b><span>目标 ≤ 5 分钟</span></div>
    <div class="kpi"><small>今日闭环</small><b>9</b><span>无升级 · 无超时</span></div>
  </section>

  <section class="panel">
    <div class="panel-head"><h3>值守事件 <DemoBadge /></h3><span class="muted">按风险等级与时间排序</span></div>
    <div class="duty-list">
      <article v-for="item in dutyEvents" :key="item.id" class="duty-item" :class="item.level">
        <span class="duty-time">{{ item.time }}</span>
        <div class="duty-main">
          <b>{{ item.title }}</b>
          <p>{{ item.note }}</p>
          <small>{{ item.id }} · {{ item.timer }}</small>
        </div>
        <div class="duty-side">
          <span class="badge" :class="item.level">{{ item.state }}</span>
          <button v-if="!acked[item.id]" class="btn small" type="button" @click="acked[item.id] = '已确认'">确认接手</button>
          <span v-else class="badge green">{{ acked[item.id] }}</span>
        </div>
      </article>
    </div>
  </section>

  <section class="cols">
    <div class="panel">
      <div class="panel-head"><h3>今日值守</h3><span class="muted">主班 + 备班 + 机构夜间</span></div>
      <div class="record-list">
        <div v-for="item in onCall" :key="item.name" class="record-item">
          <span class="badge" :class="item.state === '在线' ? 'green' : 'yellow'">{{ item.state }}</span>
          <div><b>{{ item.name }}</b><small>{{ item.role }} · {{ item.phone }}</small></div>
        </div>
      </div>
    </div>
    <div class="panel">
      <div class="panel-head"><h3>升级规则</h3></div>
      <div class="note-list">
        <p>红色事件 1 分钟内未确认，自动呼叫备班并短信通知运营负责人。</p>
        <p>3 分钟未建立有效联系，升级至心理督导与合作机构夜间值班。</p>
        <p>涉及人身安全时，按属地预案联动 110 / 120 与监护人。</p>
        <p>所有事件只记录处置动作与时间线，不在运营后台展示对话原文。</p>
      </div>
    </div>
  </section>
</template>
