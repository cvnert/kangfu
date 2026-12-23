<script setup lang="ts">
import { ref, computed } from "vue";
import type { Submission, PatientReaction } from "../core/types";
import RevisionPanel from "./RevisionPanel.vue";
import MessageComments from "./MessageComments.vue";
import ClinicalDefense from "./ClinicalDefense.vue";
import EducationReport from "./EducationReport.vue";
import EmotionTimeline from "./EmotionTimeline.vue";
import { modules } from "../core/types";
import { finalScore } from "../core/analytics";
import { score, date, duration, number } from "../core/format";
import { api, errorText } from "../core/api";
import { useAuth } from "../core/auth";
import { isTeacher } from "../core/permissions";
const auth = useAuth();
const props = withDefaults(
  defineProps<{
    record: Submission;
    revisionTools?: boolean;
    studentView?: boolean;
    allowRehearse?: boolean;
    teacher?: boolean;
    studentName?: string;
    caseTitle?: string;
    attempt?: number;
  }>(),
  { revisionTools: true },
);
const emit = defineEmits<{ rehearse: [turn: PatientReaction]; saved: [] }>();
const adjusted = ref(
    props.record.teacher_score === null
      ? ""
      : String(props.record.teacher_score),
  ),
  reason = ref(""),
  busy = ref(false),
  error = ref("");
