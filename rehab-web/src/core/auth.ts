import { defineStore } from "pinia";
import { ref } from "vue";
import { api, ApiError, setToken } from "./api";
import { homeFor } from "./permissions";
import type { User } from "./types";
const key = "kangfu.vue.session.v1";
export const useAuth = defineStore("auth", () => {
  const user = ref<User | null>(null);
  const verified = ref(false);
  let credential = "";
  let pending: Promise<void> | null = null;
  let epoch = 0;
  function clear() {
    epoch++;
    pending = null;
    user.value = null;
    credential = "";
    verified.value = false;
    setToken("");
    sessionStorage.removeItem(key);
  }
  function remember() {
    sessionStorage.setItem(
      key,
      JSON.stringify({ token: credential, user: user.value }),
    );
  }
  async function restore() {
    if (verified.value) return;
    if (pending) return pending;
    const version = epoch;
    pending = (async () => {
      try {
        const stored = JSON.parse(sessionStorage.getItem(key) || "null") as {
          token: string;
          user: User;
        } | null;
        if (!stored?.token) return;
        credential = stored.token;
        setToken(credential);
        const actual = await api<User>("/v1/auth/me");
        if (version !== epoch) return;
        if (homeFor(actual.role) === "/login") {
          clear();
          return;
        }
        user.value = {
          ...actual,
          display_name:
            actual.username === stored.user?.username
              ? stored.user.display_name
              : actual.username,
        };
        verified.value = true;
        remember();
      } catch (error) {
        if (error instanceof ApiError && error.status === 401) clear();
        else throw error;
      }
    })().finally(() => {
      if (version === epoch) pending = null;
    });
    return pending;
  }
  async function login(username: string, password: string) {
    clear();
    const result = await api<{ access_token: string; user: User }>(
      "/v1/auth/login",
      "POST",
      { username, password },
    );
    if (homeFor(result.user.role) === "/login")
      throw new Error("当前账号未分配可用角色，请联系教师");
    credential = result.access_token;
    setToken(credential);
    user.value = result.user;
    verified.value = true;
    remember();
  }
  async function logout() {
    try {
      await api("/v1/auth/logout", "POST", {});
    } finally {
      clear();
    }
  }
  return { user, verified, restore, login, logout, clear };
});
