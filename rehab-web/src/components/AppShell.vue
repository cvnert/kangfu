<script setup lang="ts">
import { computed, nextTick, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useAuth } from "../core/auth";
import { useTeacher, useStudent } from "../core/data";
import { isTeacher } from "../core/permissions";
import { errorText } from "../core/api";
import AppIcon, { type IconName } from "./AppIcon.vue";
import NotificationLink from "./NotificationLink.vue";
import SemesterSwitcher from "./SemesterSwitcher.vue";
const auth = useAuth(),
  teacher = useTeacher(),
  student = useStudent(),
  route = useRoute(),
  router = useRouter();
const role = computed(() => isTeacher(auth.user?.role || ""));
const practiceWorkspace = computed(
  () => !role.value && route.path.startsWith("/student/practice/"),
);
const conversationWorkspace = computed(
  () =>
    practiceWorkspace.value &&
    (!route.params.module ||
      ["inquiry", "education"].includes(String(route.params.module))),
);
const busy = ref(true),
  error = ref(""),
  menuOpen = ref(false);
const semesterOpen = ref(false);
const navigationToggle = ref<HTMLButtonElement>();
async function closeMenu() {
  if (!menuOpen.value) return;
  menuOpen.value = false;
  await nextTick();
  navigationToggle.value?.focus();
}
const teacherLinks = [
  ["教学管理", ""],
  ["工作台", "dashboard"],
  ["班级管理", "classes"],
  ["题库管理", "cases"],
  ["作业", "assignments"],
  ["康复全周期实训", "journeys"],
  ["作答修改", "revisions"],
  ["班级公告", "announcements"],
  ["教学分析", ""],
  ["学情分析", "analysis"],
  ["学生评价", ""],
  ["成绩端", "grades"],
  ["能力分析", "ability"],
  ["成长报告", "growth"],
];
const navIcons: Record<string, IconName> = {
  dashboard: "dashboard",
  classes: "classes",
  cases: "qbank",
  assignments: "assignment",
  journeys: "trending",
  analysis: "analysis",
  grades: "grades",
  ability: "analysis",
  growth: "trending",
  records: "list",
  progress: "trending",
  training: "analysis",
  "training-records": "list",
  revisions: "assignment",
  announcements: "list",
};
const studentLinks = [
  ["病例实训", "cases"],
  ["康复全周期实训", "journeys"],
  ["学习记录", "records"],
  ["能力进阶", "progress"],
  ["专项训练", "training"],
  ["训练记录 / 错题本", "training-records"],
  ["作答修改", "revisions"],
];
const links = computed(() => (role.value ? teacherLinks : studentLinks));
async function load() {
  busy.value = true;
  error.value = "";
  try {
    await (role.value ? teacher.load(true) : student.load(true));
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
async function logout() {
  try {
    await auth.logout();
  } finally {
    teacher.reset();
    student.reset();
    await router.replace("/login");
  }
}
watch(
  () => route.path,
  () => {
    menuOpen.value = false;
  },
);
void load();
</script>
<template>
  <div
    class="app-shell"
    :class="{ 'teacher-shell': role, 'practice-shell': practiceWorkspace }"
    @keydown.esc="closeMenu"
  >
    <header class="topbar">
      <button
        ref="navigationToggle"
        class="mobile-toggle icon-button"
        :aria-label="menuOpen ? '收起导航' : '展开导航'"
        aria-controls="app-sidebar"
        :aria-expanded="menuOpen"
        @click="menuOpen = !menuOpen"
      >
        <AppIcon :name="menuOpen ? 'close' : 'menu'" /></button
      ><RouterLink
        :to="role ? '/teacher/dashboard' : '/student/cases'"
        class="brand"
        ><span class="brand-icon"><AppIcon name="brand" :size="20" /></span
        >康复临床实训平台</RouterLink
      ><span class="role-tag">{{ role ? "教师端" : "学生端" }}</span>
      <div class="topbar-right">
        <NotificationLink :key="auth.user?.username" :teacher="role" />
        <button
          v-if="role"
          class="semester-chip"
          :title="teacher.current?.name || '尚无学期'"
          aria-label="切换当前学期"
          aria-haspopup="dialog"
          :aria-expanded="semesterOpen"
          :disabled="busy"
          @click="semesterOpen = true"
        >
          <AppIcon name="calendar" :size="15" />
          <span class="semester-label">当前学期</span>
          <strong
            >{{ teacher.current?.name || "尚无学期"
            }}{{ teacher.current?.is_archived ? "（归档）" : "" }}</strong
          >
          <AppIcon name="chevronDown" :size="13" />
        </button>
        <div class="user">
          <span class="avatar"><AppIcon name="user" :size="18" /></span>
          <span class="user-meta"
            ><strong>{{
              auth.user?.display_name || auth.user?.username
            }}</strong
            ><small>{{ auth.user?.username }}</small></span
          >
        </div>
        <button class="subtle logout-button" @click="logout">
          <AppIcon name="logout" :size="14" />退出
        </button>
      </div>
    </header>
    <button
      v-if="menuOpen"
      class="nav-backdrop"
      aria-label="关闭导航"
      @click="closeMenu"
    />
    <aside id="app-sidebar" class="sidebar" :class="{ open: menuOpen }">
      <nav aria-label="主导航">
        <template v-for="[label, path] in links" :key="label"
          ><span v-if="!path" class="nav-group">{{ label }}</span
          ><RouterLink
            v-else
            :to="`/${role ? 'teacher' : 'student'}/${path}`"
            :class="{
              'router-link-active':
                (practiceWorkspace && path === 'cases') ||
                (path === 'journeys' &&
                  route.path.startsWith(
                    `/${role ? 'teacher' : 'student'}/journeys`,
                  )),
            }"
            ><AppIcon :name="navIcons[path!] || 'cases'" />{{
              label
            }}</RouterLink
          ></template
        >
      </nav>
      <nav v-if="role" class="sidebar-bottom" aria-label="数据归档">
        <span class="nav-group">数据归档</span>
        <RouterLink to="/teacher/history"
          ><AppIcon name="history" />历史归档</RouterLink
        >
      </nav>
    </aside>
    <main
      class="workspace"
      :class="{ 'conversation-workspace': conversationWorkspace }"
    >
      <div v-if="busy" class="loading" role="status">正在读取数据…</div>
      <div v-else-if="error" class="panel error-state" role="alert">
        <h2>数据暂时无法读取</h2>
        <p>{{ error }}</p>
        <button @click="load">重新加载</button>
      </div>
      <RouterView
        v-else
        :key="route.fullPath + (role ? teacher.semester : '')"
      />
    </main>
    <SemesterSwitcher
      v-if="role && semesterOpen"
      @close="semesterOpen = false"
    />
  </div>
</template>
