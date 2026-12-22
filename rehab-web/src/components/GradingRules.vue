<script setup lang="ts">
import AppSelect from "./AppSelect.vue";
import { ref, computed } from "vue";
import { useTeacher } from "../core/data";
import { modules } from "../core/types";
import type { Module, Dimension } from "../core/types";
import { api, errorText } from "../core/api";
import { studentResults } from "../core/learning";
import { mean, score } from "../core/format";
import { clone, localId } from "../core/format";
const store = useTeacher(),
  busy = ref(false),
  error = ref(""),
  notice = ref("");
const original = store.data.grading;
const weights = ref({
  ...((original.weights as Record<Module, number>) || {
    inquiry: 30,
    assessment: 25,
    treatment: 25,
    education: 20,
  }),
});
if (Object.values(weights.value).reduce((a, b) => a + b, 0) <= 1.01)
  for (const m of modules)
    weights.value[m.id] = Number(weights.value[m.id] || 0) * 100;
const rule = ref(String(original.pickRule || "best")),
  pass = ref(Number(original.passLine ?? 60)),
  excellent = ref(Number(original.excellentLine ?? 85)),
  dimensions = ref<Dimension[]>(clone(store.data.dimensions));
const weightSum = computed(() =>
  Object.values(weights.value).reduce((a, b) => a + Number(b), 0),
);
const preview = computed(() =>
  studentResults(store.students, store.data.submissions, {
    weights: weights.value,
    pickRule: rule.value,
  }),
);
async function remove(d: Dimension) {
  if (!d.id) {
    dimensions.value = dimensions.value.filter((x) => x !== d);
    return;
  }
  if (!confirm("删除该评分维度？历史提交的评分依据仍保留。")) return;
  busy.value = true;
  error.value = "";
  try {
    if (store.data.dimensions.some((x) => x.id === d.id))
      await api(`/v1/teacher/catalog/dimensions/${d.id}`, "DELETE");
    dimensions.value = dimensions.value.filter((x) => x.id !== d.id);
    await store.load(true);
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
function defaults() {
  if (!confirm("将表单恢复为默认权重和评分维度？保存后生效。")) return;
  weights.value = { inquiry: 30, assessment: 25, treatment: 25, education: 20 };
  rule.value = "best";
  pass.value = 60;
  excellent.value = 85;
  const defs: Record<string, [string, number][]> = {
    inquiry: [
      ["信息采集完整性", 30],
      ["问诊条理性", 25],
      ["沟通技巧", 25],
      ["人文关怀", 20],
    ],
    assessment: [
      ["评定项目选择", 30],
      ["操作规范", 25],
      ["结果判读", 25],
      ["记录完整性", 20],
    ],
    treatment: [
      ["目标设定", 25],
      ["治疗手段选择", 30],
      ["剂量与频次", 25],
      ["计划完整性", 20],
    ],
    education: [
      ["内容准确性", 30],
      ["表达通俗性", 25],
      ["要点覆盖度", 25],
      ["沟通态度", 20],
    ],
  };
  dimensions.value = dimensions.value.map((d) => ({ ...d, enabled: false }));
  for (const m of modules)
    for (const [index, [name, max_score]] of defs[m.id]!.entries()) {
      const old = dimensions.value.find(
        (d) => d.module === m.id && d.name === name,
      );
      if (old)
        Object.assign(old, { max_score, sort_order: index, enabled: true });
      else
        dimensions.value.push({
          id: localId("dim"),
          module: m.id,
          name,
          max_score,
          sort_order: index,
          enabled: true,
        });
    }
}
async function save() {
  busy.value = true;
  error.value = "";
  notice.value = "";
  try {
    const sum = Object.values(weights.value).reduce((a, b) => a + Number(b), 0);
    if (Math.abs(sum - 100) > 0.01)
      throw new Error("四个环节的权重之和必须为 100%");
    if (excellent.value < pass.value) throw new Error("优秀线不能低于及格线");
    for (const m of modules) {
      const dims = dimensions.value.filter(
        (d) => d.module === m.id && d.enabled !== false,
      );
      if (
        !dims.length ||
        dims.some((d) => !d.name.trim() || Number(d.max_score) <= 0)
      )
        throw new Error(`${m.name}至少需要一个有效评分维度`);
    }
    await store.sync({
      grading: {
        ...original,
        weights: weights.value,
        pickRule: rule.value,
        passLine: pass.value,
        excellentLine: excellent.value,
      },
      dimensions: dimensions.value.map((d) => ({
        ...d,
        enabled: d.enabled !== false,
      })),
    });
    notice.value = "评分规则已保存，仅影响后续评分与成绩汇总。";
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
function add(module: Module) {
  dimensions.value.push({
    id: localId("dim"),
    module,
    name: "",
    max_score: 10,
    sort_order: dimensions.value.length,
    enabled: true,
  });
}
</script>
<template>
  <form @submit.prevent="save">
    <section class="panel">
      <div class="panel-title">
        <h2>成绩汇总规则</h2>
        <button type="button" :disabled="busy" @click="defaults">
          恢复默认设置
        </button>
      </div>
      <p class="notice">
        权重合计 {{ weightSum }}% · 规则预览：已完成学生
        {{ preview.filter((r) => r.completed === 4).length }} 人，平均总评
        {{ score(mean(preview.map((r) => r.total))) }}
        分。保存后生效，历史单次评分不会重算。
      </p>
      <div class="form-grid">
        <label v-for="m in modules" :key="m.id"
          >{{ m.name }}权重（%）<input
            v-model.number="weights[m.id]"
            type="number"
            min="0"
            max="100"
            required /></label
        ><label
          >多次提交取分<AppSelect
            v-model="rule"
            :label="'多次提交取分'"
            :options="[
              { label: '最高分', value: 'best' },
              { label: '首次', value: 'first' },
              { label: '最新一次', value: 'last' },
              { label: '平均分', value: 'average' },
            ]" /></label
        ><label
          >及格线<input
            v-model.number="pass"
            type="number"
            min="0"
            max="100" /></label
        ><label
          >优秀线<input
            v-model.number="excellent"
            type="number"
            min="0"
            max="100"
        /></label>
      </div>
    </section>
    <section v-for="m in modules" :key="m.id" class="panel">
      <div class="panel-title">
        <h2>{{ m.name }} · 评分维度</h2>
        <button type="button" @click="add(m.id)">＋ 添加维度</button>
      </div>
      <div
        v-for="d in dimensions
          .filter((x) => x.module === m.id)
          .sort((a, b) => (a.sort_order || 0) - (b.sort_order || 0))"
        :key="d.id"
        class="form-grid evidence"
      >
        <label>维度名称<input v-model="d.name" required /></label
        ><label
          >满分<input
            v-model.number="d.max_score"
            type="number"
            min="1"
            max="100"
            required /></label
        ><label class="check"
          ><input v-model="d.enabled" type="checkbox" />启用</label
        ><label>排序<input v-model.number="d.sort_order" type="number" /></label
        ><button type="button" :disabled="busy" @click="remove(d)">
          删除维度
        </button>
      </div>
    </section>
    <p v-if="error" class="error" role="alert">{{ error }}</p>
    <p v-if="notice" class="success">{{ notice }}</p>
    <div class="sticky-footer">
      <button class="primary" :disabled="busy">
        {{ busy ? "保存中…" : "保存评分规则" }}
      </button>
    </div>
  </form>
</template>
