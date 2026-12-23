<script setup lang="ts">
import JourneyAssignment from "../../components/JourneyAssignment.vue";
import AppSelect from "../../components/AppSelect.vue";
import { computed, ref } from "vue";
import { useRoute } from "vue-router";
import { useTeacher } from "../../core/data";
import { modules, type Submission, type Module } from "../../core/types";
import { studentResults, scoreBands } from "../../core/learning";
import { finalScore, attempts, ordered } from "../../core/analytics";
import { score, mean, date, csv } from "../../core/format";
import { useTable } from "../../core/table";
import PageHead from "../../components/PageHead.vue";
import Metric from "../../components/Metric.vue";
import Empty from "../../components/Empty.vue";
import Modal from "../../components/Modal.vue";
import Pager from "../../components/Pager.vue";
import SubmissionDetail from "../../components/SubmissionDetail.vue";
const route = useRoute(),
  store = useTeacher(),
  search = ref(""),
  state = ref(""),
  sort = ref("sid"),
  selected = ref<Submission | null>(null),
  unsubmitted = ref("");
const assignment = computed(() =>
  store.data.assignments.find((a) => a.id === route.params.id),
);
const exam = computed(() => Boolean(assignment.value?.exam_minutes));
const stages = computed(() =>
  exam.value ? modules.filter((stage) => stage.id === "inquiry") : modules,
);
const classroom = computed(() =>
  store.data.classes.find((c) => c.id === route.params.classID),
);
const classes = computed(() =>
  store.data.classes.filter((c) => assignment.value?.class_ids?.includes(c.id)),
);
const students = computed(() =>
  store.data.students.filter(
    (s) =>
      classes.value.some((c) => c.id === s.class_id) &&
      (!route.params.classID || s.class_id === route.params.classID),
  ),
);
const records = computed(() =>
  store.data.submissions.filter(
    (s) => s.assignment_id === assignment.value?.id,
  ),
);
const results = computed(() =>
  studentResults(students.value, records.value, store.data.grading).map(
    (result) => {
      if (!exam.value) return result;
      const attempt = result.records.find(
        (record) => record.module === "inquiry",
      );
      const grade = attempt ? finalScore(attempt) : null;
      return { ...result, completed: Number(grade !== null), total: grade };
    },
  ),
);
const complete = computed(
  () => results.value.filter((r) => r.completed === stages.value.length).length,
);
const distribution = computed(() =>
  scoreBands(
    results.value.map((r) => r.total),
    Number(store.data.grading.passLine ?? 60),
    Number(store.data.grading.excellentLine ?? 85),
  ),
);
const rows = computed(() =>
  results.value
    .filter(
      (r) =>
        (r.student.sid.includes(search.value) ||
          r.student.name.includes(search.value)) &&
        (!state.value ||
          (state.value === "complete"
            ? r.completed === stages.value.length
            : state.value === "none"
              ? r.completed === 0
              : r.completed < stages.value.length)),
    )
    .sort((a, b) =>
      sort.value === "score"
        ? (b.total ?? -1) - (a.total ?? -1)
        : sort.value === "progress"
          ? b.completed - a.completed
          : a.student.sid.localeCompare(b.student.sid),
    )
    .map((r) => ({ ...r, id: r.student.id })),
);
const { page, size, visible } = useTable(rows);
const attempt = computed(() => attempts(store.data.submissions));
function classResults(id: string) {
  return results.value.filter((r) => r.student.class_id === id);
}
function show(student: string, module: Module) {
  selected.value =
    ordered(
      records.value.filter(
        (s) => s.student_id === student && s.module === module,
      ),
    ).at(-1) || null;
  if (!selected.value)
    unsubmitted.value = `${students.value.find((s) => s.id === student)?.name} 尚未提交${modules.find((m) => m.id === module)?.name}。`;
}
function exportRows(unfinished = false) {
  csv(
    `${assignment.value?.title || "作业"}${unfinished ? "未完成名单" : "成绩"}.csv`,
    [
      [
        "学号",
        "姓名",
        "班级",
        ...stages.value.map((m) => m.name),
        "完成环节",
        "总评",
      ],
      ...rows.value
        .filter((r) => !unfinished || r.completed < stages.value.length)
        .map((r) => [
          r.student.sid,
          r.student.name,
          store.data.classes.find((c) => c.id === r.student.class_id)?.name,
          ...stages.value.map((m) => score(r.scores[m.id])),
          r.completed,
          score(r.total),
        ]),
    ],
  );
}
</script>
<template>
  <JourneyAssignment
    v-if="assignment?.journey_version_id"
    :assignment="assignment"
  />
  <template v-else>
    <RouterLink
      class="button-link"
      :to="
        classroom
          ? `/teacher/assignments/${assignment?.id}`
          : '/teacher/assignments'
      "
      >‹ {{ classroom ? "返回作业详情" : "返回作业列表" }}</RouterLink
    ><PageHead
      :title="`${assignment?.title || '作业不存在'}${classroom ? ' · ' + classroom.name : ''}`"
      :description="`${exam ? '问诊考站 · 每人 ' + assignment?.exam_minutes + ' 分钟 · ' : ''}截止：${assignment?.deadline ? date(assignment.deadline) : '未设置'} · ${assignment?.status === 'ongoing' ? '进行中' : '已结束'}`"
      ><button @click="exportRows()">导出成绩</button
      ><button @click="exportRows(true)">导出未完成名单</button
      ><RouterLink
        class="button-link"
        :to="{
          path: '/teacher/analysis',
          query: { assignment: assignment?.id },
        }"
        >学情分析</RouterLink
      ></PageHead
    ><template v-if="assignment"
      ><div class="metrics">
        <Metric label="应交学生" :value="students.length" /><Metric
          :label="exam ? '已评分' : '四环节全部完成'"
          :value="complete"
          tone="green"
        /><Metric
          label="存在未完成"
          :value="students.length - complete"
          tone="orange"
        /><Metric
          label="已完成学生平均总评"
          :value="score(mean(results.map((r) => r.total)))"
        />
      </div>
      <section class="panel">
        <h2>各环节完成率</h2>
        <div v-for="m in stages" :key="m.id" class="bar-row">
          <span>{{ m.name }}</span>
          <div class="bar">
            <i
              :style="{
                width: students.length
                  ? (results.filter((r) => r.scores[m.id] !== null).length /
                      students.length) *
                      100 +
                    '%'
                  : '0%',
              }"
            />
          </div>
          <strong
            >{{ results.filter((r) => r.scores[m.id] !== null).length }} /
            {{ students.length }}</strong
          >
        </div>
      </section>
      <section v-if="!classroom" class="panel table-panel">
        <h2>班级对比</h2>
        <div class="table-scroll">
          <table>
            <thead>
              <tr>
                <th>班级</th>
                <th>人数</th>
                <th>全部完成</th>
                <th v-for="m in stages" :key="m.id">{{ m.name }}平均分</th>
                <th>操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="c in classes" :key="c.id">
                <td>{{ c.name }}</td>
                <td>{{ classResults(c.id).length }}</td>
                <td>
                  {{
                    classResults(c.id).filter(
                      (r) => r.completed === stages.length,
                    ).length
                  }}
                </td>
                <td v-for="m in stages" :key="m.id">
                  {{
                    score(mean(classResults(c.id).map((r) => r.scores[m.id])))
                  }}
                </td>
                <td>
                  <RouterLink
                    :to="`/teacher/assignments/${assignment.id}/classes/${c.id}`"
                    >查看学生</RouterLink
                  >
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
      <section class="panel">
        <h2>成绩分布</h2>
        <div class="actions">
          <span
            v-for="b in distribution"
            :key="b.name"
            class="badge"
            :style="{ color: b.color }"
            >{{ b.name }} · {{ b.count }} 人</span
          >
        </div>
        <p class="muted">
          {{
            exam
              ? "考站总评采用本次问诊成绩。"
              : "总评仅统计四环节全部完成的学生。"
          }}
        </p>
      </section>
      <div class="toolbar">
        <input
          v-model="search"
          placeholder="搜索学号或姓名"
          aria-label="搜索学生"
        /><AppSelect
          v-model="state"
          label="完成情况"
          :options="[
            { label: '全部状态', value: '' },
            { label: '全部完成', value: 'complete' },
            { label: '尚未完成', value: 'pending' },
            { label: '完全未交', value: 'none' },
          ]"
        /><AppSelect
          v-model="sort"
          label="排序"
          :options="[
            { label: '按学号', value: 'sid' },
            { label: '按完成度', value: 'progress' },
            { label: '按总评', value: 'score' },
          ]"
        /><button
          @click="
            search = '';
            state = '';
            sort = 'sid';
          "
        >
          重置条件
        </button>
      </div>
      <section class="panel table-panel">
        <div class="table-scroll">
          <table>
            <thead>
              <tr>
                <th>学号</th>
                <th>姓名</th>
                <th v-for="m in stages" :key="m.id">{{ m.name }}</th>
                <th>完成度</th>
                <th>总评</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="r in visible" :key="r.id">
                <td>{{ r.student.sid }}</td>
                <td>
                  <RouterLink
                    :to="{
                      path: '/teacher/ability',
                      query: { student: r.id, class: r.student.class_id },
                    }"
                    >{{ r.student.name }}</RouterLink
                  >
                </td>
                <td v-for="m in stages" :key="m.id">
                  <button class="text-button" @click="show(r.id, m.id)">
                    {{
                      r.scores[m.id] === null ? "未交" : score(r.scores[m.id])
                    }}
                  </button>
                </td>
                <td>{{ r.completed }}/{{ stages.length }}</td>
                <td>{{ score(r.total) }}</td>
              </tr>
            </tbody>
          </table>
        </div>
        <Empty v-if="!rows.length" title="暂无符合条件的学生" /><Pager
          v-model:page="page"
          v-model:size="size"
          :total="rows.length"
        /></section></template
    ><Modal v-if="selected" title="学生作答详情" wide @close="selected = null"
      ><SubmissionDetail
        :key="selected.id"
        :record="selected"
        :teacher="
          !store.data.semesters.find((s) => s.id === assignment?.semester_id)
            ?.is_archived
        "
        :student-name="
          store.data.students.find((s) => s.id === selected?.student_id)?.name
        "
        :case-title="
          store.data.cases.find((c) => c.id === selected?.case_id)?.title
        "
        :attempt="attempt[selected.id]"
        @saved="
          store.load(true).then(() => {
            selected =
              store.data.submissions.find((s) => s.id === selected?.id) || null;
          })
        " /></Modal
    ><Modal v-if="unsubmitted" title="提交情况" @close="unsubmitted = ''"
      ><p>{{ unsubmitted }}</p></Modal
    >
  </template>
</template>
