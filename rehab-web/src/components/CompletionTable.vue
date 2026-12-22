<script setup lang="ts">
import AppSelect from "./AppSelect.vue";
import { computed, ref } from "vue";
import { useTeacher } from "../core/data";
import {
  modules,
  type Student,
  type Submission,
  type Module,
} from "../core/types";
import { studentResults, scoreBands } from "../core/learning";
import { ordered } from "../core/analytics";
import { score, csv } from "../core/format";
import { useTable } from "../core/table";
import Metric from "./Metric.vue";
import Pager from "./Pager.vue";
const props = defineProps<{
  students: Student[];
  records: Submission[];
  summary?: boolean;
}>();
const emit = defineEmits<{ select: [record: Submission] }>(),
  store = useTeacher(),
  state = ref(""),
  sort = ref("sid"),
  message = ref("");
const result = computed(() =>
  studentResults(props.students, props.records, store.data.grading),
);
const rows = computed(() =>
  result.value
    .filter(
      (r) =>
        !state.value ||
        (state.value === "done" ? r.completed === 4 : r.completed < 4),
    )
    .sort((a, b) =>
      sort.value === "score"
        ? (b.total ?? -1) - (a.total ?? -1)
        : a.student.sid.localeCompare(b.student.sid),
    )
    .map((r) => ({ ...r, id: r.student.id })),
);
const { page, size, visible } = useTable(rows);
const bands = computed(() =>
  scoreBands(
    result.value.map((r) => r.total),
    Number(store.data.grading.passLine ?? 60),
    Number(store.data.grading.excellentLine ?? 85),
  ),
);
function show(id: string, module: Module) {
  const record = ordered(
    props.records.filter((r) => r.student_id === id && r.module === module),
  ).at(-1);
  if (record) {
    message.value = "";
    emit("select", record);
  } else
    message.value = `${props.students.find((s) => s.id === id)?.name} 尚未提交${modules.find((m) => m.id === module)?.name}。`;
}
function exportRows(unfinished = false) {
  csv(unfinished ? "未完成名单.csv" : "成绩总表.csv", [
    ["学号", "姓名", "班级", ...modules.map((m) => m.name), "完成度", "总评"],
    ...rows.value
      .filter((r) => !unfinished || r.completed < 4)
      .map((r) => [
        r.student.sid,
        r.student.name,
        store.data.classes.find((c) => c.id === r.student.class_id)?.name,
        ...modules.map((m) => score(r.scores[m.id])),
        r.completed + "/4",
        score(r.total),
      ]),
  ]);
}
</script>
<template>
  <div class="metrics">
    <Metric label="应交学生" :value="students.length" /><Metric
      label="四环节全部完成"
      :value="result.filter((r) => r.completed === 4).length"
      tone="green"
    /><Metric
      label="存在未完成"
      :value="result.filter((r) => r.completed < 4).length"
      tone="orange"
    /><Metric
      label="全部完成率"
      :value="`${students.length ? Math.round((result.filter((r) => r.completed === 4).length / students.length) * 100) : 0}%`"
    />
  </div>
  <section class="panel">
    <h2>{{ summary ? "总评分布" : "各环节完成率" }}</h2>
    <div v-if="summary" class="actions">
      <span
        v-for="b in bands"
        :key="b.name"
        class="badge"
        :style="{ color: b.color }"
        >{{ b.name }} · {{ b.count }} 人</span
      >
    </div>
    <template v-else
      ><div v-for="m in modules" :key="m.id" class="bar-row">
        <span>{{ m.name }}</span>
        <div class="bar">
          <i
            :style="{
              width: students.length
                ? (result.filter((r) => r.scores[m.id] !== null).length /
                    students.length) *
                    100 +
                  '%'
                : '0%',
            }"
          />
        </div>
        <strong
          >{{ result.filter((r) => r.scores[m.id] !== null).length }} /
          {{ students.length }}</strong
        >
      </div></template
    >
  </section>
  <div class="toolbar">
    <AppSelect
      v-model="state"
      label="完成度筛选"
      :options="[
        { label: '全部学生', value: '' },
        { label: '全部完成', value: 'done' },
        { label: '存在未完成', value: 'pending' },
      ]"
    /><AppSelect
      v-model="sort"
      label="成绩排序"
      :options="[
        { label: '按学号', value: 'sid' },
        { label: '按总评排序', value: 'score' },
      ]"
    /><button @click="exportRows()">导出成绩总表</button
    ><button @click="exportRows(true)">导出未完成名单</button>
  </div>
  <p v-if="message" class="notice">{{ message }}</p>
  <section class="panel table-panel">
    <div class="table-scroll">
      <table>
        <thead>
          <tr>
            <th v-if="summary">排名</th>
            <th>学号</th>
            <th>姓名</th>
            <th>班级</th>
            <th v-for="m in modules" :key="m.id">{{ m.name }}</th>
            <th>完成度</th>
            <th v-if="summary">总评</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in visible" :key="r.id">
            <td v-if="summary">
              {{
                r.total === null
                  ? "—"
                  : [...result]
                      .filter((x) => x.total !== null)
                      .sort((a, b) => b.total! - a.total!)
                      .findIndex((x) => x.student.id === r.id) + 1
              }}
            </td>
            <td>{{ r.student.sid }}</td>
            <td>{{ r.student.name }}</td>
            <td>
              {{
                store.data.classes.find((c) => c.id === r.student.class_id)
                  ?.name
              }}
            </td>
            <td v-for="m in modules" :key="m.id">
              <button class="text-button" @click="show(r.id, m.id)">
                {{ r.scores[m.id] === null ? "未交" : score(r.scores[m.id])
                }}<small
                  v-if="r.records.filter((x) => x.module === m.id).length > 1"
                >
                  ·
                  {{
                    r.records.filter((x) => x.module === m.id).length
                  }}次</small
                >
              </button>
            </td>
            <td>{{ r.completed }}/4</td>
            <td v-if="summary">{{ score(r.total) }}</td>
          </tr>
        </tbody>
      </table>
    </div>
    <Pager v-model:page="page" v-model:size="size" :total="rows.length" />
    <p class="muted">
      按当前评分规则取分。未完成的总评保留为空；点击环节分数可查看最近一次作答。
    </p>
  </section>
</template>
