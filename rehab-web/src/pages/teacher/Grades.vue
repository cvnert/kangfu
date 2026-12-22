<script setup lang="ts">
import AppSelect from "../../components/AppSelect.vue";
import { computed, ref } from "vue";
import { useRoute } from "vue-router";
import { useTeacher } from "../../core/data";
import { modules, type Submission } from "../../core/types";
import { finalScore, attempts } from "../../core/analytics";
import { mean, score, date, duration, csv } from "../../core/format";
import PageHead from "../../components/PageHead.vue";
import Metric from "../../components/Metric.vue";
import Modal from "../../components/Modal.vue";
import SubmissionDetail from "../../components/SubmissionDetail.vue";
import GradingRules from "../../components/GradingRules.vue";
import SubmissionRecords from "../../components/SubmissionRecords.vue";
import CompletionTable from "../../components/CompletionTable.vue";
const store = useTeacher(),
  route = useRoute(),
  tab = ref(
    ["records", "progress", "summary", "rules"].includes(
      String(route.query.tab),
    )
      ? String(route.query.tab)
      : "records",
  ),
  classID = ref(""),
  assignment = ref(String(route.query.assignment || "")),
  module = ref(""),
  search = ref(""),
  caseID = ref(""),
  band = ref(""),
  sort = ref("time"),
  selected = ref<Submission | null>(null);
