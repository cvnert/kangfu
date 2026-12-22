<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { api, errorText } from "../core/api";
import { date } from "../core/format";
import { useRevisions, revisionState, revisionTarget } from "../core/revisions";
import { useStudent, useTeacher } from "../core/data";
import type { Submission } from "../core/types";
const props = defineProps<{ record: Submission; teacher?: boolean }>();
const revisions = useRevisions(),
  student = useStudent(),
  teacherStore = useTeacher();
const error = ref(""),
  busy = ref(false),
  open = ref(false),
  reason = ref(""),
  deadline = ref("");
const row = computed(() =>
  revisions.rows.find((r) => r.original_id === props.record.id),
);
const parent = computed(() =>
  revisions.rows.find((r) => r.completed_id === props.record.id),
);
const exam = computed(() =>
  (props.teacher ? teacherStore.data.assignments : student.assignments).some(
    (a) => a.id === props.record.assignment_id && !!a.exam_minutes,
  ),
);
function localDate(value: string) {
  const d = new Date(value);
  d.setMinutes(d.getMinutes() - d.getTimezoneOffset());
  return d.toISOString().slice(0, 16);
}
watch(
  () => props.record.id,
  async () => {
    open.value = false;
    error.value = "";
    try {
      await revisions.load();
      reason.value = row.value?.reason || "";
      deadline.value = localDate(
        row.value?.deadline ||
          new Date(Date.now() + 7 * 86400000).toISOString(),
      );
    } catch (e) {
      error.value = errorText(e);
    }
  },
  { immediate: true },
);
async function save() {
  if (busy.value) return;
  busy.value = true;
  error.value = "";
  try {
    await api(`/v1/teacher/submissions/${props.record.id}/revision`, "POST", {
      reason: reason.value,
      deadline: new Date(deadline.value).toISOString(),
    });
    await revisions.load();
    open.value = false;
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <section
    v-if="teacher || row || parent || error"
    class="panel section-gap form-stack"
  >
    <h3>作答修改</h3>
    <template v-if="row">
      <p>
        <strong>{{ revisionState(row) }}</strong> · 重交截止
        {{ date(row.deadline) }}
      </p>
      <p class="text-pre">{{ row.reason }}</p>
      <RouterLink
        v-if="!teacher && revisionState(row) === '待修改'"
        class="button-link primary"
        :to="revisionTarget(row)"
        >按要求修改 / 重练</RouterLink
      >
    </template>
    <RouterLink
      v-if="row || parent"
      :to="{
        path: teacher ? '/teacher/revisions' : '/student/revisions',
        query: { revision: (row || parent)!.id },
      }"
      >查看修改任务与前后对照</RouterLink
    >
    <p v-if="teacher && exam" class="muted">
      限时考站保留原考试记录，可另行布置练习。
    </p>
    <button
      v-else-if="teacher && !row?.completed_id"
      type="button"
      @click="open = !open"
    >
      {{ open ? "收起" : row ? "修改要求 / 延长期限" : "退回修改" }}
    </button>
    <form
      v-if="open && teacher && !exam"
      class="form-stack"
      @submit.prevent="save"
    >
      <label
        >修改要求<textarea
          v-model.trim="reason"
          required
          maxlength="2000"
          :disabled="busy"
        />
      </label>
      <label
        >重交截止时间<input
          v-model="deadline"
          type="datetime-local"
          required
          :disabled="busy"
      /></label>
      <p class="muted">
        原作答和原成绩保留。评定、治疗可在原方案上修改，问诊、宣教需要重新完成对话。重交期限单独生效。
      </p>
      <button class="primary" :disabled="busy">
        {{ busy ? "保存中…" : "保存并通知学生" }}
      </button>
    </form>
    <p v-if="error" class="error" role="alert">{{ error }}</p>
  </section>
</template>
