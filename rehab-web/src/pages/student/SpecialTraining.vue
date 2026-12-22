<script setup lang="ts">
import { computed, ref } from "vue";
import TrainingQuestion from "../../components/TrainingQuestion.vue";
import PageHead from "../../components/PageHead.vue";
import { api, errorText } from "../../core/api";
import { useStudent } from "../../core/data";
import { score } from "../../core/format";
import {
  specialTrainingPlan,
  type TrainingRecommendation,
} from "../../core/specialTraining";

const store = useStudent();
const plan = computed(() => specialTrainingPlan(store.submissions));
const active = ref<TrainingRecommendation>();
const question = ref<{ id: string; stem: string }>();
const loading = ref(false);
const error = ref("");

async function generate(item: TrainingRecommendation) {
  if (loading.value) return;
  const sameTopic =
    active.value?.module === item.module && active.value.topic === item.topic;
  const previousStem = sameTopic ? question.value?.stem : undefined;
  loading.value = true;
  error.value = "";
  try {
    const result = await api<{ id: string; stem: string }>(
      "/v1/student/training/records",
      "POST",
      {
        module: item.module,
        topic: Array.from(item.topic).slice(0, 80).join(""),
        previous_stem: previousStem ?? "",
      },
    );
    active.value = item;
    question.value = result;
  } catch (failure) {
    error.value = errorText(failure);
  } finally {
    loading.value = false;
  }
}
</script>

<template>
  <PageHead
    title="薄弱点专项训练"
    description="选择一个练习方向，AI 会围绕对应知识点生成一道康复情境题。"
  >
    <RouterLink class="button-link primary" to="/student/training-records"
      >训练记录 / 错题本</RouterLink
    >
    <RouterLink class="button-link" to="/student/progress"
      >查看能力进阶</RouterLink
    >
  </PageHead>

  <div class="training-list" aria-label="练习方向">
    <article
      v-for="item in plan"
      :key="item.module"
      class="panel training-card"
    >
      <span class="eyebrow">{{
        item.score === null ? "基础练习" : "实训表现"
      }}</span>
      <div class="training-heading">
        <h2>{{ item.name }}</h2>
        <strong v-if="item.score !== null">{{ score(item.score) }} 分</strong>
      </div>
      <p class="training-topic">{{ item.topic || "练习本环节的核心知识" }}</p>
      <button
        type="button"
        :class="{ primary: item === plan[0] }"
        :aria-label="`AI 出题 · ${item.name}${item.topic ? ' · ' + item.topic : ''}`"
        :disabled="loading"
        @click="generate(item)"
      >
        AI 出题
      </button>
    </article>
  </div>

  <div v-if="loading" class="panel" role="status">AI 正在出题，请稍候…</div>
  <p v-if="error" class="panel training-error" role="alert">{{ error }}</p>

  <TrainingQuestion v-if="question" :key="question.id" :id="question.id" />
</template>

<style scoped>
.training-list {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 220px), 1fr));
  gap: 12px;
  margin-bottom: 16px;
}
.training-card {
  display: grid;
  align-content: start;
  gap: 8px;
  min-width: 0;
  margin: 0;
}
.training-card button {
  justify-self: start;
}
.training-heading {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
}
.training-heading {
  justify-content: space-between;
}
.training-topic {
  overflow-wrap: anywhere;
}
.training-error {
  color: #a12424;
}
</style>
