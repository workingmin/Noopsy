<script setup lang="ts">
withDefaults(
  defineProps<{
    source?: "api" | "demo";
    label?: string;
  }>(),
  {
    source: "demo",
    label: "演示数据",
  },
);
</script>

<template>
  <span v-if="source === 'demo'" class="demo-badge" title="该区块尚未接入真实接口">
    <i aria-hidden="true"></i>{{ label }}
  </span>
</template>

<style scoped>
.demo-badge {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 2px 8px;
  border-radius: 999px;
  background: #fff5e5;
  color: #b45309;
  font-size: 11px;
  font-weight: 700;
  line-height: 1.5;
  white-space: nowrap;
}

.demo-badge i {
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: currentColor;
}
</style>
