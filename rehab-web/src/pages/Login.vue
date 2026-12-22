<script setup lang="ts">
import { ref } from "vue";
import { useRouter, useRoute } from "vue-router";
import { useAuth } from "../core/auth";
import { allowed, homeFor } from "../core/permissions";
import { errorText } from "../core/api";
import Modal from "../components/Modal.vue";
import loginImage from "../assets/login-side.webp";
const auth = useAuth(),
  router = useRouter(),
  route = useRoute();
let remembered = "";
try {
  remembered = localStorage.getItem("kangfu.remember.username") || "";
} catch {}
const remember = ref(!!remembered),
  help = ref(false),
  showPassword = ref(false);
const username = ref(remembered),
  password = ref(""),
  busy = ref(false),
  error = ref("");
async function submit() {
  busy.value = true;
  error.value = "";
  try {
    await auth.login(username.value.trim(), password.value);
    try {
      if (remember.value)
        localStorage.setItem("kangfu.remember.username", username.value.trim());
      else localStorage.removeItem("kangfu.remember.username");
    } catch {}
    const next = String(route.query.next || "");
    await router.replace(
      allowed(auth.user!.role, next) ? next : homeFor(auth.user!.role),
    );
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <main class="login-page">
    <section class="login-visual" aria-label="康复训练场景">
      <img
        :src="loginImage"
        alt="治疗师为患者做康复训练"
        fetchpriority="high"
      />
    </section>
    <section class="login-form-area">
      <form class="login-form" @submit.prevent="submit">
        <div class="login-logo" aria-hidden="true">
          <svg
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <path d="M12 21s-7-4.5-7-10a7 7 0 0 1 14 0c0 5.5-7 10-7 10z" />
            <circle cx="12" cy="11" r="2.5" />
          </svg>
        </div>
        <header class="login-heading">
          <h1>康复临床实训平台</h1>
          <p>使用教师账号或学生学号登录</p>
        </header>
        <label
          >账号<input
            v-model="username"
            autocomplete="username"
            placeholder="教师账号 / 学生学号"
            required
            maxlength="100" /></label
        ><label
          >密码<input
            v-model="password"
            :type="showPassword ? 'text' : 'password'"
            autocomplete="current-password"
            placeholder="请输入密码"
            required
            maxlength="200"
        /></label>
        <div class="actions">
          <label class="check"
            ><input v-model="remember" type="checkbox" />记住账号</label
          ><button
            type="button"
            class="text-button"
            @click="showPassword = !showPassword"
          >
            {{ showPassword ? "隐藏密码" : "显示密码" }}</button
          ><button type="button" class="text-button" @click="help = true">
            忘记密码
          </button>
        </div>
        <p v-if="route.query.expired && !error" class="notice">
          登录已过期，请重新登录。已提交的数据已保留。
        </p>
        <p v-if="route.query.connection && !error" class="error" role="alert">
          验证登录时连接失败，请检查网络后重试。
        </p>
        <p v-if="error" class="error" role="alert">{{ error }}</p>
        <button class="primary login-submit" :disabled="busy">
          {{ busy ? "正在登录…" : "登 录" }}
        </button>
        <p class="login-help">学生账号由任课教师分配，如需帮助请联系教师。</p>
      </form>
    </section>
  </main>
  <Modal v-if="help" title="账号与密码帮助" @close="help = false"
    ><p>
      学生账号由任课教师添加或导入。忘记密码时，请联系教师在班级学生名单中重置密码；教师账号请联系系统维护人员处理。
    </p></Modal
  >
</template>
