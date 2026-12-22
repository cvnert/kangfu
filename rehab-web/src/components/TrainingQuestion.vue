<script setup lang="ts">
import { ref, onMounted } from "vue";
import { api, errorText } from "../core/api";
import { date, localId } from "../core/format";
import type { SavedQuestion, TrainingAnswer } from "../core/trainingRecords";
const props = defineProps<{ id: string }>(),
  emit = defineEmits<{ updated: [] }>();
const question = ref<SavedQuestion>(),
  choice = ref<number | null>(null),
  answer = ref<TrainingAnswer>(),
  busy = ref(false),
  error = ref("");
const submittedChoice = ref<number | null>(null);
let requestID = localId("answer");
const letters = ["A", "B", "C", "D"];
async function load() {
  question.value = await api<SavedQuestion>(
    `/v1/student/training/records/${props.id}`,
  );
}
async function open() {
  busy.value = true;
  error.value = "";
  try {
    await load();
    const q = question.value!,
      last = q.history[0];
    if (last && q.answer_index !== undefined) {
      choice.value = last.choice;
      answer.value = {
        choice: last.choice,
        correct: last.correct,
        answer_index: q.answer_index,
        explanation: q.explanation || "",
      };
    }
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
async function submit() {
  if (busy.value || choice.value === null || answer.value) return;
  busy.value = true;
  error.value = "";
  submittedChoice.value ??= choice.value;
  try {
    answer.value = await api<TrainingAnswer>(
      `/v1/student/training/records/${props.id}/attempts`,
      "POST",
      { choice: submittedChoice.value, request_id: requestID },
    );
    await load();
    emit("updated");
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
function retry() {
  submittedChoice.value = null;
  choice.value = null;
  answer.value = undefined;
  error.value = "";
  requestID = localId("answer");
}
async function mark(field: "favorite" | "mastered") {
  if (!question.value || busy.value) return;
  busy.value = true;
  error.value = "";
  const value = !question.value[field];
  try {
    await api(`/v1/student/training/records/${props.id}`, "PATCH", {
      [field]: value,
    });
    question.value[field] = value;
    emit("updated");
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
onMounted(open);
</script>
<template>
  <section class="panel saved-question">
    <p v-if="error" class="error" role="alert">
      {{ error }} <button v-if="!question" @click="open">重试加载</button>
    </p>
    <p v-if="!question && busy" role="status">正在加载题目…</p>
    <template v-if="question">
      <div class="panel-title">
        <h2>情境单选题</h2>
        <div class="actions">
          <button :disabled="busy" @click="mark('favorite')">
            {{ question.favorite ? "取消收藏" : "收藏题目" }}</button
          ><button
            :disabled="busy || !question.history.length"
            @click="mark('mastered')"
          >
            {{ question.mastered ? "标为待复习" : "标为已掌握" }}
          </button>
        </div>
      </div>
      <p class="muted">
        {{ question.topic }} · 题目已保存，可在训练记录中继续练习
      </p>
      <form @submit.prevent="submit">
        <fieldset :disabled="busy || !!answer || submittedChoice !== null">
          <legend>{{ question.stem }}</legend>
          <label
            v-for="(option, i) in question.options"
            :key="i"
            class="training-option"
            :class="{
              chosen: choice === i,
              correct: answer?.answer_index === i,
              incorrect: answer && choice === i && !answer.correct,
            }"
            ><input
              type="radio"
              v-model="choice"
              name="training-answer"
              :value="i"
            />{{ letters[i] }}. {{ option }}</label
          >
        </fieldset>
        <div class="actions">
          <button
            v-if="!answer"
            class="primary"
            :disabled="busy || choice === null"
          >
            {{ busy ? "保存答案中…" : "提交答案" }}</button
          ><button v-else type="button" :disabled="busy" @click="retry">
            重新练习本题
          </button>
        </div>
      </form>
      <div v-if="answer" class="training-feedback" role="status">
        <h3>{{ answer.correct ? "回答正确" : "回答有误" }}</h3>
        <p>正确答案 {{ letters[answer.answer_index] }}</p>
        <p>{{ answer.explanation }}</p>
      </div>
      <details v-if="question.history.length" class="section-gap">
        <summary>查看最近答题记录</summary>
        <p v-for="attempt in question.history" :key="attempt.id">
          {{ date(attempt.created_at) }} · 选择 {{ letters[attempt.choice] }} ·
          {{ attempt.correct ? "正确" : "错误" }}
        </p>
      </details>
    </template>
  </section>
</template>
<style scoped>
.saved-question fieldset {
  display: grid;
  gap: 9px;
  border: 0;
  padding: 0;
  margin: 12px 0;
  min-width: 0;
}
.saved-question legend {
  line-height: 1.7;
  margin-bottom: 14px;
}
.training-option {
  display: flex;
  flex-direction: row;
  align-items: baseline;
  gap: 8px;
  padding: 12px;
  border: 1px solid var(--line);
  border-radius: 8px;
  cursor: pointer;
  overflow-wrap: anywhere;
}
.training-option input {
  width: auto;
  flex: 0 0 auto;
  margin: 0;
}
.training-option.chosen {
  border-color: var(--blue);
}
.training-option.correct {
  background: #edf8ef;
  border-color: #96c9a1;
}
.training-option.incorrect {
  background: #fff1f1;
  border-color: #e2aaaa;
}
.training-feedback {
  padding: 15px;
  margin-top: 18px;
  background: #f1f6fc;
  border-radius: 8px;
}
.saved-question .actions {
  flex-wrap: wrap;
}
.saved-question .panel-title {
  flex-wrap: wrap;
  gap: 10px;
}
</style>
