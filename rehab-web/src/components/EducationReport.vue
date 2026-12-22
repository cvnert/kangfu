<script setup lang="ts">
import { computed } from "vue";
import type { Payload } from "../core/types";
import {
  people,
  type EducationTurn,
  lastState,
  goalSummary,
} from "../core/education";
import EducationGoals from "./EducationGoals.vue";
const props = defineProps<{ payload: Payload }>();
const turns = computed(() =>
  (props.payload.transcript || []).filter(
    (t): t is EducationTurn => !!t.state && !!t.role,
  ),
);
const summaries = computed(() =>
  Object.entries(people).map(([role, name]) => {
    const state = lastState(turns.value, role as EducationTurn["role"]);
    return {
      name,
      state,
      ...goalSummary(state),
      repeats: turns.value.filter((t) => t.role === role && t.teachBack).length,
    };
  }),
);
</script>
<template>
  <div v-if="payload.goals?.length && turns.length" class="summary-grid">
    <section v-for="item in summaries" :key="item.name" class="evidence">
      <h3>
        {{ item.name }} ·
        {{ item.state ? "复述回应 " + item.repeats + " 次" : "未交流" }}
      </h3>
      <template v-if="item.state">
        <p>
          理解程度 {{ item.state.understanding }} / 5 · 已确认
          {{ item.confirmed }} / {{ payload.goals.length }} 项<span
            v-if="item.confused"
          >
            · {{ item.confused }} 项存在误解</span
          >
        </p>
        <EducationGoals :goals="payload.goals" :state="item.state" />
      </template>
    </section>
  </div>
  <div v-for="(q, i) in payload.transcript || []" :key="i" class="evidence">
    <h3>
      第 {{ i + 1 }} 轮 · {{ q.role ? people[q.role] : "宣教对象"
      }}{{ q.teachBack ? " · 复述确认" : "" }}
    </h3>
    <p
      v-if="!q.reply || q.question !== payload.transcript?.[i - 1]?.reply"
      class="text-pre"
    >
      {{ q.question }}
    </p>
    <p class="text-pre"><strong>学生</strong>　{{ q.answer }}</p>
    <p v-if="q.reply" class="text-pre">
      <strong>{{ q.role ? people[q.role] : "回应" }}</strong>　{{ q.reply }}
    </p>
    <p class="muted" v-if="q.state">
      {{ q.state.emotion.mood }} · 理解程度 {{ q.state.understanding }} / 5 ·
      信任度 {{ q.state.trust }} / 5 · 配合度 {{ q.state.cooperation }} / 5
    </p>
  </div>
</template>
<style scoped>
.summary-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 280px), 1fr));
  gap: 12px;
}
.evidence {
  overflow-wrap: anywhere;
}
.evidence strong {
  color: var(--blue);
}
</style>
