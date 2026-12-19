import { computed, reactive } from "vue";
import { api, type ClassCodeLoginInput, type StudentMe } from "@noopsy/api-client";

const state = reactive({
  me: null as StudentMe | null,
  checked: false,
  loading: false,
});

export async function ensureSession(): Promise<boolean> {
  if (state.checked) return state.me !== null;
  state.loading = true;
  try {
    state.me = await api.studentMe();
    return true;
  } catch {
    state.me = null;
    return false;
  } finally {
    state.checked = true;
    state.loading = false;
  }
}

export async function login(input: ClassCodeLoginInput): Promise<void> {
  const result = await api.loginWithClassCode(input);
  state.me = {
    id: result.student.id,
    display_name: result.student.display_name,
    class_name: result.student.class_name,
    role: "student",
    scope: "self",
    tenant_id: "",
    org_ids: [],
    expires_at: result.expires_at,
    source: "class_code",
  };
  state.checked = true;
}

export async function logout(): Promise<void> {
  try {
    await api.logout();
  } finally {
    state.me = null;
    state.checked = true;
  }
}

export function useSession() {
  return {
    me: computed(() => state.me),
    loading: computed(() => state.loading),
    loggedIn: computed(() => state.me !== null),
    login,
    logout,
    ensureSession,
  };
}
