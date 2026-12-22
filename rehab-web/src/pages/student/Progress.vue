<script setup lang="ts">
import AppSelect from "../../components/AppSelect.vue";
import { computed, ref } from "vue";
import { growthSummary } from "../../core/learning";
import { dimensionMeans } from "../../core/analytics";
import Trend from "../../components/Trend.vue";
import { useStudent } from "../../core/data";
import { modules } from "../../core/types";
import { ordered, finalScore } from "../../core/analytics";
import { score, date } from "../../core/format";
import PageHead from "../../components/PageHead.vue";
import Radar from "../../components/Radar.vue";
import GrowthCoverage from "../../components/GrowthCoverage.vue";
const store = useStudent(),
  caseID = ref(""),
  module = ref("inquiry");
const records = computed(() =>
  store.submissions.filter((s) => !caseID.value || s.case_id === caseID.value),
);
const growth = computed(() => growthSummary(records.value));
const focused = computed(() =>
  ordered(records.value.filter((s) => s.module === module.value)),
);
const dims = computed(() => dimensionMeans(focused.value));
const values = computed(() =>
  modules.map((m) => {
    const list = ordered(
      records.value.filter((s) => s.module === m.id && finalScore(s) !== null),
    );
    const record = list.at(-1);
    return { name: m.name, value: record ? finalScore(record) : null, record };
  }),
);
</script>
<template>
  <PageHead
    title="能力进阶"
    description="依据各实训环节最新有效评分，了解当前表现和下一步练习方向。"
  />
  <div class="toolbar">
    <AppSelect
      v-model="caseID"
      label="病例"
      :options="[
        { label: '全部病例', value: '' },
        ...store.cases.map((c) => ({ label: String(c.title), value: c.id })),
      ]"
    /><AppSelect
      v-model="module"
      label="趋势环节"
      :options="[
        ...modules.map((m) => ({ label: String(m.name), value: m.id })),
      ]"
    />
  </div>
  <div class="two-column">
    <section class="panel">
      <div class="panel-title"><h2>我的能力图谱</h2></div>
      <Radar
        :labels="values.map((x) => x.name)"
        :values="values.map((x) => x.value)"
        :comparison="growth.map((g) => g.initial)"
      />
    </section>
    <section class="panel">
      <div class="panel-title"><h2>各环节表现</h2></div>
      <div v-for="v in values" :key="v.name" class="evidence">
        <div class="panel-title">
          <h3>{{ v.name }}</h3>
          <strong>{{ score(v.value) }}</strong>
        </div>
        <p class="muted">
          {{ v.record ? date(v.record.submitted_at) : "尚未完成该环节" }}
        </p>
        <RouterLink v-if="v.record" :to="`/student/records/${v.record.id}`"
          >查看评分依据</RouterLink
        >
      </div>
    </section>
  </div>
  <section class="panel">
    <h2>得分趋势</h2>
    <Trend
      :values="
        focused.map((r, i) => ({
          label: '第' + (i + 1) + '次',
          value: finalScore(r),
        }))
      "
    />
    <p v-for="g in growth" :key="g.id">
      {{ g.name }} · 首次 {{ score(g.initial) }} → 最新 {{ score(g.latest) }} ·
      变化 {{ score(g.change) }} 分 · {{ g.count }} 次
    </p>
  </section>
  <GrowthCoverage :records="focused" />
  <section class="panel">
    <h2>评分维度</h2>
    <div v-for="d in dims" :key="d.name" class="bar-row">
      <span>{{ d.name }}</span>
      <div class="bar"><i :style="{ width: d.value + '%' }" /></div>
      <strong>{{ score(d.value) }}%</strong>
    </div>
    <p v-if="!dims.length" class="muted">所选环节暂无维度数据。</p>
  </section>
  <section class="panel">
    <div class="panel-title"><h2>下一步练习建议</h2></div>
    <p v-if="!store.submissions.length" class="notice">
      先完成一个病例的问诊练习，提交后将显示具体评分与改进建议。
    </p>
    <template v-for="v in values.filter((x) => x.record)" :key="v.name"
      ><h3 class="section-gap">{{ v.name }}</h3>
      <ul class="suggestions">
        <li v-for="(s, i) in v.record?.suggestions || []" :key="i">{{ s }}</li>
      </ul></template
    >
  </section>
</template>
