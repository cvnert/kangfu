<script setup lang="ts">
import { ref } from "vue";
import { useDraft } from "../core/draft";
import { api, errorText } from "../core/api";
const props = defineProps<{
  caseId: string;
  module: string;
  session?: string;
  scope: string;
}>();
const { draft } = useDraft("coach." + props.scope + "." + props.module, {
  messages: [] as { role: string; text: string }[],
  uses: 0,
});
const input = ref(""),
  busy = ref(false),
  error = ref("");
async function ask() {
  if (!input.value.trim() || busy.value) return;
  busy.value = true;
  error.value = "";
  try {
    const result = await api<{ feedback: string; uses: number }>(
      "/v1/student/coach",
      "POST",
      {
        case_id: props.caseId,
        module: props.module,
        session: props.session || "",
        question: input.value.trim(),
        history: draft.value.messages.slice(-8),
      },
    );
    draft.value.messages.push(
      { role: "student", text: input.value.trim() },
      { role: "coach", text: result.feedback },
    );
    draft.value.uses = result.uses;
    input.value = "";
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <details>
    <summary>AI 带教老师</summary>
    <p class="muted">
      带教对话和患者问诊分开记录。{{
        draft.uses ? "本病例此环节累计求助 " + draft.uses + " 次。" : ""
      }}
    </p>
    <p v-for="(m, i) in draft.messages" class="evidence text-pre" :key="i">
      <strong>{{ m.role === "coach" ? "带教老师" : "我" }}　</strong
      >{{ m.text }}
    </p>
    <form class="form-stack" @submit.prevent="ask">
      <textarea
        v-model="input"
        :disabled="busy"
        maxlength="1000"
        aria-label="带教问题"
        rows="3"
        placeholder="写下你遇到的困难…"
      />
      <button class="primary" :disabled="busy || !input.trim()">
        {{ busy ? "分析中…" : "向老师提问" }}
      </button>
      <p v-if="error" class="error">{{ error }}</p>
    </form>
  </details>
</template>
