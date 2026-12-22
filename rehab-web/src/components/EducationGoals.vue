<script setup lang="ts">
import { labels, type EducationState } from "../core/education";
defineProps<{ goals: string[]; state?: EducationState }>();
</script>
<template>
  <ul class="edu-goals">
    <li
      v-for="(goal, i) in goals"
      :key="goal"
      :class="state?.statuses[i] || 'untouched'"
    >
      <span>{{ goal }}</span><b>{{
        labels[state?.statuses[i] || "untouched"]
      }}</b>
    </li>
  </ul>
</template>
<style scoped>
.edu-goals {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 230px), 1fr));
  gap: 6px 16px;
  margin: 10px 0 0;
  padding: 0;
}
.edu-goals li {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 12px;
  gap: 8px;
  overflow-wrap: anywhere;
}
.edu-goals b {
  color: #64748b;
  font-size: 11px;
  white-space: nowrap;
  background: #edf1f6;
  border-radius: 5px;
  padding: 2px 6px;
}
.confirmed b {
  background: #def5ec;
  color: #096847;
}
.misunderstood b {
  background: #fff0dd;
  color: #a24603;
}
.explained b {
  background: #e6efff;
  color: #235ab6;
}
</style>
