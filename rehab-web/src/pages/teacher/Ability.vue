<script setup lang="ts">
import AppSelect from "../../components/AppSelect.vue";
import { computed, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useTeacher } from "../../core/data";
import { ability, dimensionMeans } from "../../core/analytics";
import { score, mean, date, csv } from "../../core/format";
import PageHead from "../../components/PageHead.vue";
import Radar from "../../components/Radar.vue";
import Empty from "../../components/Empty.vue";
import Modal from "../../components/Modal.vue";
import SubmissionDetail from "../../components/SubmissionDetail.vue";
import type { Submission } from "../../core/types";
const route = useRoute(),
  router = useRouter(),
  store = useTeacher(),
  classID = ref(String(route.query.class || store.classes[0]?.id || "")),
  studentID = ref(String(route.query.student || "")),
  caseID = ref(""),
  selected = ref<Submission | null>(null);
const classmates = computed(() =>
  store.data.students.filter((s) => s.class_id === classID.value),
);
const student = computed(() =>
  classmates.value.find((s) => s.id === studentID.value),
);
const records = computed(() =>
  store.data.submissions.filter(
    (s) =>
      s.student_id === studentID.value &&
      (!caseID.value || s.case_id === caseID.value),
  ),
);
const values = computed(() =>
  ability(store.data.submissions, studentID.value, caseID.value),
);
const comparison = computed(() =>
  values.value.map((x) =>
    mean(
      classmates.value.map(
        (s) =>
          ability(store.data.submissions, s.id, caseID.value).find(
            (a) => a.module === x.module,
          )?.value,
      ),
    ),
  ),
);
function exportRows() {
  csv("学生能力分析.csv", [
    ["环节", "学生最新分", "班级均值"],
    ...values.value.map((v, i) => [v.name, v.value, comparison.value[i]]),
  ]);
}
const dims = computed(() =>
  dimensionMeans(values.value.flatMap((x) => (x.record ? [x.record] : []))),
);
watch(
  [classID, () => store.semester],
  () => {
    if (!store.classes.some((c) => c.id === classID.value))
      classID.value = store.classes[0]?.id || "";
    if (!classmates.value.some((s) => s.id === studentID.value))
      studentID.value = classmates.value[0]?.id || "";
  },
  { immediate: true },
);
watch(studentID, () => {
  void router.replace({
    query: { class: classID.value, student: studentID.value },
  });
});
</script>
<template>
  <PageHead
    title="学生能力分析"
    description="按班级选择学生，查看最新实训表现、能力维度与进步方向。"
    ><button :disabled="!student" @click="exportRows">导出能力报告</button
    ><RouterLink
      v-if="student"
      class="button-link"
      :to="{
        path: '/teacher/growth',
        query: { student: studentID, class: classID },
      }"
      >查看成长与历次作答</RouterLink
    ></PageHead
  >
  <div class="toolbar">
    <AppSelect
      v-model="classID"
      label="选择班级"
      :options="[
        ...store.classes.map((c) => ({ label: String(c.name), value: c.id })),
      ]"
    /><AppSelect
      v-model="studentID"
      label="选择学生"
      :options="[
        { label: '请选择学生', value: '' },
        ...classmates.map((s) => ({
          label: String(s.sid) + '·' + String(s.name),
          value: s.id,
        })),
      ]"
    /><AppSelect
      v-model="caseID"
      label="选择病例"
      :options="[
        { label: '全部病例', value: '' },
        ...store.data.cases.map((c) => ({
          label: String(c.title),
          value: c.id,
        })),
      ]"
    />
  </div>
  <Empty
    v-if="!student"
    title="请选择一名学生"
    description="先选择班级，再选择学生查看其能力图谱。"
  /><template v-else
    ><section class="panel">
      <div class="panel-title">
        <h2>{{ student.name }} · {{ student.sid }}</h2>
        <span class="muted"
          >{{ records.length }} 条提交 · 各环节使用最新有效评分</span
        >
      </div>
      <div class="two-column">
        <div>
          <Radar
            :values="values.map((x) => x.value)"
            :labels="values.map((x) => x.name)"
            :comparison="comparison"
          />
          <div class="legend">
            <span><i />学生最新表现</span
            ><span><i style="background: #22a76c" />班级均值</span>
          </div>
        </div>
        <div>
          <div v-for="(m, i) in values" :key="m.module" class="evidence">
            <div class="panel-title">
              <h3>{{ m.name }}</h3>
              <strong
                >{{ score(m.value)
                }}<small v-if="m.value !== null"> /100</small></strong
              >
            </div>
            <p class="muted">
              班级均值 {{ score(comparison[i]) }} ·
              {{ m.record ? date(m.record.submitted_at) : "尚无有效提交" }}
            </p>
            <button
              v-if="m.record"
              class="text-button"
              @click="selected = m.record!"
            >
              查看最近作答与评分依据
            </button>
          </div>
        </div>
      </div>
    </section>
    <div class="two-column">
      <section class="panel">
        <div class="panel-title"><h2>评分维度得分率</h2></div>
        <div v-for="d in dims" :key="d.name" class="bar-row">
          <span>{{ d.name }}</span>
          <div class="bar"><i :style="{ width: d.value + '%' }" /></div>
          <strong>{{ score(d.value) }}%</strong>
        </div>
        <Empty v-if="!dims.length" title="尚无评分维度" />
      </section>
      <section class="panel">
        <div class="panel-title"><h2>针对性练习建议</h2></div>
        <p v-if="values.some((x) => x.value === null)" class="notice">
          先完成
          {{
            values
              .filter((x) => x.value === null)
              .map((x) => x.name)
              .join("、")
          }}，再结合评分依据补强薄弱项。
        </p>
        <template v-for="m in values.filter((x) => x.record)" :key="m.module"
          ><h3 class="section-gap">{{ m.name }}</h3>
          <ul class="suggestions">
            <li v-for="(s, i) in m.record?.suggestions || []" :key="i">
              {{ s }}
            </li>
          </ul></template
        >
      </section>
    </div></template
  ><Modal v-if="selected" title="实训作答与评分" wide @close="selected = null"
    ><SubmissionDetail
      :record="selected"
      :student-name="student?.name"
      :case-title="
        store.data.cases.find((c) => c.id === selected?.case_id)?.title
      "
  /></Modal>
</template>
