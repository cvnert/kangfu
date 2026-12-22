<script setup lang="ts">
import { assessmentReferences } from "../../core/references";
import { validateAssessment } from "../../core/practiceValidation";
import type { Case, AssessmentGroup } from "../../core/types";
import { useRoute } from "vue-router";
import { useDraft } from "../../core/draft";
import { useSubmission } from "../../core/practice";
const props = defineProps<{
  caseData: Case;
  closed?: boolean;
  initial?: import("../../core/types").Payload;
}>();
const route = useRoute(),
  caseID = props.caseData.id;
const { draft, clear } = useDraft<AssessmentGroup[]>(
  `assessment.${caseID}.${route.query.revision || route.query.assignment || "self"}`,
  props.initial?.dimensions
    ? JSON.parse(JSON.stringify(props.initial.dimensions))
    : ["身体结构与功能", "活动", "参与", "环境与个人因素"].map((name) => ({
        name,
        rows: [
          { name: "", reason: "" },
          { name: "", reason: "" },
        ],
      })),
);
const { busy, error, submit } = useSubmission(caseID, "assessment");
const tasks = JSON.parse(
  props.caseData.content.exercises || "[]",
) as import("../../core/types").Exercise[];
const { draft: simulation, clear: clearSimulation } = useDraft(
  "simulation." +
    caseID +
    "." +
    String(route.query.revision || route.query.assignment || "self") +
    "." +
    String(props.caseData.updated_at || props.caseData.content.exercises || ""),
  tasks.map((t) => {
    const old = props.initial?.simulation?.find((v) => v.name === t.name);
    return {
      value: old?.value ?? (null as number | null),
      analysis: old?.analysis || "",
    };
  }),
);
const references = assessmentReferences;
function fill(group: AssessmentGroup, name: string) {
  const row = group.rows.find((x) => !x.name);
  if (row) row.name = name;
  else group.rows.push({ name, reason: "" });
}
function save() {
  error.value = validateAssessment(draft.value);
  if (error.value) return;
  const groups = draft.value.map((g) => ({
    name: g.name,
    rows: g.rows.filter((r) => r.name.trim() && r.reason.trim()),
  }));
  if (groups.some((g) => !g.rows.length)) {
    error.value = "请为四个维度各填写至少一项评定名称和选择理由";
    return;
  }
  if (simulation.value.some((v) => v.value === null || !v.analysis.trim())) {
    error.value = "请为模拟评定选分并完成分析";
    return;
  }
  void submit(
    {
      dimensions: groups,
      simulation: simulation.value.map((v, i) => ({
        ...tasks[i]!,
        value: v.value!,
        analysis: v.analysis,
      })),
    },
    () => {
      clear();
      clearSimulation();
    },
  );
}
</script>
<template>
  <form @submit.prevent="save">
    <p class="notice">
      按 ICF
      四个维度列出评定项目及理由。可点击参考方法填写名称，再结合患者情况说明选择依据。
    </p>
    <section v-for="(g, index) in draft" :key="g.name" class="section-gap">
      <h3 class="section-title">{{ index + 1 }}、{{ g.name }}</h3>
      <div class="toolbar">
        <button
          v-for="r in references[index]"
          :key="r"
          type="button"
          class="text-button"
          :disabled="busy"
          @click="fill(g, r)"
        >
          {{ r }}
        </button>
      </div>
      <div v-for="(r, i) in g.rows" :key="i" class="row-editor">
        <input
          v-model="r.name"
          :aria-label="`${g.name}第${i + 1}项名称`"
          placeholder="评定项目名称"
          :disabled="busy"
        />
        <div class="reason-field">
          <textarea
            v-model="r.reason"
            :aria-label="`${g.name}第${i + 1}项理由`"
            placeholder="选择理由：结合患者功能障碍，说明希望了解什么"
            :disabled="busy"
          /><small class="muted">{{ r.reason.length }} 字</small>
        </div>
        <button
          type="button"
          aria-label="删除该行"
          :disabled="busy"
          @click="g.rows.splice(i, 1)"
        >
          ×
        </button>
      </div>
      <button
        type="button"
        :disabled="busy"
        @click="g.rows.push({ name: '', reason: '' })"
      >
        ＋ 添加一行
      </button>
    </section>
    <section v-if="tasks.length" class="panel form-stack">
      <h2>
        模拟评定 · 已选
        {{ simulation.filter((x) => x.value !== null).length }} /
        {{ tasks.length }} 项
      </h2>
      <div class="form-stack evidence" v-for="(item, i) in tasks" :key="i">
        <h3>{{ item.name }}</h3>
        <details>
          <summary>查看模拟表现与评分标准</summary>
          <p class="text-pre">{{ item.observation }}</p>
          <p class="muted text-pre">{{ item.criteria }}</p>
        </details>
        <div class="actions">
          <button
            type="button"
            v-for="v in [0, 1, 2, 3, 4]"
            :key="v"
            :disabled="busy"
            :aria-pressed="simulation[i]!.value === v"
            :class="{ primary: simulation[i]!.value === v }"
            @click="simulation[i]!.value = v"
          >
            {{ v }} 分
          </button>
        </div>
        <label
          >结果分析<textarea
            v-model="simulation[i]!.analysis"
            required
            :disabled="busy"
          />
        </label>
      </div>
      <strong
        >模拟量表合计 {{ simulation.reduce((n, r) => n + (r.value ?? 0), 0) }} /
        {{ tasks.length * 4 }}</strong
      >
    </section>
    <p v-if="error" class="error section-gap" role="alert">{{ error }}</p>
    <div class="sticky-footer section-gap">
      <button class="primary" :disabled="busy || closed">
        {{ busy ? "正在评分，请稍候…" : "提交评定方案" }}
      </button>
    </div>
  </form>
</template>
