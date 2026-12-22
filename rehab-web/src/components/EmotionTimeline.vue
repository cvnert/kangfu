<script setup lang="ts">
import { computed, ref } from "vue";
import type { PatientReaction, Message } from "../core/types";
const props = defineProps<{
  allowRehearse?: boolean;
  turns: PatientReaction[];
  messages: Message[];
}>();
defineEmits<{
  rehearse: [turn: PatientReaction];
  locate: [turn: PatientReaction];
}>();
const selected = ref(0);
const current = computed(() => props.turns[selected.value]);
const count = computed(() => props.turns.filter((t) => t.question).length);
function y(t: PatientReaction) {
  return 26 + Math.max(0, Math.min(4, t.level + 1)) * 18;
}
</script>
<template>
  <section v-if="current" class="section-gap emotional">
    <div class="summary">
      <h3>患者情绪变化时间线</h3>
      <span class="muted"
        >记录 {{ turns.length }} 轮 · 患者主动提问 {{ count }} 次</span
      >
    </div>
    <p class="muted">
      选择轮次查看沟通影响。曲线表示模拟患者的紧张程度，信任度和配合度按五档展示，不直接计分。
    </p>
    <div class="chart">
      <div class="axis" aria-hidden="true">
        <span>放松</span><span>紧张</span>
      </div>
      <div class="viewport">
        <div class="plot" :style="{ minWidth: turns.length * 84 + 'px' }">
          <svg
            aria-hidden="true"
            :viewBox="'0 0 ' + turns.length * 100 + ' 128'"
            preserveAspectRatio="none"
          >
            <polyline
              :points="turns.map((t, i) => i * 100 + 50 + ',' + y(t)).join(' ')"
              vector-effect="non-scaling-stroke"
              fill="none"
              stroke="#82a7ee"
              stroke-width="2.5"
            />
          </svg>
          <button
            v-for="(turn, i) in turns"
            :key="turn.turn"
            type="button"
            class="turn"
            :aria-label="
              '第' +
              turn.turn +
              '轮，' +
              turn.mood +
              (turn.question ? '，患者提问' : '')
            "
            :aria-pressed="selected === i"
            @click="selected = i"
          >
            <span class="point" :style="{ top: y(turn) + 'px' }">
              <b>{{ turn.mood }}</b>
            </span>
            <span class="round"
              >第 {{ turn.turn }} 轮<span v-if="turn.question" class="asked"
                >问</span
              ></span
            >
          </button>
        </div>
      </div>
    </div>
    <article aria-live="polite">
      <div class="summary">
        <strong
          >第 {{ current.turn }} 轮 ·
          {{
            current.before === current.mood
              ? current.mood + "（保持）"
              : current.before + " → " + current.mood
          }}</strong
        >
        <button
          type="button"
          class="text-button"
          @click="$emit('locate', current)"
        >
          定位到原对话 ↓
        </button>
      </div>
      <button
        v-if="allowRehearse"
        class="text-button"
        type="button"
        @click="$emit('rehearse', current)"
      >
        从第 {{ current.turn }} 轮重练
      </button>
      <div class="changes">
        <span>信任度 {{ current.trustBefore }} → {{ current.trust }}</span>
        <span
          >配合度 {{ current.cooperationBefore }} →
          {{ current.cooperation }}</span
        >
      </div>
      <p v-if="current.concern" class="concern">
        患者此前问过「{{ current.concern }}」 · {{ current.response }}
      </p>
      <p><b>学生</b>{{ messages[current.questionIndex]?.text }}</p>
      <p>
        <b>{{
          messages[current.replyIndex]?.role === "family" ? "家属" : "患者"
        }}</b>{{ messages[current.replyIndex]?.text }}
      </p>
      <p class="reason"><b>AI 分析</b>{{ current.reason }}</p>
    </article>
  </section>
</template>
<style scoped>
.emotional {
  min-width: 0;
  font-size: 13px;
}
.summary,
.changes {
  display: flex;
  gap: 6px 16px;
  align-items: center;
  flex-wrap: wrap;
}
.summary {
  justify-content: space-between;
  margin-bottom: 6px;
}
.chart {
  display: flex;
  margin: 14px 0 10px;
  border: 1px solid var(--line);
  padding: 10px 10px 5px;
  border-radius: 12px;
  gap: 8px;
}
.axis {
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  height: 90px;
  margin-top: 17px;
  color: var(--muted);
  font-size: 12px;
  flex: none;
}
.viewport {
  min-width: 0;
  flex: 1;
  overflow-x: auto;
}
.plot {
  position: relative;
  display: flex;
  height: 140px;
  background: repeating-linear-gradient(
      to bottom,
      transparent 0 17px,
      #edf1f7 17px 18px
    )
    0 9px/100% 91px no-repeat;
}
svg {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 128px;
  pointer-events: none;
}
.turn {
  flex: 1;
  position: relative;
  border: 0;
  background: transparent;
  color: #50647d;
  padding: 0;
  font-size: 12px;
}
.turn:hover,
.turn[aria-pressed="true"] {
  background: #3169e20c;
  color: #2158bb;
}
.turn:focus-visible {
  outline-offset: -3px;
}
.point {
  width: 10px;
  height: 10px;
  background: #fff;
  border: 2px solid #487dd8;
  border-radius: 50%;
  position: absolute;
  left: 50%;
  transform: translate(-50%, -50%);
}
.point b {
  position: absolute;
  bottom: 10px;
  left: 50%;
  transform: translateX(-50%);
  white-space: nowrap;
}
.turn[aria-pressed="true"] .point {
  background: #215fd0;
  box-shadow: 0 0 0 4px #2563eb21;
}
.round {
  position: absolute;
  bottom: 5px;
  white-space: nowrap;
}
.asked {
  margin-left: 4px;
  background: #ddf6ed;
  color: #087052;
  padding: 1px 4px;
  border-radius: 4px;
}
article {
  background: #f6f9fe;
  border-radius: 10px;
  padding: 14px 16px;
  overflow-wrap: anywhere;
}
.changes {
  color: #355987;
  font-weight: 600;
  margin-bottom: 9px;
}
article p {
  margin-top: 6px;
  white-space: pre-wrap;
}
article b {
  margin-right: 10px;
  color: #536884;
}
.reason {
  border-top: 1px solid #dce6f1;
  padding-top: 9px;
}
.reason b {
  color: #225ec2;
}
.concern {
  color: #087052;
}
</style>
