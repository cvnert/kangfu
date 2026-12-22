<script setup lang="ts">
import AppSelect from "../../components/AppSelect.vue";
import { computed, ref, watch } from "vue";
import { useRoute } from "vue-router";
import { useTeacher } from "../../core/data";
import { modules, type Submission } from "../../core/types";
import { growthSummary } from "../../core/learning";
import {
  dimensionMeans,
  finalScore,
  ordered,
  attempts,
} from "../../core/analytics";
import { date, mean, score, csv } from "../../core/format";
import PageHead from "../../components/PageHead.vue";
import Empty from "../../components/Empty.vue";
import Metric from "../../components/Metric.vue";
import Radar from "../../components/Radar.vue";
import Trend from "../../components/Trend.vue";
import Modal from "../../components/Modal.vue";
import SubmissionDetail from "../../components/SubmissionDetail.vue";
import GrowthCoverage from "../../components/GrowthCoverage.vue";
const store = useTeacher(),
  route = useRoute(),
  classID = ref(String(route.query.class || "")),
  studentID = ref(String(route.query.student || "")),
  module = ref("inquiry"),
  caseID = ref(""),
  selected = ref<Submission | null>(null);
watch(classID, () => {
  if (
    studentID.value &&
    !store.students.some(
      (s) =>
        s.id === studentID.value &&
        (!classID.value || s.class_id === classID.value),
    )
  )
    studentID.value = "";
});
const students = computed(() =>
  store.students.filter((s) => !classID.value || s.class_id === classID.value),
);
const all = computed(() =>
  ordered(
    store.data.submissions.filter(
      (s) =>
        students.value.some((x) => x.id === s.student_id) &&
        (!caseID.value || s.case_id === caseID.value),
    ),
  ),
);
const records = computed(() =>
  all.value.filter((s) => !studentID.value || s.student_id === studentID.value),
);
const profiles = computed(() =>
  students.value.map((s) => ({
    student: s,
    modules: growthSummary(all.value.filter((r) => r.student_id === s.id)),
  })),
);
const stats = computed(() =>
  modules.map((m) => {
    const values = profiles.value
      .filter((p) => !studentID.value || p.student.id === studentID.value)
      .map((p) => p.modules.find((x) => x.id === m.id)!);
    return {
      ...m,
      initial: mean(values.map((v) => v.initial)),
      latest: mean(values.map((v) => v.latest)),
      change: mean(values.map((v) => v.change)),
      classAverage: mean(
        profiles.value.map((p) => p.modules.find((x) => x.id === m.id)!.latest),
      ),
      count: values.reduce((n, v) => n + v.count, 0),
    };
  }),
);
const focused = computed(() =>
  records.value.filter((r) => r.module === module.value),
);
const trend = computed(() =>
  focused.value.map((r, i) => ({
    label: `第${i + 1}次`,
    value: finalScore(r),
  })),
);
const dimensions = computed(() => dimensionMeans(focused.value));
const rank = computed(() =>
  profiles.value
    .map((p) => ({
      ...p,
      change: mean(p.modules.map((m) => m.change)),
      latest: mean(p.modules.map((m) => m.latest)),
    }))
    .sort((a, b) => (b.change ?? -999) - (a.change ?? -999)),
);
const attempt = computed(() => attempts(store.data.submissions));
const suggestions = computed(() => [
  ...new Set(focused.value.slice(-3).flatMap((r) => r.suggestions || [])),
]);
function exportRows() {
  csv("成长报告.csv", [
    ["学生", "学号", "病例", "环节", "提交时间", "分数", "改进建议"],
    ...records.value.map((r) => [
      store.data.students.find((s) => s.id === r.student_id)?.name,
      store.data.students.find((s) => s.id === r.student_id)?.sid,
      store.data.cases.find((c) => c.id === r.case_id)?.title,
      modules.find((m) => m.id === r.module)?.name,
      date(r.submitted_at),
      finalScore(r),
      (r.suggestions || []).join("；"),
    ]),
  ]);
}
</script>
<template>
  <PageHead
    title="成长报告"
    description="对比首次与最近一次实训，查看班级和个人的能力变化。"
    ><button @click="exportRows">导出成长报告</button></PageHead
  >
  <div class="toolbar">
    <AppSelect
      v-model="classID"
      label="班级"
      :options="[
        { label: '全部班级', value: '' },
        ...store.classes.map((c) => ({ label: String(c.name), value: c.id })),
      ]"
    /><AppSelect
      v-model="studentID"
      label="学生"
      :options="[
        { label: '班级概览', value: '' },
        ...students.map((s) => ({
          label: String(s.name) + '·' + String(s.sid),
          value: s.id,
        })),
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
    /><AppSelect
      v-model="module"
      label="环节"
      :options="[
        ...modules.map((m) => ({ label: String(m.name), value: m.id })),
      ]"
    />
  </div>
  <template v-if="records.length"
    ><div class="metrics">
      <Metric label="真实提交" :value="records.length" /><Metric
        label="涉及学生"
        :value="new Set(records.map((s) => s.student_id)).size"
      /><Metric
        label="首次平均分"
        :value="score(mean(stats.map((m) => m.initial)))"
      /><Metric
        label="最近平均分"
        :value="score(mean(stats.map((m) => m.latest)))"
        tone="green"
      />
    </div>
    <div class="two-column">
      <section class="panel">
        <h2>首次 / 最近能力对比</h2>
        <Radar
          :labels="stats.map((m) => m.name)"
          :values="stats.map((m) => m.latest)"
          :comparison="stats.map((m) => m.initial)"
        />
        <p class="muted">
          蓝色为最近，绿色虚线为首次；缺失环节不补零。班级概览按每位学生的首次、最近分分别取均值。
        </p>
      </section>
      <section class="panel">
        <h2>各环节成长</h2>
        <div v-for="m in stats" :key="m.id" class="evidence">
          <h3>{{ m.name }}</h3>
          <p>
            首次 {{ score(m.initial) }} → 最近 {{ score(m.latest) }} · 变化
            {{ m.change !== null && m.change > 0 ? "+" : ""
            }}{{ score(m.change) }} 分 · {{ m.count }} 次提交
          </p>
          <p v-if="studentID" class="muted">
            班级最近均分 {{ score(m.classAverage) }} · 与班级差
            {{
              score(
                m.latest !== null && m.classAverage !== null
                  ? m.latest - m.classAverage
                  : null,
              )
            }}
            分
          </p>
        </div>
      </section>
    </div>
    <section class="panel">
      <h2>{{ modules.find((m) => m.id === module)?.name }}得分趋势</h2>
      <Trend :values="trend" />
      <p class="muted">
        按时间排列的真实提交。跨病例的难度可能不同，可选择同一病例比较。
      </p>
    </section>
    <div class="two-column">
      <section class="panel">
        <h2>评分维度与薄弱项</h2>
        <div v-for="d in dimensions" :key="d.name" class="bar-row">
          <span>{{ d.name }}</span>
          <div class="bar"><i :style="{ width: d.value + '%' }" /></div>
          <strong>{{ score(d.value) }}%</strong>
        </div>
        <Empty v-if="!dimensions.length" title="该环节暂无评分维度" />
      </section>
      <section class="panel">
        <h2>近期改进建议</h2>
        <ul>
          <li v-for="(s, i) in suggestions" :key="i">{{ s }}</li>
        </ul>
        <p v-if="!suggestions.length" class="muted">暂无已保存建议。</p>
      </section>
    </div>
    <GrowthCoverage v-if="studentID" :records="focused" />
    <section class="panel table-panel">
      <h2>班级成长排行</h2>
      <div class="table-scroll">
        <table>
          <thead>
            <tr>
              <th>姓名</th>
              <th>学号</th>
              <th>最近平均分</th>
              <th>平均变化</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="r in rank" :key="r.student.id">
              <td>{{ r.student.name }}</td>
              <td>{{ r.student.sid }}</td>
              <td>{{ score(r.latest) }}</td>
              <td>{{ score(r.change) }}</td>
              <td>
                <button class="text-button" @click="studentID = r.student.id">
                  查看个人报告
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>
    <section class="panel table-panel">
      <h2>实训记录明细</h2>
      <div class="table-scroll">
        <table>
          <thead>
            <tr>
              <th>学生</th>
              <th>病例</th>
              <th>提交时间</th>
              <th>得分</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="r in [...focused].reverse()" :key="r.id">
              <td>
                {{
                  store.data.students.find((s) => s.id === r.student_id)?.name
                }}
              </td>
              <td>
                {{ store.data.cases.find((c) => c.id === r.case_id)?.title }}
              </td>
              <td>{{ date(r.submitted_at) }}</td>
              <td>{{ score(finalScore(r)) }}</td>
              <td>
                <button class="text-button" @click="selected = r">
                  查看作答
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section></template
  ><Empty
    v-else
    title="暂无成长记录"
    description="学生完成实训后展示真实评分和变化。"
  /><Modal v-if="selected" title="历史作答" wide @close="selected = null"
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