const students = computed(() =>
  store.students.filter(
    (s) =>
      (!classID.value || s.class_id === classID.value) &&
      (!search.value ||
        s.sid.includes(search.value) ||
        s.name.includes(search.value)) &&
      (!assignment.value ||
        store.data.assignments
          .find((a) => a.id === assignment.value)
          ?.class_ids?.includes(s.class_id)),
  ),
);
const scope = computed(() =>
  store.data.submissions.filter(
    (s) =>
      students.value.some((x) => x.id === s.student_id) &&
      (!assignment.value || s.assignment_id === assignment.value) &&
      (!caseID.value || s.case_id === caseID.value),
  ),
);
const records = computed(() =>
  scope.value
    .filter(
      (s) =>
        (!module.value || s.module === module.value) &&
        (!band.value ||
          (band.value === "excellent"
            ? (finalScore(s) ?? -1) >= 85
            : band.value === "pass"
              ? (finalScore(s) ?? -1) >= 60 && (finalScore(s) ?? -1) < 85
              : (finalScore(s) ?? 100) < 60)),
    )
    .sort((a, b) =>
      sort.value === "score"
        ? (finalScore(b) ?? -1) - (finalScore(a) ?? -1)
        : sort.value === "duration"
          ? a.elapsed_seconds - b.elapsed_seconds
          : b.submitted_at.localeCompare(a.submitted_at),
    ),
);
const attempt = computed(() => attempts(store.data.submissions));
async function refresh() {
  const id = selected.value?.id;
  await store.load(true);
  selected.value = store.data.submissions.find((s) => s.id === id) || null;
}
function reset() {
  search.value = "";
  classID.value = "";
  assignment.value = "";
  module.value = "";
  caseID.value = "";
  band.value = "";
  sort.value = "time";
}
function exportRows() {
  csv("提交记录明细.csv", [
    [
      "学号",
      "姓名",
      "班级",
      "病例",
      "环节",
      "次数",
      "提交时间",
      "用时秒",
      "AI分",
      "教师分",
      "最终分",
    ],
    ...records.value.map((s) => [
      store.data.students.find((x) => x.id === s.student_id)?.sid,
      store.data.students.find((x) => x.id === s.student_id)?.name,
      store.data.classes.find(
        (c) =>
          c.id ===
          store.data.students.find((x) => x.id === s.student_id)?.class_id,
      )?.name,
      store.data.cases.find((c) => c.id === s.case_id)?.title,
      modules.find((m) => m.id === s.module)?.name,
      attempt.value[s.id],
      date(s.submitted_at),
      s.elapsed_seconds,
      s.ai_score,
      s.teacher_score,
      finalScore(s),
    ]),
  ]);
}
</script>
<template>
  <PageHead
    title="成绩端"
    description="查看学生提交，逐条批阅作答，按规则折算总评。"
    ><button @click="exportRows">导出提交明细</button></PageHead
  >
  <div class="tabs">
    <button
      v-for="[id, label] in [
        ['records', '提交记录（批阅）'],
        ['progress', '完成进度'],
        ['summary', '成绩总表'],
        ['rules', '评分规则与维度'],
      ]"
      :key="id"
      :class="{ active: tab === id }"
      @click="tab = id!"
    >
      {{ label }}
    </button>
  </div>
  <GradingRules v-if="tab === 'rules'" /><template v-else
    ><div class="metrics" v-if="tab === 'records'">
      <Metric label="提交记录" :value="records.length" /><Metric
        label="涉及学生"
        :value="new Set(records.map((s) => s.student_id)).size"
      /><Metric
        label="平均分"
        :value="score(mean(records.map(finalScore)))"
      /><Metric
        label="平均用时"
        :value="duration(mean(records.map((s) => s.elapsed_seconds)) || 0)"
      /><Metric
        label="用时偏短（小于4分钟）"
        :value="records.filter((s) => s.elapsed_seconds < 240).length"
        tone="orange"
      /><Metric
        label="教师已调分"
        :value="records.filter((s) => s.teacher_score !== null).length"
      />
    </div>
    <div class="toolbar">
      <input
        v-model="search"
        placeholder="搜索学号、姓名"
        aria-label="搜索学生"
      /><AppSelect
        v-model="assignment"
        label="作业"
        :options="[
          { label: '全部作业 / 自主实训', value: '' },
          ...store.data.assignments
            .filter((a) => a.semester_id === store.semester)
            .map((a) => ({ label: String(a.title), value: a.id })),
        ]"
      /><AppSelect
        v-model="classID"
        label="班级"
        :options="[
          { label: '全部班级', value: '' },
          ...store.classes.map((c) => ({ label: String(c.name), value: c.id })),
        ]"
      /><AppSelect
        v-model="caseID"
        label="病例"
        :options="[
          { label: '全部病例', value: '' },
          ...store.data.cases.map((c) => ({
            label: String(c.title),
            value: c.id,
          })),
        ]"
      /><template v-if="tab === 'records'"
        ><AppSelect
          v-model="module"
          label="实训环节"
          :options="[
            { label: '全部环节', value: '' },
            ...modules.map((m) => ({ label: String(m.name), value: m.id })),
          ]" /><AppSelect
          v-model="band"
          label="分数范围"
          :options="[
            { label: '全部分数', value: '' },
            { label: '85 分及以上', value: 'excellent' },
            { label: '60～84 分', value: 'pass' },
            { label: '低于 60 分', value: 'low' },
          ]" /><AppSelect
          v-model="sort"
          label="提交记录排序"
          :options="[
            { label: '按提交时间', value: 'time' },
            { label: '按分数', value: 'score' },
            { label: '按用时', value: 'duration' },
          ]" /></template
      ><button @click="reset">重置条件</button>
    </div>
    <SubmissionRecords
      v-if="tab === 'records'"
      :records="records"
      @select="selected = $event" /><CompletionTable
      v-else
      :students="students"
      :records="scope"
      :summary="tab === 'summary'"
      @select="selected = $event" /></template
  ><Modal
    v-if="selected"
    title="学生作答与评分详情"
    wide
    @close="selected = null"
    ><SubmissionDetail
      :key="selected.id"
      :record="selected"
      :teacher="
        !store.data.semesters.find(
          (s) =>
            s.id ===
            store.data.students.find((x) => x.id === selected?.student_id)
              ?.semester_id,
        )?.is_archived
      "
      :student-name="
        store.data.students.find((s) => s.id === selected?.student_id)?.name
      "
      :case-title="
        store.data.cases.find((c) => c.id === selected?.case_id)?.title
      "
      :attempt="attempt[selected.id]"
      @saved="refresh"
  /></Modal>
</template>
