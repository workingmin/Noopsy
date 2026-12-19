<script setup lang="ts">
import { DemoBadge } from "@noopsy/ui";
import { tenants } from "../lib/fixtures";
</script>

<template>
  <div class="page-head">
    <h2>租户与学校</h2>
    <p>活跃租户 42 · 学校 42 · 区县 3 · 本周新增 2 · 欠费提醒 1</p>
  </div>

  <div class="toolbar">
    <select aria-label="租户类型"><option>全部类型</option><option>区县</option><option>学校</option></select>
    <input placeholder="搜索租户名称" aria-label="搜索租户名称" />
    <button class="btn ghost small" type="button">新建租户</button>
    <DemoBadge />
  </div>

  <section class="panel">
    <div class="panel-head"><h3>租户列表</h3><span class="muted">展示 6 / 42</span></div>
    <table>
      <thead>
        <tr><th>租户</th><th>类型</th><th>区域</th><th>学校数</th><th>学生数</th><th>状态</th><th>到期日</th><th>操作</th></tr>
      </thead>
      <tbody>
        <tr v-for="item in tenants" :key="item.name">
          <td><b>{{ item.name }}</b></td>
          <td>{{ item.type }}</td>
          <td>{{ item.region }}</td>
          <td>{{ item.schools }}</td>
          <td>{{ item.students }}</td>
          <td>
            <span class="badge" :class="item.state === '正常' ? 'green' : item.state === '试用' ? 'yellow' : 'orange'">{{ item.state }}</span>
          </td>
          <td class="muted">{{ item.renewal }}</td>
          <td><button class="btn ghost small" type="button">查看</button></td>
        </tr>
      </tbody>
    </table>
  </section>

  <section class="cols">
    <div class="panel">
      <div class="panel-head"><h3>租户隔离</h3></div>
      <div class="note-list">
        <p>每个租户独立数据域、独立密钥与独立审计流；跨租户查询需双人审批。</p>
        <p>区县租户只接收学校聚合数据，默认不下钻个人，样本小于 10 自动抑制。</p>
        <p>学校租户可管理本校师生与班级，不可访问其他学校数据。</p>
      </div>
    </div>
    <div class="panel">
      <div class="panel-head"><h3>开通流程</h3></div>
      <div class="note-list">
        <p>1. 资质与合规材料核验（办学许可、等保、数据授权）。</p>
        <p>2. 签署数据处理协议与未成年人保护附件。</p>
        <p>3. 创建租户、导入组织架构、配置通知渠道。</p>
        <p>4. 完成管理员培训后启用生产流量。</p>
      </div>
    </div>
  </section>
</template>
