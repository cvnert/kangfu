<script setup lang="ts">
import { ref, watch } from "vue";
const props = defineProps<{ content: Record<string, string> }>();
const rows = ref<{ name: string; weight: number; required: boolean }[]>([]);
watch(
  () => props.content,
  (c) => {
    rows.value = JSON.parse(c.checklist || "[]");
  },
  { immediate: true },
);
watch(
  rows,
  (items) => {
    props.content.checklist = JSON.stringify(items);
  },
  { deep: true },
);
function add(name = "") {
  if (rows.value.length < 30)
    rows.value.push({ name, weight: 1, required: false });
}
function suggest() {
  for (const name of (props.content.inquiryPoints || "")
    .split(/[\n;；。]+/)
    .map((x) => x.trim().slice(0, 100))
    .filter(Boolean))
    if (!rows.value.some((r) => r.name === name)) add(name);
}
</script>
<template>
  <section class="panel form-stack">
    <div class="panel-title">
      <h2>问诊考核清单</h2>
      <div class="actions">
        <button type="button" v-if="content.inquiryPoints" @click="suggest">
          从问诊信息点导入</button
        ><button type="button" @click="add()" :disabled="rows.length >= 30">
          ＋ 添加考核项
        </button>
      </div>
    </div>
    <p class="muted">
      留空时使用 12
      项通用清单。填写后本病例按以下项目计算信息采集完整性，权重按比例折算。必问项遗漏会单独提示。
    </p>
    <div v-for="(row, i) in rows" :key="i" class="item">
      <label
        >项目 {{ i + 1
        }}<input required v-model.trim="row.name" maxlength="100"
      /></label>
      <label
        >权重<input
          type="number"
          min="1"
          max="100"
          required
          v-model.number="row.weight"
      /></label>
      <label class="check"
        ><input type="checkbox" v-model="row.required" />必问</label
      >
      <button type="button" @click="rows.splice(i, 1)">移除</button>
    </div>
  </section>
</template>
<style scoped>
.item {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}
.item label:first-child {
  flex: 1;
  min-width: 145px;
}
.item input[type="number"] {
  width: 80px;
}
</style>
