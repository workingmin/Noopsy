import { computed, reactive } from "vue";
import { api, type SessionInfo } from "@noopsy/api-client";

export type DemoPersona = "s3-psy" | "s3-head";

const state = reactive({
  session: null as SessionInfo | null,
  checked: false,
  loading: false,
});

export async function ensureSession(): Promise<boolean> {
  if (state.checked) return state.session !== null;
  state.loading = true;
  try {
    state.session = await api.session("s3");
    return true;
  } catch {
    state.session = null;
    return false;
  } finally {
    state.checked = true;
    state.loading = false;
  }
}

export async function loginDemo(persona: DemoPersona): Promise<void> {
  state.loading = true;
  try {
    await api.demoLogin(persona);
    state.session = await api.session("s3");
    state.checked = true;
  } finally {
    state.loading = false;
  }
}

export async function logout(): Promise<void> {
  try {
    await api.logout();
  } finally {
    state.session = null;
    state.checked = true;
  }
}

export function useSession() {
  return {
    session: computed(() => state.session),
    loading: computed(() => state.loading),
    loggedIn: computed(() => state.session !== null),
    displayName: computed(() => state.session?.display_name || "教职工"),
    roleName: computed(() => state.session?.role_name || "教职工"),
    ensureSession,
    loginDemo,
    logout,
  };
}
