<script setup lang="ts">
import AppSelect from "../../components/AppSelect.vue";
import { computed, ref } from "vue";
import { useRoute } from "vue-router";
import { useStudent } from "../../core/data";
import { modules } from "../../core/types";
import { patientSummary } from "../../core/patient";
import PageHead from "../../components/PageHead.vue";
import Empty from "../../components/Empty.vue";
import StudentAssignments from "../../components/StudentAssignments.vue";
const store = useStudent(),
  search = ref(""),
  type = ref(String(useRoute().query.type || "")),
  tab = ref(String(useRoute().query.tab || "cases"));
const types = computed(() => [
  ...new Map(
    store.cases.map((c) => [c.rehab_type_id, c.rehab_type || "其他康复"]),
  ).entries(),
]);
const cases = computed(() =>
  store.cases.filter(
    (c) =>
      (!type.value || c.rehab_type_id === type.value) &&
      `${c.title} ${c.patient.name || ""}`.includes(search.value),
  ),
);
</script>
<template>
  <PageHead
    title="病例实训"
    description="从一次临床问诊开始，将知识转化为解决问题的能力。"
    ><RouterLink class="button-link" to="/student/types"
      >选择实训类型</RouterLink
    ></PageHead
  >
  <div class="tabs">
    <button :class="{ active: tab === 'cases' }" @click="tab = 'cases'">
      自主实训</button
    ><button
      :class="{ active: tab === 'assignments' }"
      @click="tab = 'assignments'"
    >
      我的作业
    </button>
  </div>
  <template v-if="tab === 'cases'"
    ><div class="toolbar">
      <input
        v-model="search"
        aria-label="搜索病例"
        placeholder="搜索病例名称、患者…"
      /><AppSelect
        v-model="type"
        label="康复类型"
        :options="[
          { label: '全部康复类型', value: '' },
          ...types.map(([id, name]) => ({ label: String(name), value: id })),
        ]"
      />
    </div>
    <div class="card-grid">
      <article v-for="c in cases" :key="c.id" class="case-card">
        <div class="panel-title">
          <span class="case-icon">▤</span
          ><span class="badge">{{ c.difficulty }}</span>
        </div>
        <span class="eyebrow">{{ c.rehab_type }}</span>
        <h2>{{ c.title }}</h2>
        <p>
          {{ patientSummary(c.patient) }}
        </p>
        <p>{{ c.content.chief }}</p>
        <div class="toolbar">
          <span
            v-for="m in modules"
            :key="m.id"
            class="badge"
            :class="
              store.submissions.some(
                (s) => s.case_id === c.id && s.module === m.id,
              )
                ? 'good'
                : ''
            "
            >{{ m.name.replace("康复", "")
            }}{{
              store.submissions.some(
                (s) => s.case_id === c.id && s.module === m.id,
              )
                ? " ✓"
                : ""
            }}</span
          >
        </div>
        <div class="actions">
          <RouterLink
            class="button-link primary"
            :to="`/student/practice/${c.id}/inquiry`"
            >进入实训 →</RouterLink
          >
        </div>
      </article>
    </div>
    <section v-if="!cases.length" class="panel">
      <Empty
        title="当前没有可见病例"
        description="请联系教师发布病例，或重置搜索条件。"
      /></section
  ></template>
  <StudentAssignments v-else />
</template>
