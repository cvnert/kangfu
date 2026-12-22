<script setup lang="ts">
import { ref } from "vue";
import { api, errorText } from "../core/api";
import { useStudent } from "../core/data";
import { useDraft } from "../core/draft";
import type { Submission, Defense } from "../core/types";
import VoiceInput from "./VoiceInput.vue";
const props = defineProps<{ record: Submission; student: boolean }>();
const store = useStudent(),
  busy = ref(false),
  error = ref("");
const defense = ref(props.record.payload?.defense);
const { draft, clear } = useDraft("defense." + props.record.id, ["", "", ""]);
async function send() {
  if (busy.value) return;
  busy.value = true;
  error.value = "";
  try {
    defense.value = await api<Defense>(
      "/v1/student/submissions/" + props.record.id + "/defense",
      "POST",
      defense.value ? { answers: draft.value } : {},
    );
    if (defense.value.feedback) clear();
    await store.load(true);
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <section v-if="student || defense" class="panel form-stack section-gap">
    <h3>AI 临床答辩</h3>
    <p class="muted">
      基于本次方案的三个问题，答辩反馈单独保存，不改变实训成绩。
    </p>
    <div class="form-stack" v-for="(q, i) in defense?.questions" :key="i">
      <strong>{{ i + 1 }}. {{ q }}</strong>
      <p v-if="defense?.answers" class="text-pre">{{ defense.answers[i] }}</p>
      <template v-else-if="student">
        <textarea
          :aria-label="'回答第' + (i + 1) + '题'"
          v-model="draft[i]"
          maxlength="2000"
          :disabled="busy" /><VoiceInput
          :disabled="busy"
          @text="draft[i] = (draft[i] || '') + $event"
      /></template>
    </div>
    <p class="notice text-pre" v-if="defense?.feedback">
      {{ defense.feedback }}
    </p>
    <button
      v-else-if="student"
      type="button"
      class="primary"
      @click="send"
      :disabled="busy || (!!defense && draft.some((a) => !a.trim()))"
    >
      {{ busy ? "正在处理…" : defense ? "提交答辩" : "开始答辩" }}
    </button>
    <p class="error" v-if="error">{{ error }}</p>
  </section>
</template>
