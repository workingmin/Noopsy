<script setup lang="ts">
import { DemoBadge } from "@noopsy/ui";
import { counselorProfile } from "../../lib/fixtures";
</script>

<template>
  <section class="m-card">
    <div class="profile-head">
      <span class="avatar-lg">李</span>
      <div>
        <h2>{{ counselorProfile.name }}</h2>
        <p>{{ counselorProfile.org }}</p>
        <p>{{ counselorProfile.credential }}</p>
      </div>
    </div>
    <DemoBadge />
  </section>

  <div class="m-grid-2" style="margin-top: 12px">
    <div class="m-stat"><small>本周服务</small><b>{{ counselorProfile.weeklyCount }}<em> 节</em></b></div>
    <div class="m-stat"><small>首访及时率</small><b>{{ counselorProfile.onTimeRate }}</b></div>
  </div>

  <div class="m-section">执业信息</div>
  <section class="m-card">
    <p>资质已由机构审核 · 有效期至 2027-08</p>
    <p>督导：王老师 · 每两周一次个体督导</p>
    <p>服务范围：12–18 岁青少年情绪与学业压力</p>
  </section>

  <div class="m-section">设置</div>
  <section class="m-card">
    <p>消息通知 · 已开启（预约提醒、派单、危机预案）</p>
    <p>语音转写 · 仅本机处理，原始音频不上传</p>
    <p>隐私与合规 · 查看咨询记录留存与共享规则</p>
  </section>

  <div class="m-actions">
    <a class="btn ghost" href="/">返回 S5 入口</a>
    <a class="btn ghost" href="/">返回演示首页</a>
  </div>
  <p class="m-note">演示会话不含真实身份。正式环境使用机构账号登录，并启用双因素认证。</p>
</template>
