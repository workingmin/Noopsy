<script setup lang="ts">
import { DemoBadge } from "@noopsy/ui";

const exports = [
  { id: "EXP-20261218-01", resource: "测评汇总", format: "xlsx", requester: "王老师", status: "待审批", created: "12-18 14:20" },
  { id: "EXP-20261217-03", resource: "预警台账", format: "csv", requester: "李老师", status: "已通过", created: "12-17 09:05" },
  { id: "EXP-20261215-02", resource: "咨询履约", format: "xlsx", requester: "陈咨询师", status: "已导出", created: "12-15 16:40" },
];
</script>

<template>
  <div>
    <div class="page-head">
      <h2>
        导出审批 <DemoBadge />
      </h2>
      <p>导出申请、审批与下载；真实导出接口为 W3 范围。</p>
    </div>

    <div class="panel">
      <table>
        <thead>
          <tr><th>编号</th><th>资源</th><th>格式</th><th>申请人</th><th>状态</th><th>时间</th><th>操作</th></tr>
        </thead>
        <tbody>
          <tr v-for="item in exports" :key="item.id">
            <td>{{ item.id }}</td>
            <td>{{ item.resource }}</td>
            <td>{{ item.format }}</td>
            <td>{{ item.requester }}</td>
            <td>{{ item.status }}</td>
            <td>{{ item.created }}</td>
            <td><button class="btn ghost small" type="button" disabled>演示版暂未开放</button></td>
          </tr>
        </tbody>
      </table>
    </div>

    <div class="note" style="margin-top: 12px">
      导出审批会记录用途、接收方与加密方式；演示期不生成真实文件，也不包含真实学生数据。
    </div>
  </div>
</template>
