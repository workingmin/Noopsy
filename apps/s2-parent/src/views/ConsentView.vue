<script setup lang="ts">
import { reactive } from "vue";
import { DemoBadge } from "@noopsy/ui";
import { consents } from "../lib/fixtures";

const state = reactive(Object.fromEntries(consents.map((item) => [item.key, item.granted])));
</script>

<template>
  <section class="m-card">
    <span class="m-pill blue">监护人 · 林女士</span>
    <h2 style="margin-top: 8px">隐私与授权</h2>
    <p>小满 13 岁，未满 14 周岁。采集和共享信息需要你的单独同意，随时可以撤回。</p>
    <DemoBadge />
  </section>

  <div class="m-section">已授权</div>
  <div class="m-list">
    <label v-for="item in consents" :key="item.key" class="m-row consent-row">
      <div>
        <b>{{ item.title }}</b>
        <small>{{ item.note }}</small>
      </div>
      <input v-model="state[item.key]" type="checkbox" class="switch" />
    </label>
  </div>

  <div class="m-section">不可授权</div>
  <section class="m-card">
    <h3>咨询逐字记录</h3>
    <p>属于孩子隐私，除危机情况外不对家长开放。</p>
    <h3 style="margin-top: 12px">匿名信箱原文</h3>
    <p>仅在识别到危机时由值守人员按流程处理。</p>
  </section>

  <p class="m-note">
    撤回授权后，相关共享立即停止；已产生的记录按留存策略保存。如需删除，可提交申请并由平台在 15 个工作日内处理。
  </p>
</template>
