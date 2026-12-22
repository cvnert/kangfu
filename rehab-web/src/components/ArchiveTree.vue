<script setup lang="ts">
import { computed, ref } from "vue";
import { useTeacher } from "../core/data";
import { modules, type Submission } from "../core/types";
import { studentResults } from "../core/learning";
import { finalScore, ordered, attempts } from "../core/analytics";
import { score, date, csv } from "../core/format";
import Modal from "./Modal.vue";
import SubmissionDetail from "./SubmissionDetail.vue";
const store = useTeacher(),
  search = ref(""),
  expanded = ref(false),
  selected = ref<Submission | null>(null);
const semesters = computed(() =>
  store.data.semesters.filter((s) => s.is_archived),
);
const students = computed(() =>
  store.data.students.filter(
    (s) =>
      !search.value ||
      s.name.includes(search.value) ||
      s.sid.includes(search.value),
  ),
);
const results = computed(() =>
  studentResults(students.value, store.data.submissions, store.data.grading),
);
const attempt = computed(() => attempts(store.data.submissions));
function show(student: string, module: string) {
  selected.value =
    ordered(
      store.data.submissions.filter(
        (r) => r.student_id === student && r.module === module,
      ),
    ).at(-1) || null;
}
function exportAll(semester = "", classID = "") {
  const ids = students.value
    .filter(
      (s) =>
        (!semester || s.semester_id === semester) &&
        (!classID || s.class_id === classID) &&
        semesters.value.some((term) => term.id === s.semester_id),
    )
    .map((s) => s.id);
  csv("历史归档.csv", [
    [
      "学期",
      "班级",
      "学号",
      "姓名",
      "病例",
      "环节",
      "提交时间",
      "最终分",
      "作答内容",
    ],
    ...store.data.submissions
      .filter((r) => ids.includes(r.student_id))
      .map((r) => {
        const s = store.data.students.find((s) => s.id === r.student_id);
        return [
          store.data.semesters.find((x) => x.id === s?.semester_id)?.name,
          store.data.classes.find((c) => c.id === s?.class_id)?.name,
          s?.sid,
          s?.name,
          store.data.cases.find((c) => c.id === r.case_id)?.title,
          modules.find((m) => m.id === r.module)?.name,
          date(r.submitted_at),
          finalScore(r),
          JSON.stringify(r.payload),
        ];
      }),
  ]);
}
</script>
<template>
  <section class="panel">
    <div class="panel-title">
      <h2>历史学期 · 班级 · 学生</h2>
      <button @click="exportAll()">导出全部历史记录</button>
    </div>
    <div class="toolbar">
      <input
        v-model="search"
        placeholder="搜索学号或姓名"
        aria-label="搜索历史学生"
      /><button @click="expanded = !expanded">
        {{ expanded ? "全部收起" : "全部展开" }}
      </button>
    </div>
    <details
      v-for="s in semesters"
      :key="s.id"
      :open="expanded"
      class="evidence"
    >
      <summary>
        <strong>{{ s.name }}</strong> · 已归档
      </summary>
      <button class="text-button" @click="exportAll(s.id)">导出本学期</button>
      <details
        v-for="c in store.data.classes.filter((c) => c.semester_id === s.id)"
        :key="c.id"
        :open="expanded"
        class="evidence"
      >
        <summary>
          {{ c.name }} ·
          {{ students.filter((x) => x.class_id === c.id).length }} 人
        </summary>
        <div class="actions">
          <RouterLink :to="`/teacher/classes/${c.id}`">查看名单</RouterLink
          ><button class="text-button" @click="exportAll(s.id, c.id)">
            导出本班
          </button>
        </div>
        <div class="table-scroll">
          <table>
            <thead>
              <tr>
                <th>学号</th>
                <th>姓名</th>
                <th v-for="m in modules" :key="m.id">{{ m.name }}</th>
                <th>总评</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="r in results.filter((r) => r.student.class_id === c.id)"
                :key="r.student.id"
              >
                <td>{{ r.student.sid }}</td>
                <td>{{ r.student.name }}</td>
                <td v-for="m in modules" :key="m.id">
                  <button
                    :disabled="r.scores[m.id] === null"
                    class="text-button"
                    @click="show(r.student.id, m.id)"
                  >
                    {{ score(r.scores[m.id]) }}
                  </button>
                </td>
                <td>{{ score(r.total) }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </details>
    </details>
    <p v-if="!semesters.length" class="notice">
      暂无已归档学期，当前学期的数据仍在各业务页面展示。
    </p>
  </section>
  <Modal v-if="selected" title="归档作答（只读）" wide @close="selected = null"
    ><SubmissionDetail
      :key="selected.id"
      :record="selected"
      :attempt="attempt[selected.id]"
      :student-name="
        store.data.students.find((s) => s.id === selected?.student_id)?.name
      "
      :case-title="
        store.data.cases.find((c) => c.id === selected?.case_id)?.title
      "
  /></Modal>
</template>
