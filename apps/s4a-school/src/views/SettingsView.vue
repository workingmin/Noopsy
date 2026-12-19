<script setup lang="ts">
import { computed, reactive, ref } from "vue";
import { useBranding, type BrandingPreset } from "@noopsy/config";

const { branding, presets, presetId, setPreset, setOverride, resetOverride } = useBranding();
const notice = ref("");

const form = reactive<BrandingPreset>({ ...branding.value });
const presetOptions = computed(() =>
  Object.entries(presets.value).map(([id, preset]) => ({
    id,
    label: `${preset.schoolName} · ${preset.className}`,
  })),
);

function save() {
  setOverride({ ...form });
  notice.value = "已保存到当前浏览器，刷新后仍生效。";
}

function restore() {
  resetOverride();
  Object.assign(form, branding.value);
  notice.value = "已恢复为预设品牌配置。";
}

function onPresetChange(event: Event) {
  setPreset((event.target as HTMLSelectElement).value);
  Object.assign(form, branding.value);
  notice.value = "已切换预设，全站刷新后生效。";
}
</script>

<template>
  <div>
    <div class="page-head">
      <h2>演示设置</h2>
      <p>仅影响当前浏览器的展示别名，不写入租户档案。跨设备统一请用 <code>?preset=</code> 或修改 demo-config.json。</p>
    </div>

    <div v-if="notice" class="note" style="margin-bottom: 12px">{{ notice }}</div>

    <section class="cols">
      <div class="panel">
        <div class="panel-head"><h3>品牌与班级展示</h3></div>
        <form class="form-grid" @submit.prevent="save">
          <label class="field">
            <span>预设</span>
            <select :value="presetId" @change="onPresetChange">
              <option v-for="option in presetOptions" :key="option.id" :value="option.id">
                {{ option.label }}
              </option>
            </select>
          </label>
          <label class="field">
            <span>区县名称</span>
            <input v-model.trim="form.districtName" required />
          </label>
          <label class="field">
            <span>学校全称</span>
            <input v-model.trim="form.schoolName" required />
          </label>
          <label class="field">
            <span>学校简称</span>
            <input v-model.trim="form.schoolShortName" required />
          </label>
          <label class="field">
            <span>班级名称</span>
            <input v-model.trim="form.className" required />
          </label>
          <label class="field">
            <span>Logo 文字</span>
            <input v-model.trim="form.logoText" maxlength="2" required />
          </label>
          <div style="display: flex; gap: 8px">
            <button class="btn" type="submit">保存到当前浏览器</button>
            <button class="btn ghost" type="button" @click="restore">恢复默认</button>
          </div>
        </form>
      </div>

      <div class="stack">
        <div class="note">
          <strong>生效范围</strong>
          <br />
          保存后同域下的 Portal、S1、S3 与 S4a 读取同一 <code>localStorage.noopsy.demo.brandOverride</code>，
          刷新即生效；服务端数据与租户名称不变。
        </div>
        <div class="note">
          <strong>视频能力</strong>
          <br />
          测试环境仅对 <code>/student/</code> 放开摄像头；S1 画面本地处理、不录制、不上传。校级端不直接访问原始视频。
        </div>
        <div class="note">
          <strong>演示会话</strong>
          <br />
          当前身份为固定 persona「赵校长」，会话有效期 2 小时；每次签发都会写入审计日志。演示结束后由运维关闭
          <code>DEMO_MODE</code>。
        </div>
      </div>
    </section>
  </div>
</template>
