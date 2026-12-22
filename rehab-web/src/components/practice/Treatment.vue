<script setup lang="ts">
import { techniqueLibrary } from "../../core/references";
import { validateTreatment } from "../../core/practiceValidation";
import { ordered } from "../../core/analytics";
import type { Case, Payload } from "../../core/types";
import { useRoute } from "vue-router";
import { useDraft } from "../../core/draft";
import { useSubmission } from "../../core/practice";
import { useStudent } from "../../core/data";
import { computed } from "vue";
const props = defineProps<{
  caseData: Case;
  closed?: boolean;
  initial?: Payload;
}>();
const route = useRoute(),
  caseID = props.caseData.id,
  store = useStudent();
const latest = computed(() =>
  ordered(
    store.submissions.filter(
      (s) =>
        s.case_id === caseID &&
        s.module === "assessment" &&
        (s.assignment_id || null) === (route.query.assignment || null),
    ),
  ).at(-1),
);
const { draft, clear } = useDraft<Payload>(
  `treatment.${caseID}.${route.query.revision || route.query.assignment || "self"}`,
  props.initial
    ? JSON.parse(
        JSON.stringify({
          shortTerm: props.initial.shortTerm,
          longTerm: props.initial.longTerm,
          notes: props.initial.notes,
          plan: props.initial.plan,
        }),
      )
    : {
        shortTerm: "",
        longTerm: "",
        notes: "",
        plan: [{ issue: "", basis: "", op: "" }],
      },
);
const { busy, error, submit } = useSubmission(caseID, "treatment");
function save() {
  error.value = validateTreatment(draft.value);
  if (error.value) return;
  const rows = (draft.value.plan || []).filter(
    (p) => p.issue.trim() && p.basis.trim() && p.op.trim(),
  );
  if (
    !rows.length ||
    !draft.value.shortTerm?.trim() ||
    !draft.value.longTerm?.trim() ||
    !draft.value.notes?.trim()
  ) {
    error.value =
      "请填写短期目标、长期目标、至少一项完整治疗方案和安全注意事项";
    return;
  }
  void submit({ ...draft.value, plan: rows }, clear);
}
</script>
<template>
  <form class="form-stack" @submit.prevent="save">
    <details class="panel">
      <summary>治疗技术参考库</summary>
      <p class="muted">
        点击名称加入待完善的问题栏，需结合本病例写明适应性、依据、操作与安全事项。
      </p>
      <div v-for="g in techniqueLibrary" :key="g.group" class="evidence">
        <h3>{{ g.group }}</h3>
        <div class="actions">
          <button
            v-for="t in g.items"
            :key="t"
            type="button"
            :disabled="busy"
            @click="draft.plan?.push({ issue: t, basis: '', op: '' })"
          >
            ＋ {{ t }}
          </button>
        </div>
      </div>
    </details>
    <details class="panel">
      <summary>SMART 目标与书写示例</summary>
      <p>
        目标包含：要完成的活动、协助程度、数量或质量、完成时限。例：2
        周内，在一人保护下完成床椅转移 3
        次。此例仅说明书写方式，不代表本病例实测能力或标准答案。
      </p>
      <p>
        方案按“功能问题 → 病例或评定依据 →
        训练方法、剂量、频率、进阶与停止条件”填写。
      </p>
    </details>
    <details v-if="latest" class="panel">
      <summary>查看最近的评定方案</summary>
      <div
        v-for="g in latest.payload.dimensions || []"
        :key="g.name"
        class="evidence"
      >
        <h3>{{ g.name }}</h3>
        <p v-for="(r, i) in g.rows" :key="i">{{ r.name }}：{{ r.reason }}</p>
      </div>
    </details>
    <section class="panel form-stack">
      <h2>康复目标</h2>
      <p class="muted">
        用具体、可测量、可达到且有时限的目标，回应患者最希望改善的生活活动。
      </p>
      <label
        >短期目标（约 2 周）<textarea
          v-model="draft.shortTerm"
          required
          maxlength="2000"
          :disabled="busy"
        /></label
      ><label
        >长期目标（约 3 个月）<textarea
          v-model="draft.longTerm"
          required
          maxlength="2000"
          :disabled="busy"
        />
      </label>
    </section>
    <section class="panel">
      <div class="panel-title">
        <h2>治疗方案</h2>
        <button
          type="button"
          :disabled="busy"
          @click="draft.plan?.push({ issue: '', basis: '', op: '' })"
        >
          ＋ 添加技术
        </button>
      </div>
      <div
        v-for="(p, i) in draft.plan || []"
        :key="i"
        class="evidence form-stack"
      >
        <div class="panel-title">
          <h3>第 {{ i + 1 }} 项</h3>
          <button
            type="button"
            class="text-button danger"
            :disabled="busy"
            @click="draft.plan?.splice(i, 1)"
          >
            删除
          </button>
        </div>
        <label
          >针对问题<input
            v-model="p.issue"
            :disabled="busy"
            placeholder="例如：右手持杯不稳，影响独立饮水" /></label
        ><label
          >选择依据<textarea v-model="p.basis" :disabled="busy" /><small
            >{{ p.basis.length }} 字</small
          ></label
        ><label
          >具体操作、强度与进阶<textarea
            v-model="p.op"
            :disabled="busy"
          /><small>{{ p.op.length }} 字</small>
        </label>
      </div>
    </section>
    <section class="panel">
      <label
        >训练安全与注意事项<textarea
          v-model="draft.notes"
          required
          :disabled="busy"
        />
      </label>
    </section>
    <p v-if="error" class="error" role="alert">{{ error }}</p>
    <div class="sticky-footer">
      <button class="primary" :disabled="busy || closed">
        {{ busy ? "正在评分，请稍候…" : "提交治疗方案" }}
      </button>
    </div>
  </form>
</template>
