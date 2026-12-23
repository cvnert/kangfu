<script setup lang="ts">
import { computed, ref } from "vue";
import { useAuth } from "../core/auth";
import { useTeacher, useStudent } from "../core/data";
import { isTeacher } from "../core/permissions";
import { journeyStages } from "../core/journey";
import { errorText } from "../core/api";
import PageHead from "../components/PageHead.vue";
const auth = useAuth(),
  teacher = useTeacher(),
  student = useStudent(),
  search = ref(""),
  error = ref(""),
  busy = ref(false);
const teaching = computed(() => isTeacher(auth.user?.role || ""));
const assignments = computed(() =>
  (teaching.value
    ? teacher.data.assignments.filter((a) => a.semester_id === teacher.semester)
    : student.assignments
  ).filter((a) => a.journey_version_id && a.title.includes(search.value)),
);
const cases = computed(() =>
  teacher.data.cases.filter(
    (c) =>
      c.title.includes(search.value) &&
      (auth.user?.role === "admin" ||
        c.created_by === (auth.user?.sub || auth.user?.id)),
  ),
);
async function refresh() {
  busy.value = true;
  error.value = "";
  try {
    await (teaching.value ? teacher.load(true) : student.load(true));
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <PageHead
    title="康复全周期实训"
    description="围绕同一患者完成问诊、初评和复评，保留沟通、观察和决策依据。"
    ><button :disabled="busy" @click="refresh">刷新列表</button
    ><RouterLink
      v-if="teaching"
      class="button-link primary"
      to="/teacher/cases/new"
      >新建病例</RouterLink
    ></PageHead
  >
  <p class="notice">当前开放三阶段训练。出院宣教和居家随访将在后续版本接入。</p>
  <p v-if="error" class="error" role="alert">{{ error }}</p>
  <input
    v-model="search"
    type="search"
    aria-label="搜索全周期实训"
    placeholder="搜索病例或训练名称"
  />
  <section class="panel">
    <h2>{{ teaching ? "已下发的训练" : "我的训练" }}</h2>
    <p v-if="!assignments.length" class="muted">
      {{
        teaching
          ? "审核发布病例的阶段资料后，可选择班级布置训练。"
          : "教师尚未向你下发连续实训任务。"
      }}
    </p>
    <article v-for="a in assignments" :key="a.id" class="journey-row">
      <div>
        <h3>{{ a.title }}</h3>
        <p>
          {{ a.status === "ongoing" ? "进行中" : "已结束" }} ·
          {{
            a.deadline
              ? `截止 ${new Date(a.deadline).toLocaleString()}`
              : "不限时"
          }}<template v-if="!teaching">
            · {{ journeyStages[a.journey_stage || "not_started"] }}</template
          >
        </p>
      </div>
      <RouterLink
        class="button-link"
        :to="
          teaching
            ? `/teacher/assignments/${a.id}`
            : `/student/journeys/${a.id}`
        "
        >{{ teaching ? "查看学生进度" : "进入训练 / 查看记录" }}</RouterLink
      >
    </article>
  </section>
  <section v-if="teaching" class="panel">
    <h2>准备训练病例</h2>
    <p class="muted">
      选取自己创建的病例，配置各阶段资料并审核发布。管理员可管理全部病例。
    </p>
    <p v-if="!cases.length">暂无匹配的病例，请先创建病例。</p>
    <article v-for="c in cases" :key="c.id" class="journey-row">
      <div>
        <h3>{{ c.title }}</h3>
        <p>
          {{ c.status === "published" ? "基础病例已发布" : "基础病例为草稿" }}
        </p>
      </div>
      <RouterLink class="button-link" :to="`/teacher/journeys/cases/${c.id}`"
        >配置阶段资料</RouterLink
      >
    </article>
  </section>
</template>
<style scoped>
.journey-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  padding: 16px 0;
  border-top: 1px solid var(--line);
}
.journey-row h3 {
  margin: 0;
}
.journey-row p {
  color: var(--muted);
  margin: 8px 0;
}
.journey-row .button-link {
  flex-shrink: 0;
}
@media (max-width: 600px) {
  .journey-row {
    align-items: start;
    flex-direction: column;
  }
}
</style>
