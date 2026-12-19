<script setup lang="ts">
import { reactive } from "vue";
import { DemoBadge } from "@noopsy/ui";
import { dispatchPool, orgCounselors, weeklyShifts } from "../../lib/fixtures";

const state = reactive<Record<string, string>>({});

function accept(id: string) {
  state[id] = "已接单";
}
</script>

<template>
  <div class="page-head">
    <h2>派单与排班</h2>
    <p>本周 12 月 15–21 日 · 待接单 3 · 超时 0 · 履约率 96.4%</p>
  </div>

  <div class="toolbar">
    <select aria-label="筛选学校"><option>全部学校</option><option>云栖实验中学</option><option>云栖二中</option></select>
    <select aria-label="筛选等级"><option>全部等级</option><option>橙色</option><option>黄色</option></select>
    <DemoBadge />
  </div>

  <section class="panel">
    <div class="panel-head"><h3>待接单池</h3><span class="muted">按等待时长排序</span></div>
    <table>
      <thead>
        <tr><th>编号</th><th>学校 / 年级</th><th>议题</th><th>年龄</th><th>方式</th><th>等级</th><th>等待</th><th>操作</th></tr>
      </thead>
      <tbody>
        <tr v-for="item in dispatchPool" :key="item.id">
          <td class="muted">{{ item.id }}</td>
          <td>{{ item.school }} · {{ item.grade }}</td>
          <td>{{ item.topic }}</td>
          <td>{{ item.age }}</td>
          <td>{{ item.mode }}</td>
          <td><span class="badge" :class="item.level">{{ item.level === 'orange' ? '橙色' : '黄色' }}</span></td>
          <td class="muted">{{ item.wait }}</td>
          <td>
            <button v-if="!state[item.id]" class="btn small" type="button" @click="accept(item.id)">接单</button>
            <span v-else class="badge green">{{ state[item.id] }}</span>
          </td>
        </tr>
      </tbody>
    </table>
  </section>

  <section class="cols">
    <div class="panel">
      <div class="panel-head"><h3>本周排班</h3><span class="muted">按咨询师查看</span></div>
      <div class="shift-list">
        <div v-for="day in weeklyShifts" :key="day.day" class="shift-day">
          <b>{{ day.day }}</b>
          <span v-for="item in day.items" :key="item">{{ item }}</span>
        </div>
      </div>
    </div>
    <div class="panel">
      <div class="panel-head"><h3>咨询师负荷</h3><span class="muted">本周</span></div>
      <div class="record-list">
        <div v-for="item in orgCounselors" :key="item.name" class="record-item">
          <span class="badge" :class="item.state === '满负荷' ? 'orange' : item.state === '请假' ? 'gray' : 'green'">{{ item.state }}</span>
          <div><b>{{ item.name }}</b><small>{{ item.schools }} · 个案 {{ item.load }}</small></div>
        </div>
      </div>
    </div>
  </section>
  <p class="note-line">派单只暴露年级、议题与风险等级；咨询师接单后才可见学生姓名与联系方式。</p>
</template>
