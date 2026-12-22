<script setup lang="ts">
import AppSelect from "../../components/AppSelect.vue";
import { computed, ref } from "vue";
import { useRoute } from "vue-router";
import { useTable } from "../../core/table";
import Pager from "../../components/Pager.vue";
import { useStudent } from "../../core/data";
import { modules } from "../../core/types";
import { score, date, duration, csv } from "../../core/format";
import { finalScore, attempts } from "../../core/analytics";
import PageHead from "../../components/PageHead.vue";
import Empty from "../../components/Empty.vue";
const store = useStudent(),
  module = ref(String(useRoute().query.module || "")),
  caseID = ref("");
const sort = ref("time"),
  search = ref(""),
  assignment = ref("");
const records = computed(() =>
  store.submissions
    .filter(
      (s) =>
        (!module.value || s.module === module.value) &&
        (!caseID.value || s.case_id === caseID.value) &&
        (!assignment.value || s.assignment_id === assignment.value) &&
        (!search.value ||
          store.cases
            .find((c) => c.id === s.case_id)
            ?.title.includes(search.value)),
    )
    .sort((a, b) =>
      sort.value === "score"
        ? (finalScore(b) ?? -1) - (finalScore(a) ?? -1)
        : b.submitted_at.localeCompare(a.submitted_at),
    ),
);
const { page, size, visible } = useTable(records);
function exportRows() {
  csv("学习记录.csv", [
    ["病例", "环节", "提交时间", "用时秒", "评分"],
    ...records.value.map((s) => [
      store.cases.find((c) => c.id === s.case_id)?.title,
      modules.find((m) => m.id === s.module)?.name,
      date(s.submitted_at),
      s.elapsed_seconds,
      finalScore(s),
    ]),
  ]);
}
const indexes = computed(() => attempts(store.submissions));
</script>
<template>
  <PageHead
    title="学习记录"
    description="每次练习的作答、评分依据与改进建议都保留在这里。"
    ><button @click="exportRows">导出学习记录</button></PageHead
  >
  <div class="toolbar">
    <input
      v-model="search"
      placeholder="搜索病例"
      aria-label="搜索病例"
    /><AppSelect
      v-model="assignment"
      label="作业筛选"
      :options="[
        { label: '全部作业 / 自主实训', value: '' },
        ...store.assignments.map((a) => ({
          label: String(a.title),
          value: a.id,
        })),
      ]"
    /><AppSelect
      v-model="sort"
      label="记录排序"
      :options="[
        { label: '按时间', value: 'time' },
        { label: '按分数', value: 'score' },
      ]"
    />
    <AppSelect
      v-model="module"
      label="环节"
      :options="[
        { label: '全部环节', value: '' },
        ...modules.map((m) => ({ label: String(m.name), value: m.id })),
      ]"
    /><AppSelect
      v-model="caseID"
      label="病例"
      :options="[
        { label: '全部病例', value: '' },
        ...store.cases.map((c) => ({ label: String(c.title), value: c.id })),
      ]"
    />
  </div>
  <section class="panel table-panel">
    <div v-if="records.length" class="table-scroll">
      <table>
        <thead>
          <tr>
            <th>病例</th>
            <th>环节</th>
            <th>次数</th>
            <th>提交时间</th>
            <th>用时</th>
            <th>评分</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="s in visible" :key="s.id">
            <td>
              <strong>{{
                store.cases.find((c) => c.id === s.case_id)?.title || "历史病例"
              }}</strong>
              <p class="muted">
                {{ s.assignment_id ? "作业实训" : "自主实训" }}
              </p>
            </td>
            <td>{{ modules.find((m) => m.id === s.module)?.name }}</td>
            <td>第 {{ indexes[s.id] }} 次</td>
            <td>{{ date(s.submitted_at) }}</td>
            <td>{{ duration(s.elapsed_seconds) }}</td>
            <td>
              <strong>{{ score(finalScore(s)) }}</strong>
            </td>
            <td>
              <RouterLink :to="`/student/records/${s.id}`">查看报告</RouterLink>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <Empty
      v-else
      title="暂无学习记录"
      description="完成实训并提交评分后，即可回顾每次表现。"
      ><RouterLink class="button-link primary" to="/student/cases"
        >开始实训</RouterLink
      ></Empty
    >
  </section>
</template>
