<script setup lang="ts">
import { ref, watch } from "vue";
import type { Exercise } from "../core/types";
const props = defineProps<{ content: Record<string, string> }>();
const rows = ref<Exercise[]>([]);
watch(
  () => props.content,
  (c) => {
    rows.value = JSON.parse(c.exercises || "[]");
  },
  { immediate: true },
);
watch(
  rows,
  (v) => {
    props.content.exercises = JSON.stringify(v);
  },
  { deep: true },
);
</script>
<template>
  <section class="panel form-stack">
    <div class="panel-title">
      <h2>模拟评定操作</h2>
      <button
        type="button"
        @click="
          rows.push({ name: '', criteria: '', observation: '', reference: 0 })
        "
      >
        ＋ 添加观察任务
      </button>
    </div>
    <p class="muted">
      每项由教师定义 0–4
      分的教学标准。学生阅读模拟表现后选择档位，提交后才能看到参考分。留空时仅练习评定方案。
    </p>
    <div v-for="(item, i) in rows" :key="i" class="form-grid evidence">
      <label
        >观察任务<input
          v-model.trim="item.name"
          required
          placeholder="如穿衣活动观察"
      /></label>
      <label
        >教师参考分<input
          v-model.number="item.reference"
          type="number"
          min="0"
          max="4"
          required
      /></label>
      <label
        >模拟患者表现<textarea
          v-model.trim="item.observation"
          rows="3"
          required
        />
      </label>
      <label
        >各档评分标准<textarea
          v-model.trim="item.criteria"
          rows="3"
          required
          placeholder="逐项说明 0 至 4 分对应的表现"
        />
      </label>
      <button type="button" @click="rows.splice(i, 1)">移除任务</button>
    </div>
  </section>
</template>
