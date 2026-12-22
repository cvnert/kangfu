<script setup lang="ts">
import { ref, nextTick } from "vue";
import { useDraft } from "../core/draft";
import { api, errorText } from "../core/api";
import AppSelect from "./AppSelect.vue";
const props = defineProps<{
  scope: string;
  module: string;
  caseId: string;
  independent: boolean;
}>();
const emit = defineEmits<{ locate: [i: number, text: string] }>();
const topics = ["主诉与病史", "日常活动", "家庭与环境", "患者目标", "待核实"];
const { draft } = useDraft(
  "notes." + props.scope,
  [] as { topic: string; text: string; source: string; index: number }[],
);
const busy = ref(false),
  feedback = ref(""),
  panel = ref<HTMLDetailsElement>();
function add(source = "", index = -1) {
  draft.value.unshift({ topic: topics[0]!, text: source, source, index });
  if (panel.value) panel.value.open = true;
  feedback.value = "";
  nextTick(() => panel.value?.scrollIntoView({ block: "nearest" }));
}
defineExpose({ add });
async function check() {
  busy.value = true;
  feedback.value = "";
  try {
    feedback.value = (
      await api<{ feedback: string }>("/v1/student/notes/check", "POST", {
        case_id: props.caseId,
        text: JSON.stringify(draft.value),
      })
    ).feedback;
  } catch (e) {
    feedback.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <details ref="panel">
    <summary>问诊笔记（{{ draft.length }}）</summary>
    <p class="muted">在当前标签页自动保存，四个环节共用。仅依据摘录核对。</p>
    <div class="actions">
      <button type="button" @click="add()">新增笔记</button
      ><button
        v-if="draft.length && !independent"
        type="button"
        :disabled="busy"
        @click="check"
      >
        {{ busy ? "核对中…" : "AI 核对" }}
      </button>
    </div>
    <p v-if="feedback" class="notice text-pre">{{ feedback }}</p>
    <div class="evidence" v-for="(n, i) in draft" :key="i">
      <AppSelect
        label="记录分类"
        v-model="n.topic"
        :options="topics.map((value) => ({ label: value, value }))"
      />
      <textarea
        rows="3"
        aria-label="笔记内容"
        v-model="n.text"
        @input="feedback = ''"
      />
      <p v-if="n.source">原话　{{ n.source }}</p>
      <button
        type="button"
        class="text-button"
        v-if="n.source && module === 'inquiry'"
        @click="emit('locate', n.index, n.source)"
      >
        定位原话
      </button>
      <button
        type="button"
        class="text-button"
        @click="
          draft.splice(i, 1);
          feedback = '';
        "
      >
        删除
      </button>
    </div>
  </details>
</template>
<style scoped>
textarea {
  width: 100%;
  margin-top: 6px;
}
.actions {
  margin-top: 8px;
}
button {
  padding: 6px 9px;
  font-size: 12px;
}
</style>
