<script setup lang="ts">
import { DemoBadge } from "@noopsy/ui";
import { dispatchPool, orgKpis, qualityRecords, weeklyShifts } from "../../lib/fixtures";
</script>

<template>
  <div class="page-head">
    <h2>机构工作台</h2>
    <p>云栖心理中心 · 签约咨询师 18 人 · 合作校 6 所 · 本周履约率 96.4%</p>
  </div>

  <section class="kpi-grid">
    <div v-for="item in orgKpis" :key="item.label" class="kpi">
      <small>{{ item.label }}</small>
      <b>{{ item.value }}</b>
      <span>{{ item.note }}</span>
    </div>
  </section>

  <section class="cols">
    <div class="stack">
      <div class="panel">
        <div class="panel-head">
          <h3>派单池 <DemoBadge /></h3>
          <RouterLink to="/web/dispatch">前往派单 ›</RouterLink>
        </div>
        <table>
          <thead>
            <tr><th>学校</th><th>年级</th><th>议题</th><th>等级</th><th>等待</th></tr>
          </thead>
          <tbody>
            <tr v-for="item in dispatchPool" :key="item.id">
              <td>{{ item.school }}</td>
              <td>{{ item.grade }}</td>
              <td>{{ item.topic }}</td>
              <td><span class="badge" :class="item.level">{{ item.level === 'orange' ? '橙色' : '黄色' }}</span></td>
              <td class="muted">{{ item.wait }}</td>
            </tr>
          </tbody>
        </table>
      </div>

      <div class="panel">
        <div class="panel-head">
          <h3>本周排班 <DemoBadge /></h3>
          <RouterLink to="/web/dispatch">调整排班 ›</RouterLink>
        </div>
        <div class="shift-list">
          <div v-for="day in weeklyShifts" :key="day.day" class="shift-day">
            <b>{{ day.day }}</b>
            <span v-for="item in day.items" :key="item">{{ item }}</span>
          </div>
        </div>
      </div>
    </div>

    <div class="stack">
      <div class="panel">
        <div class="panel-head"><h3>履约质控 <DemoBadge /></h3><RouterLink to="/web/quality">查看全部 ›</RouterLink></div>
        <div class="record-list">
          <div v-for="item in qualityRecords" :key="item.client" class="record-item">
            <span class="badge" :class="item.tone">{{ item.state }}</span>
            <div><b>{{ item.client }}</b><small>{{ item.note }}</small></div>
          </div>
        </div>
      </div>

      <div class="panel">
        <div class="panel-head"><h3>运营提示</h3></div>
        <div class="note-list">
          <p>陈老师本周已满负荷，新派单优先分配李老师与周老师。</p>
          <p>12/18 督导会议纪要待归档，截止 12/20。</p>
          <p>机构对账周期为自然月，本月结算单将于 1/3 生成。</p>
        </div>
      </div>
    </div>
  </section>
</template>