const dimensions = computed(() => props.record.dimensions || []);
const points = computed(() => props.record.payload?.infoPoints || []);
const transcript = ref<HTMLElement>();
const located = ref<PatientReaction>();
function locate(turn: PatientReaction) {
  located.value = turn;
  const row = transcript.value?.querySelector<HTMLElement>(
    `[data-message="${turn.questionIndex}"]`,
  );
  row?.focus({ preventScroll: true });
  row?.scrollIntoView({ block: "center", behavior: "instant" });
}
async function adjust(reset = false) {
  busy.value = true;
  error.value = "";
  try {
    const value = reset ? null : number(adjusted.value);
    if (value !== null && (value < 0 || value > 100))
      throw new Error("评分范围为 0–100");
    if (value !== null && !reason.value.trim())
      throw new Error("请填写调分理由");
    await api(`/v1/teacher/submissions/${props.record.id}/adjust`, "POST", {
      score: value,
      reason: reset
        ? props.record.payload.journey_id
          ? "撤销教师评分"
          : "恢复 AI 初评"
        : reason.value,
    });
    emit("saved");
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
async function coverage() {
  busy.value = true;
  error.value = "";
  try {
    await api(
      `/v1/teacher/submissions/${props.record.id}/coverage`,
      "POST",
      {},
    );
    emit("saved");
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <template v-if="record.payload.journey_id"
    ><p class="notice">
      此项成绩来自全周期实训的教师复核。点击下方链接可回溯对话、观察和方案。
    </p>
    <RouterLink
      :to="
        isTeacher(auth.user?.role || "")
          ? `/teacher/journeys/${record.payload.journey_id}`
          : `/student/journeys/${record.assignment_id}`
      "
      >查看当前训练记录与复核结果</RouterLink
    ></template
  >
  <div class="report-hero">
    <div class="report-score">
      {{ score(finalScore(record)) }}<small>/100</small>
    </div>
    <div>
      <h2>{{ studentName || "实训评估报告" }}</h2>
      <p>
        {{ caseTitle }} · {{ modules.find((m) => m.id === record.module)?.name
        }}<span v-if="attempt"> · 第 {{ attempt }} 次</span>
      </p>
      <p>
        {{ date(record.submitted_at) }} · 用时
        {{ duration(record.elapsed_seconds) }} · AI 初评
        {{ score(record.ai_score) }}
      </p>
    </div>
  </div>
  <section>
    <h3 class="section-title">评分详情</h3>
    <p class="muted" v-if="record.payload?.coachUses">
      提交时该病例此环节累计向 AI 带教老师求助 {{ record.payload.coachUses }} 次
    </p>
    <template v-for="(d, i) in dimensions" :key="i"
      ><div class="bar-row">
        <span>{{ d.name }}</span>
        <div class="bar">
          <i
            :style="{
              width: `${Math.min(100, Math.max(0, ((d.score || 0) / (d.max || d.max_score || 100)) * 100))}%`,
            }"
          />
        </div>
        <strong
          >{{ score(d.score) }} / {{ d.max || d.max_score || 100 }}</strong
        >
      </div>
      <p v-if="d.evidence" class="muted text-pre">{{ d.evidence }}</p></template
    >
  </section>
  <section v-if="record.payload?.simulation?.length" class="section-gap">
    <h3>
      模拟评定 · 选择合计
      {{ record.payload.simulation.reduce((n, r) => n + (r.value || 0), 0) }} /
      {{ record.payload.simulation.length * 4 }}
    </h3>
    <div
      v-for="(item, i) in record.payload.simulation"
      :key="i"
      class="evidence"
    >
      <h3>
        {{ item.name }}　所选 {{ item.value }} · 参考 {{ item.reference }}
      </h3>
      <p>{{ item.observation }}</p>
      <p>{{ item.analysis }}</p>
    </div>
  </section>
  <ClinicalDefense
    v-if="record.module === 'assessment' || record.module === 'treatment'"
    :key="record.id"
    :record="record"
    :student="!!studentView"
  />
  <EmotionTimeline
    v-if="record.module === 'inquiry' && record.payload?.timeline?.length"
    :key="record.id"
    :turns="record.payload.timeline"
    :messages="record.payload.messages || []"
    :allow-rehearse="allowRehearse"
    @rehearse="emit('rehearse', $event)"
    @locate="locate"
  />
  <section class="section-gap">
    <h3 class="section-title">
      {{ record.module === "inquiry" ? "问诊对话全过程" : "学生作答" }}
    </h3>
    <div v-if="record.module === 'inquiry'" ref="transcript">
      <div
        v-for="(m, i) in record.payload?.messages || []"
        :key="i"
        :data-message="i"
        tabindex="-1"
        :class="{
          located: i === located?.questionIndex || i === located?.replyIndex,
        }"
        class="evidence"
      >
        <h3>
          {{
            m.role === "user" || m.role === "student"
              ? "学生"
              : m.role === "family"
                ? "患者家属"
                : "模拟患者"
          }}
        </h3>
        <p class="text-pre">{{ m.text }}</p>
        <MessageComments
          :record="record"
          :teacher="teacher"
          :student="studentView"
          :index="i"
        />
      </div>
      <p v-if="!record.payload?.messages?.length" class="notice">
        该提交未保留完整对话。
      </p>
    </div>
    <template v-if="record.module === 'assessment'"
      ><div
        v-for="g in record.payload?.dimensions || []"
        :key="g.name"
        class="evidence"
      >
        <h3>{{ g.name }}</h3>
        <p v-for="(r, i) in g.rows || []" :key="i" class="text-pre">
          <strong>{{ r.name }}</strong>：{{ r.reason }}
        </p>
      </div></template
    ><template v-if="record.module === 'treatment'"
      ><div class="evidence">
        <p>短期目标：{{ record.payload.shortTerm }}</p>
        <p>长期目标：{{ record.payload.longTerm }}</p>
        <p>注意事项：{{ record.payload.notes }}</p>
      </div>
      <div
        v-for="(p, i) in record.payload.plan || []"
        :key="i"
        class="evidence"
      >
        <h3>{{ p.issue }}</h3>
        <p>依据：{{ p.basis }}</p>
        <p class="text-pre">{{ p.op }}</p>
      </div></template
    ><EducationReport
      v-if="record.module === 'education'"
      :payload="record.payload"
    />
  </section>
  <section v-if="record.module === 'inquiry'" class="section-gap">
    <div class="panel-title">
      <h2>信息点覆盖情况</h2>
      <span class="muted">{{
        points.length
          ? `命中 ${points.filter((x) => x.hit === true).length} / ${points.length} 项`
          : "未记录"
      }}</span>
    </div>
    <div v-if="points.length" class="transcript-grid">
      <div v-for="p in points" :key="p.id" class="evidence">
        <div class="panel-title">
          <h3>
            {{ p.name }}
            <small v-if="p.weight"
              >权重 {{ p.weight }} {{ p.required ? "· 必问" : "" }}</small
            >
          </h3>
          <span
            class="badge"
            :class="p.hit === true ? 'good' : p.hit === false ? 'warn' : ''"
            >{{
              p.hit === true
                ? "已覆盖"
                : p.hit === false
                  ? "未覆盖"
                  : "资料不足 / 待核实"
            }}</span
          >
        </div>
        <p class="text-pre">{{ p.evidence || p.reason || "未保存依据" }}</p>
      </div>
    </div>
    <div v-else class="notice">
      该提交未保存逐项覆盖记录，请结合对话和评分依据查看。<button
        v-if="teacher && record.payload?.messages?.length"
        class="text-button"
        :disabled="busy"
        @click="coverage"
      >
        {{ busy ? "分析中…" : "分析该记录的覆盖情况" }}
      </button>
    </div>
  </section>
  <section class="section-gap">
    <h3 class="section-title">改进建议</h3>
    <ul class="suggestions">
      <li v-for="(s, i) in record.suggestions || []" :key="i">{{ s }}</li>
    </ul>
  </section>
  <RevisionPanel
    v-if="
      revisionTools !== false &&
      !record.payload.journey_id &&
      (teacher || studentView)
    "
    :key="record.id"
    :record="record"
    :teacher="teacher"
  />
  <section v-if="teacher" class="section-gap">
    <h3 class="section-title">教师评语与调分</h3>
    <form class="form-stack section-gap" @submit.prevent="adjust(false)">
      <label
        >{{
          record.payload.journey_id
            ? "调整后的分数（留空撤销评分）"
            : "调整后的分数（留空使用 AI 分）"
        }}<input
          v-model="adjusted"
          type="number"
          min="0"
          max="100"
          step="0.1" /></label
      ><label
        >调分理由<textarea
          v-model="reason"
          :required="adjusted !== ''"
          placeholder="说明评分依据，将保存至记录"
        />
      </label>
      <p v-if="error" class="error" role="alert">{{ error }}</p>
      <div class="actions">
        <button class="green-button" :disabled="busy">
          {{ busy ? "保存中…" : "保存调分" }}</button><button
          type="button"
          :disabled="busy"
          @click="adjust(true)"
        >
          {{ record.payload.journey_id ? "撤销教师评分" : "恢复 AI 初评分" }}
        </button>
      </div>
    </form>
  </section>
</template>
<style scoped>
.evidence.located {
  background: #eff6ff;
  box-shadow: inset 3px 0 #3975d8;
  padding-left: 14px;
}
</style>
