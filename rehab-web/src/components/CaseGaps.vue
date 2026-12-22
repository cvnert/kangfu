<script setup lang="ts">
import { ref, onMounted, computed } from "vue";
import { api, errorText } from "../core/api";
import { useTeacher } from "../core/data";
import Modal from "./Modal.vue";
defineEmits<{ close: [] }>();
interface Gap {
  id: string;
  question: string;
  reply: string;
  gap: string;
  at: string;
}
const records = ref<Gap[]>([]),
  store = useTeacher(),
  status = ref("读取中…");
const groups = computed(() => {
  const result = new Map<string, Gap[]>();
  for (const g of records.value) {
    if (!result.has(g.id)) result.set(g.id, []);
    result.get(g.id)!.push(g);
  }
  return [...result].sort((a, b) => b[1].length - a[1].length);
});
const suggestions = ref<Record<string, string>>({});
async function suggest(id: string, gaps: Gap[]) {
  suggestions.value[id] = "生成中…";
  try {
    suggestions.value[id] = (
      await api<{ feedback: string }>("/v1/teacher/gaps/suggest", "POST", {
        text: JSON.stringify(gaps.slice(0, 6)).slice(0, 12000),
      })
    ).feedback;
  } catch (e) {
    suggestions.value[id] = errorText(e);
  }
}
onMounted(async () => {
  try {
    records.value = await api("/v1/teacher/gaps");
    status.value = records.value.length ? "" : "暂无反馈";
  } catch (e) {
    status.value = errorText(e);
  }
});
</script>
<template>
  <Modal title="病例资料缺失反馈" wide @close="$emit('close')">
    <p class="muted">
      最近 1000 条 AI 反馈，按病例汇总。请先核对是否属于有意隐藏的内容。
    </p>
    <p>{{ status }}</p>
    <details v-for="[id, items] in groups" :key="id" class="evidence">
      <summary>
        {{ store.data.cases.find((c) => c.id === id)?.title }} ·
        {{ items.length }} 条
      </summary>
      <RouterLink :to="'/teacher/cases/' + id" class="button-link"
        >编辑病例</RouterLink
      ><button
        type="button"
        :disabled="suggestions[id] === '生成中…'"
        @click="suggest(id, items)"
      >
        AI 补充建议
      </button>
      <p v-if="suggestions[id]" class="notice text-pre">
        {{ suggestions[id] }}
      </p>
      <div v-for="(g, i) in items" :key="i" class="evidence">
        <strong>{{ g.gap }}</strong>
        <p>提问　{{ g.question }}</p>
        <p>回复　{{ g.reply }}</p>
      </div>
    </details></Modal
  >
</template>
<style scoped>
summary {
  cursor: pointer;
  padding: 10px 0;
  font-weight: 600;
}
</style>
