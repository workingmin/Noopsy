import { computed, reactive } from "vue";
import { api, type SessionInfo } from "@noopsy/api-client";

const state = reactive({
  session: null as SessionInfo | null,
  checked: false,
  loading: false,
});

export async function ensureSession(): Promise<boolean> {
  if (state.checked) return state.session !== null;
  state.loading = true;
  try {
    state.session = await api.session("s4a");
    return true;
  } catch {
    state.session = null;
    return false;
  } finally {
    state.checked = true;
    state.loading = false;
  }
}

export async function loginDemo(): Promise<void> {
  state.loading = true;
  try {
    await api.demoLogin("s4a-leader");
    state.session = await api.session("s4a");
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
    displayName: computed(() => state.session?.display_name || "校领导"),
    roleName: computed(() => state.session?.role_name || "校领导"),
    ensureSession,
    loginDemo,
    logout,
  };
}
