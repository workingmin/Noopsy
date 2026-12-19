import { computed, readonly, ref } from "vue";
import presetsFile from "./presets.json";

export type BrandingPreset = {
  platformName: string;
  districtName: string;
  schoolName: string;
  schoolShortName: string;
  className: string;
  logoText: string;
};

export type DemoConfig = {
  defaultPreset: string;
  presets: Record<string, BrandingPreset>;
};

const PRESET_KEY = "noopsy.demo.preset";
const OVERRIDE_KEY = "noopsy.demo.brandOverride";

const config = ref<DemoConfig>(presetsFile as DemoConfig);
const presetId = ref(config.value.defaultPreset);
const override = ref<Partial<BrandingPreset>>({});
const ready = ref(false);

function storage(): Storage | null {
  try {
    return window.localStorage;
  } catch {
    return null;
  }
}

function normalizeConfig(input: unknown): DemoConfig | null {
  if (!input || typeof input !== "object") return null;
  const value = input as Partial<DemoConfig>;
  if (!value.presets || typeof value.presets !== "object") return null;
  if (!value.defaultPreset || !value.presets[value.defaultPreset]) return null;
  return value as DemoConfig;
}

export async function initBranding(): Promise<void> {
  if (ready.value) return;

  try {
    const response = await fetch("/demo-config.json", { cache: "no-store" });
    if (response.ok) {
      const remote = normalizeConfig(await response.json());
      if (remote) config.value = remote;
    }
  } catch {
    // Offline demo falls back to the bundled presets.
  }

  const fromUrl = new URLSearchParams(window.location.search).get("preset");
  const stored = storage()?.getItem(PRESET_KEY);
  const candidate = fromUrl || stored || config.value.defaultPreset;
  presetId.value = config.value.presets[candidate]
    ? candidate
    : config.value.defaultPreset;

  const rawOverride = storage()?.getItem(OVERRIDE_KEY);
  if (rawOverride) {
    try {
      override.value = JSON.parse(rawOverride) as Partial<BrandingPreset>;
    } catch {
      override.value = {};
    }
  }

  ready.value = true;
}

export const branding = computed<BrandingPreset>(() => {
  const base =
    config.value.presets[presetId.value] ??
    config.value.presets[config.value.defaultPreset];
  return { ...base, ...override.value };
});

export function useBranding() {
  return {
    branding,
    presets: computed(() => config.value.presets),
    presetId: readonly(presetId),
    ready: readonly(ready),
    setPreset(id: string) {
      if (!config.value.presets[id]) return;
      presetId.value = id;
      storage()?.setItem(PRESET_KEY, id);
      override.value = {};
      storage()?.removeItem(OVERRIDE_KEY);
    },
    setOverride(patch: Partial<BrandingPreset>) {
      override.value = { ...override.value, ...patch };
      storage()?.setItem(OVERRIDE_KEY, JSON.stringify(override.value));
    },
    resetOverride() {
      override.value = {};
      storage()?.removeItem(OVERRIDE_KEY);
    },
  };
}
