<script setup lang="ts">
import { computed, ref, onMounted } from "vue";
import { useRoute } from "vue-router";
import { useAuth } from "../core/auth";
import { isTeacher } from "../core/permissions";
import { useTeacher, useStudent } from "../core/data";
import { useRevisions, revisionState, revisionTarget } from "../core/revisions";
import { date, score } from "../core/format";
import { finalScore } from "../core/analytics";
import { modules } from "../core/types";
import { errorText } from "../core/api";
import PageHead from "../components/PageHead.vue";
import SubmissionDetail from "../components/SubmissionDetail.vue";
import Empty from "../components/Empty.vue";
const auth = useAuth(),
  teacher = useTeacher(),
  student = useStudent(),
  store = useRevisions(),
  route = useRoute();
const staff = computed(() => isTeacher(auth.user?.role || ""));
const records = computed(() =>
  staff.value ? teacher.data.submissions : student.submissions,
);
const selected = computed(() =>
  store.rows.find((r) => r.id === route.query.revision),
);
const original = computed(() =>
  records.value.find((s) => s.id === selected.value?.original_id),
);
const revised = computed(() =>
  records.value.find((s) => s.id === selected.value?.completed_id),
);
const busy = ref(false),
  error = ref(""),
  filter = ref("");
const rows = computed(() =>
  store.rows.filter((r) => !filter.value || revisionState(r) === filter.value),
);
async function load() {
  busy.value = true;
  error.value = "";
  try {
    await Promise.all([
      store.load(),
      staff.value ? teacher.load(true) : student.load(true),
    ]);
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
onMounted(load);
</script>
<template>
  <PageHead
    title="作答修改"
    description="查看修改要求、重交期限，以及修改前后的作答和评分。"
    ><button :disabled="busy" @click="load">刷新</button></PageHead
  >
  <p v-if="error" class="error" role="alert">{{ error }}</p>
  <section v-if="selected" class="panel form-stack">
    <h2>
      {{ revisionState(selected) }} ·
      {{ modules.find((m) => m.id === selected!.module)?.name }}
    </h2>
    <p class="text-pre">{{ selected.reason }}</p>
    <p>重交截止 {{ date(selected.deadline) }}</p>
    <RouterLink
      v-if="!staff && revisionState(selected) === '待修改'"
      class="button-link primary"
      :to="revisionTarget(selected)"
      >开始修改 / 重练</RouterLink
    >
    <p v-if="original && revised">
      原成绩 {{ score(finalScore(original)) }} 分 · 重交成绩
      {{ score(finalScore(revised)) }} 分
    </p>
    <div class="revision-comparison">
      <article v-if="original">
        <h3>原作答</h3>
        <SubmissionDetail :record="original" :revision-tools="false" />
      </article>
      <article v-if="revised">
        <h3>重交作答</h3>
        <SubmissionDetail :record="revised" :revision-tools="false" />
      </article>
      <Empty
        v-else
        title="尚未重交"
        description="学生提交修改后，在这里显示新的作答与成绩。"
      />
    </div>
  </section>
  <section class="panel">
    <div class="toolbar">
      <label
        >任务状态
        <select v-model="filter">
          <option value="">全部</option>
          <option>待修改</option>
          <option>已逾期</option>
          <option>已重交</option>
        </select></label
      >
    </div>
    <div v-if="rows.length" class="table-scroll">
      <table>
        <thead>
          <tr>
            <th v-if="staff">学生</th>
            <th>病例 / 环节</th>
            <th>修改要求</th>
            <th>截止时间</th>
            <th>状态</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in rows" :key="r.id">
            <td v-if="staff">
              {{
                teacher.data.students.find((s) => s.id === r.student_id)
                  ?.name || "历史学生"
              }}
            </td>
            <td>
              {{
                (staff ? teacher.data.cases : student.cases).find(
                  (c) => c.id === r.case_id,
                )?.title || "历史病例"
              }}
              <p class="muted">
                {{ modules.find((m) => m.id === r.module)?.name }}
              </p>
            </td>
            <td class="revision-reason">{{ r.reason }}</td>
            <td>{{ date(r.deadline) }}</td>
            <td>{{ revisionState(r) }}</td>
            <td>
              <RouterLink :to="{ query: { revision: r.id } }"
                >查看对照</RouterLink
              ><RouterLink
                v-if="!staff && revisionState(r) === '待修改'"
                class="button-link"
                :to="revisionTarget(r)"
                >修改 / 重练</RouterLink
              >
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <Empty v-else :title="busy ? '正在加载…' : '暂无修改任务'" />
  </section>
</template>
<style scoped>
.revision-comparison {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 24px;
}
.revision-comparison article {
  min-width: 0;
  overflow-wrap: anywhere;
}
.revision-reason {
  max-width: 320px;
  white-space: pre-wrap;
}
@media (max-width: 1000px) {
  .revision-comparison {
    grid-template-columns: 1fr;
  }
}
</style>
