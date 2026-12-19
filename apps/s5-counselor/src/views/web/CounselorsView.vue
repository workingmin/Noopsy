<script setup lang="ts">
import { DemoBadge } from "@noopsy/ui";
import { orgCounselors } from "../../lib/fixtures";
</script>

<template>
  <div class="page-head">
    <h2>咨询师管理</h2>
    <p>签约咨询师 18 人 · 在岗 15 · 满负荷 2 · 请假 1 · 资质到期提醒 0</p>
  </div>

  <div class="toolbar">
    <select aria-label="筛选状态"><option>全部状态</option><option>在岗</option><option>满负荷</option><option>请假</option></select>
    <button class="btn ghost small" type="button">邀请咨询师</button>
    <DemoBadge />
  </div>

  <section class="panel">
    <div class="panel-head"><h3>咨询师列表</h3><span class="muted">展示 6 / 18</span></div>
    <table>
      <thead>
        <tr><th>姓名</th><th>资质</th><th>合作校</th><th>本周个案</th><th>状态</th><th>操作</th></tr>
      </thead>
      <tbody>
        <tr v-for="item in orgCounselors" :key="item.name">
          <td><b>{{ item.name }}</b></td>
          <td>{{ item.credential }}</td>
          <td>{{ item.schools }}</td>
          <td>{{ item.load }}</td>
          <td>
            <span class="badge" :class="item.state === '满负荷' ? 'orange' : item.state === '请假' ? 'gray' : item.state === '督导中' ? 'yellow' : 'green'">{{ item.state }}</span>
          </td>
          <td><button class="btn ghost small" type="button">查看排班</button></td>
        </tr>
      </tbody>
    </table>
  </section>

  <section class="panel">
    <div class="panel-head"><h3>准入与合规</h3></div>
    <div class="note-list">
      <p>入驻前需完成资质核验、背景审查与平台伦理培训，三者缺一不可。</p>
      <p>咨询师只能在被分配的学校与个案范围内访问数据，跨校访问需机构管理员审批。</p>
      <p>资质到期前 60 天自动提醒；逾期未更新将暂停接单。</p>
    </div>
  </section>
</template>
