<script setup lang="ts">
import { DemoBadge } from "@noopsy/ui";

const grades = [
  { name: "七年级", classes: 4, students: 48, completion: 0.92, red: 1, orange: 3, yellow: 6 },
  { name: "八年级", classes: 4, students: 46, completion: 0.87, red: 2, orange: 4, yellow: 8 },
  { name: "九年级", classes: 4, students: 44, completion: 0.81, red: 3, orange: 6, yellow: 9 },
];

function pct(value: number) {
  return `${Math.round(value * 100)}%`;
}
</script>

<template>
  <div>
    <div class="page-head">
      <h2>
        年级对比 <DemoBadge />
      </h2>
      <p>跨年级完成率与风险对比；当前为演示 fixture，口径与校级驾驶舱一致。</p>
    </div>

    <div class="panel">
      <table>
        <thead>
          <tr><th>年级</th><th>班级</th><th>学生</th><th>完成率</th><th>红色</th><th>橙色</th><th>黄色</th></tr>
        </thead>
        <tbody>
          <tr v-for="grade in grades" :key="grade.name">
            <td>{{ grade.name }}</td>
            <td>{{ grade.classes }}</td>
            <td>{{ grade.students }}</td>
            <td>{{ pct(grade.completion) }}</td>
            <td><span class="badge red">{{ grade.red }}</span></td>
            <td><span class="badge orange">{{ grade.orange }}</span></td>
            <td><span class="badge yellow">{{ grade.yellow }}</span></td>
          </tr>
        </tbody>
      </table>
    </div>

    <div class="note" style="margin-top: 12px">
      本页为 W2 演示块，待 W3 接入年级聚合接口后替换；页面数字不会写回真实租户档案。
    </div>
  </div>
</template>
