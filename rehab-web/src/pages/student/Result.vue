<script setup lang="ts">
import { api, errorText } from "../../core/api";
import { computed, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useStudent } from "../../core/data";
import { useAuth } from "../../core/auth";
import { modules } from "../../core/types";
import { attempts } from "../../core/analytics";
import PageHead from "../../components/PageHead.vue";
import SubmissionDetail from "../../components/SubmissionDetail.vue";
import Empty from "../../components/Empty.vue";
const router = useRouter();
const route = useRoute(),
  store = useStudent(),
  auth = useAuth();
const record = computed(() =>
  store.submissions.find((s) => s.id === route.params.id),
);
const exam = computed(
  () =>
    store.assignments.find(
      (assignment) => assignment.id === record.value?.assignment_id,
    )?.exam_minutes,
);
const next = computed(() => {
  const i = modules.findIndex((m) => m.id === record.value?.module);
  return modules[i + 1];
});
const running = ref(false),
  error = ref("");
const original = computed(() =>
  store.submissions.find((s) => s.id === record.value?.payload?.origin),
);
const comparison = computed(() =>
  [original.value, record.value].map((r, i) => {
    const turn = r?.payload.timeline?.find(
      (t) => t.turn === record.value?.payload.originTurn,
    );
    return {
      label: i ? "这次重练" : "原始问诊",
      turn,
      student: turn ? r?.payload.messages?.[turn.questionIndex]?.text : "",
      reply: turn ? r?.payload.messages?.[turn.replyIndex]?.text : "",
    };
  }),
);
async function rehearse(turn: { turn: number }) {
  const r = record.value;
  if (!r || exam.value || running.value) return;
  running.value = true;
  error.value = "";
  try {
    const result = await api<{ id: string }>(
      "/v1/student/inquiry/rehearse",
      "POST",
      { submission: r.id, turn: turn.turn },
    );
    await router.push({
      path: "/student/practice/" + r.case_id + "/inquiry",
      query: { rehearse: result.id },
    });
  } catch (e) {
    error.value = errorText(e);
  } finally {
    running.value = false;
  }
}
async function retry() {
  const r = record.value;
  if (!r || !confirm("重新练习本环节？已提交的成绩会保留。")) return;
  const module = r.module === "education" ? "education.v3" : r.module;
  sessionStorage.removeItem(
    `kangfu.draft.${auth.user?.username}.${module}.${r.case_id}.${r.assignment_id || "self"}`,
  );
  await router.push({
    path: `/student/practice/${r.case_id}/${r.module}`,
    query: r.assignment_id ? { assignment: r.assignment_id } : {},
  });
}
</script>
<template>
  <PageHead
    title="实训评估报告"
    description="回顾作答与评分依据，带着具体改进方向开始下一次练习。"
    ><RouterLink class="button-link" to="/student/records"
      >查看全部学习记录</RouterLink
    ></PageHead
  >
  <section v-if="record" class="panel" style="max-width: 1000px; margin: auto">
    <p v-if="original" class="notice">
      从第 {{ record.payload.originTurn }} 轮重练 ·
      <RouterLink :to="'/student/records/' + original.id"
        >查看原记录</RouterLink
      >
    </p>
    <section class="form-grid" v-if="original">
      <article class="evidence" v-for="entry in comparison" :key="entry.label">
        <h3>{{ entry.label }} · {{ entry.turn?.mood || "暂无本轮回复" }}</h3>
        <p>{{ entry.student }}</p>
        <p>{{ entry.reply }}</p>
        <p v-if="entry.turn" class="muted">
          信任度 {{ entry.turn.trust }} · 配合度 {{ entry.turn.cooperation }}
        </p>
      </article>
    </section>
    <p class="error" v-if="error" role="alert">{{ error }}</p>
    <SubmissionDetail
      student-view
      :allow-rehearse="!exam && !running"
      @rehearse="rehearse"
      :record="record"
      :student-name="auth.user?.display_name || auth.user?.username"
      :case-title="store.cases.find((c) => c.id === record?.case_id)?.title"
      :attempt="attempts(store.submissions)[record.id]"
    />
    <div class="form-footer">
      <RouterLink
        v-if="exam"
        class="button-link"
        :to="{ path: '/student/cases', query: { tab: 'assignments' } }"
        >返回作业列表</RouterLink
      >
      <template v-else>
        <button @click="retry">重新练习本环节</button>
        <RouterLink
          class="button-link"
          :to="{
            path: `/student/practice/${record.case_id}/${record.module}`,
            query: record.assignment_id
              ? { assignment: record.assignment_id }
              : {},
          }"
          >返回实训</RouterLink
        ><RouterLink
          v-if="next"
          class="button-link primary"
          :to="{
            path: `/student/practice/${record.case_id}/${next.id}`,
            query: record.assignment_id
              ? { assignment: record.assignment_id }
              : {},
          }"
          >继续{{ next.name }} →</RouterLink
        >
      </template>
    </div>
  </section>
  <section v-else class="panel">
    <Empty
      title="没有找到该提交"
      description="只能查看当前登录账号的学习记录。"
    />
  </section>
</template>
