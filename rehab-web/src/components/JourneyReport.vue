<script setup lang="ts">
import type { JourneyView } from "../core/journey";
import { journeyStages, downloadJourney } from "../core/journey";
const props = defineProps<{ view: JourneyView }>();
function evidenceLabel(id: string) {
  const index = props.view.turns.findIndex((t) => t.id === id);
  if (index >= 0) return `第 ${index + 1} 轮对话`;
  const o = props.view.observations.find((o) => o.id === id);
  return o ? `${journeyStages[o.stage]} · ${o.label}` : "查看依据";
}
function locate(id: string) {
  const target = document.getElementById("journey-evidence-" + id);
  target?.focus({ preventScroll: true });
  target?.scrollIntoView({ block: "center", behavior: "smooth" });
}
</script>
<template>
  <section class="journey-report">
    <div class="panel-title">
      <h2>连续实训证据与复盘</h2>
      <button @click="downloadJourney(view)">导出完整证据</button>
    </div>
    <div class="cap-grid">
      <article v-for="c in view.capabilities" :key="c.module">
        <strong>{{ c.label }}</strong>
        <p>{{ c.status }}</p>
        <p>{{ c.score === null ? "尚未评分" : `${c.score} 分` }}</p>
        <small>{{ c.decision_ids.length }} 条决策依据</small>
        <div>
          <button
            v-for="id in c.decision_ids"
            :key="id"
            class="evidence-link"
            @click="locate(id)"
          >
            {{ view.decisions.find((d) => d.id === id)?.label || "查看决策" }}
          </button>
        </div>
      </article>
    </div>
    <h3>观察对照</h3>
    <article
      v-for="o in view.observations.filter((o) => o.stage === 'assessment')"
      :key="o.id"
      :id="`journey-evidence-${o.id}`"
      tabindex="-1"
      class="report-record"
    >
      <h4>{{ o.label }}</h4>
      <p>{{ o.condition }}</p>
      <div class="compare">
        <div>
          <b>初评</b>
          <p>独立时　{{ o.alone }}</p>
          <p>协助时　{{ o.assisted }}</p>
          <p>选择理由　{{ o.reason }}</p>
        </div>
        <div
          v-for="n in view.observations.filter((n) => n.baseline_id === o.id)"
          :key="n.id"
          :id="`journey-evidence-${n.id}`"
          tabindex="-1"
        >
          <b>复评</b>
          <p>独立时　{{ n.alone }}</p>
          <p>协助时　{{ n.assisted }}</p>
          <p>选择理由　{{ n.reason }}</p>
        </div>
      </div>
    </article>
    <h3>学生决策</h3>
    <article
      v-for="d in view.decisions"
      :key="d.id"
      :id="`journey-evidence-${d.id}`"
      tabindex="-1"
      class="report-record"
    >
      <h4>{{ journeyStages[d.stage] }} · {{ d.label }}</h4>
      <p
        v-for="(value, k) in d.content"
        :key="k"
        v-show="typeof value === 'string'"
      >
        {{ value }}
      </p>
      <button
        v-for="id in d.evidence_ids"
        :key="id"
        class="evidence-link"
        @click="locate(id)"
      >
        {{ evidenceLabel(id) }}
      </button>
    </article>
    <h3>对话原文与反馈</h3>
    <article
      v-for="(t, i) in view.turns"
      :key="t.id"
      :id="`journey-evidence-${t.id}`"
      tabindex="-1"
      class="report-record"
    >
      <b>第 {{ i + 1 }} 轮 · {{ journeyStages[t.stage] }}</b>
      <p>学生　{{ t.message }}</p>
      <p>患者　{{ t.reply }}</p>
      <p class="feedback">
        {{ t.reaction.before }} → {{ t.reaction.mood }} · 信任
        {{ t.reaction.trustBefore }} → {{ t.reaction.trust }} · 配合
        {{ t.reaction.cooperationBefore }} → {{ t.reaction.cooperation
        }}<br />{{ t.reaction.reason
        }}<template v-if="t.reaction.concern"
          ><br />患者疑问　{{ t.reaction.concern }}<br />回应反馈　{{
            t.reaction.response
          }}</template
        >
      </p>
    </article>
    <details v-if="view.branches.length">
      <summary>保留的重练原稿（{{ view.branches.length }} 组）</summary>
      <article v-for="b in view.branches" :key="b.id" class="report-record">
        <p v-for="t in b.turns" :key="t.id">
          学生　{{ t.message }}<br />患者　{{ t.reply }}<br />{{
            t.reaction.before
          }}
          → {{ t.reaction.mood }} · 信任 {{ t.reaction.trustBefore }} →
          {{ t.reaction.trust }} · 配合 {{ t.reaction.cooperationBefore }} →
          {{ t.reaction.cooperation }}<br />{{ t.reaction.reason }}
        </p>
        <button class="evidence-link" @click="locate(b.replaced_by)">
          查看对应的新对话与反馈
        </button>
      </article>
    </details>
  </section>
</template>
<style scoped>
.evidence-link {
  font-size: 12px;
  border: 0;
  padding: 6px;
  background: transparent;
  color: var(--blue, #215fd0);
  text-decoration: underline;
  text-align: left;
}
.report-record:focus {
  outline: 2px solid #e8a43b;
  outline-offset: 3px;
}
.journey-report {
  overflow-wrap: anywhere;
}
.cap-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 12px;
}
.cap-grid article,
.report-record {
  padding: 16px;
  border: 1px solid var(--line, #d8cfbb);
  border-radius: 12px;
  margin: 12px 0;
}
.report-record p {
  white-space: pre-wrap;
  line-height: 1.7;
}
.report-record small {
  color: var(--muted);
  font-size: 11px;
}
.compare {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 20px;
}
.feedback {
  background: #fff2d8;
  padding: 12px;
  border-radius: 10px;
}
@media (max-width: 700px) {
  .cap-grid {
    grid-template-columns: 1fr 1fr;
  }
  .compare {
    grid-template-columns: 1fr;
  }
}
</style>
