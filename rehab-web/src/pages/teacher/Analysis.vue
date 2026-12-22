<script setup lang="ts">
import AppSelect from "../../components/AppSelect.vue";
import { computed, ref } from "vue";
import { useRoute } from "vue-router";
import { scoreBands, latestByContext } from "../../core/learning";
import { useTeacher } from "../../core/data";
import { modules } from "../../core/types";
import { dimensionMeans, finalScore } from "../../core/analytics";
import { score, mean, csv } from "../../core/format";
import PageHead from "../../components/PageHead.vue";
import Metric from "../../components/Metric.vue";
import Empty from "../../components/Empty.vue";
const store = useTeacher(),
  classID = ref(""),
  assignment = ref(String(useRoute().query.assignment || "")),
  module = ref("inquiry");
const students = computed(() =>
  store.students.filter((s) => !classID.value || s.class_id === classID.value),
);
const records = computed(() =>
  store.data.submissions.filter(
    (s) =>
      students.value.some((x) => x.id === s.student_id) &&
      (!assignment.value || s.assignment_id === assignment.value),
  ),
);
const latest = computed(() => latestByContext(records.value));
const bands = computed(() =>
  scoreBands(
    focused.value.map(finalScore),
    Number(store.data.grading.passLine ?? 60),
    Number(store.data.grading.excellentLine ?? 85),
  ),
);
const focused = computed(() =>
  latest.value.filter((s) => s.module === module.value),
);
const dimensions = computed(() => dimensionMeans(focused.value));
const points = computed(() => {
  const map = new Map<string, { name: string; hit: number; total: number }>();
  for (const s of focused.value)
    for (const p of s.payload?.infoPoints || []) {
      if (p.hit !== true && p.hit !== false) continue;
      const item = map.get(p.id) || { name: p.name, hit: 0, total: 0 };
      item.total++;
      if (p.hit) item.hit++;
      map.set(p.id, item);
    }
  return [...map.values()].sort((a, b) => a.hit / a.total - b.hit / b.total);
});
const missing = computed(() =>
  focused.value.filter((s) =>
    (s.payload?.infoPoints || []).some((p) => p.hit === false),
  ),
);
function exportReport() {
  csv("学情分析.csv", [
    ["环节", "有效提交人数", "平均分"],
    ...modules.map((m) => [
      m.name,
      new Set(
        latest.value.filter((s) => s.module === m.id).map((s) => s.student_id),
      ).size,
      score(
        mean(latest.value.filter((s) => s.module === m.id).map(finalScore)),
      ),
    ]),
    [],
    ["信息点", "命中", "已分析次数"],
    ...points.value.map((p) => [p.name, p.hit, p.total]),
  ]);
}
</script>
<template>
  <PageHead
    title="学情分析"
    description="依据学生真实提交与评分分析班级薄弱项，自主实训也纳入统计。"
    ><RouterLink class="button-link" to="/teacher/grades?tab=rules"
      >评分规则与维度</RouterLink
    ><button @click="exportReport">导出分析报告</button></PageHead
  >
  <div class="toolbar">
    <AppSelect
      v-model="assignment"
      label="作业"
      :options="[
        { label: '全部作业 / 自主实训', value: '' },
        ...store.data.assignments
          .filter((x) => x.semester_id === store.semester)
          .map((a) => ({ label: String(a.title), value: a.id })),
      ]"
    /><AppSelect
      v-model="classID"
      label="班级"
      :options="[
        { label: '全部班级', value: '' },
        ...store.classes.map((c) => ({ label: String(c.name), value: c.id })),
      ]"
    />
  </div>
  <section v-if="!records.length" class="panel">
    <Empty
      title="暂无可分析的提交"
      description="学生提交实训后，这里会显示各环节表现和真实评分依据。"
    />
  </section>
  <template v-else
    ><div class="metrics">
      <Metric
        v-for="m in modules"
        :key="m.id"
        :label="`${m.name} · 平均分`"
        :value="
          score(mean(latest.filter((s) => s.module === m.id).map(finalScore)))
        "
      />
    </div>
    <div class="tabs">
      <button
        v-for="m in modules"
        :key="m.id"
        :class="{ active: module === m.id }"
        @click="module = m.id"
      >
        {{ m.name }}
      </button>
    </div>
    <section class="panel">
      <h2>教学建议</h2>
      <p
        v-for="d in dimensions.filter((d) => d.value < 85)"
        :key="d.name"
        class="evidence"
      >
        {{ d.name }}平均得分率
        {{ score(d.value) }}%，建议结合该维度的评分依据安排专项示范和练习。
      </p>
      <p v-if="!dimensions.some((d) => d.value < 85)" class="muted">
        当前没有低于 85% 的已评分维度。
      </p>
      <h3>学生分层（所选环节真实提交）</h3>
      <div class="actions">
        <span
          v-for="b in bands"
          :key="b.name"
          class="badge"
          :style="{ color: b.color }"
          >{{ b.name }} · {{ b.count }} 条</span
        >
      </div>
    </section>
    <div class="two-column">
      <section class="panel">
        <div class="panel-title"><h2>评分维度得分率</h2></div>
        <div v-for="d in dimensions" :key="d.name" class="bar-row">
          <span>{{ d.name }}</span>
          <div class="bar"><i :style="{ width: d.value + '%' }" /></div>
          <strong>{{ score(d.value) }}%</strong>
        </div>
        <Empty v-if="!dimensions.length" title="该环节暂无评分" />
      </section>
      <section class="panel">
        <div class="panel-title"><h2>信息点掌握率</h2></div>
        <div v-for="p in points" :key="p.name" class="bar-row">
          <span>{{ p.name }}</span>
          <div class="bar">
            <i :style="{ width: (p.hit / p.total) * 100 + '%' }" />
          </div>
          <strong>{{ Math.round((p.hit / p.total) * 100) }}%</strong>
        </div>
        <p v-if="!points.length" class="notice">
          当前环节未记录逐项信息覆盖分析，不能据此判断学生是否遗漏。
        </p>
      </section>
    </div>
    <div class="two-column">
      <section class="panel">
        <h2>掌握较好的要点</h2>
        <p
          v-for="p in points.filter((p) => p.hit / p.total >= 0.85)"
          :key="p.name"
        >
          {{ p.name }} · {{ Math.round((p.hit / p.total) * 100) }}%
        </p>
        <p v-if="!points.length" class="muted">暂无已分析的覆盖数据。</p>
      </section>
      <section class="panel">
        <h2>需要重点补强的要点</h2>
        <p
          v-for="p in points.filter((p) => p.hit / p.total < 0.7)"
          :key="p.name"
        >
          {{ p.name }} · {{ p.total - p.hit }} 次遗漏 ·
          {{ Math.round((p.hit / p.total) * 100) }}%
        </p>
      </section>
    </div>
    <section v-if="missing.length" class="panel">
      <div class="panel-title"><h2>遗漏要点明细</h2></div>
      <div class="table-scroll">
        <table>
          <thead>
            <tr>
              <th>学号</th>
              <th>姓名</th>
              <th>得分</th>
              <th>未覆盖的信息点</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="s in missing" :key="s.id">
              <td>
                {{
                  store.data.students.find((x) => x.id === s.student_id)?.sid
                }}
              </td>
              <td>
                <RouterLink
                  :to="{
                    path: '/teacher/ability',
                    query: {
                      student: s.student_id,
                      class: store.data.students.find(
                        (x) => x.id === s.student_id,
                      )?.class_id,
                    },
                  }"
                  >{{
                    store.data.students.find((x) => x.id === s.student_id)?.name
                  }}</RouterLink
                >
              </td>
              <td>{{ score(finalScore(s)) }}</td>
              <td>
                <span
                  v-for="p in (s.payload?.infoPoints || []).filter(
                    (x) => x.hit === false,
                  )"
                  :key="p.id"
                  class="badge bad"
                  style="margin-right: 6px"
                  >{{ p.name }}</span
                >
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section></template
  >
</template>
