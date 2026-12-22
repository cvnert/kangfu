<script setup lang="ts">
import VoiceInput from "../VoiceInput.vue";
import PatientTyping from "./PatientTyping.vue";
import RelationshipMeters from "../RelationshipMeters.vue";
import { useInquiryTurn } from "../../core/inquiryTurn";
import { ref, computed, onMounted, onBeforeUnmount } from "vue";
import { useRoute, onBeforeRouteLeave } from "vue-router";
import { api, errorText } from "../../core/api";
import { useDraft } from "../../core/draft";
import { useSubmission } from "../../core/practice";
import { duration } from "../../core/format";
import { patientSummary } from "../../core/patient";
import type { Case, Message, Guidance } from "../../core/types";
const emit = defineEmits<{ note: [text: string, index: number] }>();
function locate(i: number, text: string) {
  if (draft.value.messages[i]?.text !== text) {
    error.value = "当前会话与摘录来源不同，请查看笔记中的原话";
    return;
  }
  const item = scroll.value?.querySelector<HTMLElement>(
    '[data-index="' + i + '"]',
  );
  item?.scrollIntoView({ block: "center" });
  item?.focus({ preventScroll: true });
}
defineExpose({ locate, session: computed(() => draft.value.session) });
const props = defineProps<{ caseData: Case; closed?: boolean }>(),
  route = useRoute();
const { draft, clear } = useDraft(
  `inquiry.${props.caseData.id}.${route.query.rehearse || route.query.revision || route.query.assignment || "self"}`,
  {
    session: String(route.query.rehearse || ""),
    started: Date.now(),
    messages: [] as Message[],
    guidance: null as Guidance | null,
    ended: false,
  },
);
const {
  input,
  family,
  sending,
  error,
  scroll,
  scrollToEnd,
  sendTurn,
  resetTurn,
  visibleMessages,
} = useInquiryTurn(() => draft.value.messages);
const startTurn = ref(1);
const canFinish = computed(
  () =>
    draft.value.messages.filter((m) => m.role !== "user").length >=
    startTurn.value,
);
const loading = ref(false),
  seconds = ref(0);
const {
  busy,
  error: submitError,
  submit,
  restart: resetTime,
} = useSubmission(props.caseData.id, "inquiry");
const timer = setInterval(
  () =>
    (seconds.value = Math.max(
      0,
      Math.round((Date.now() - draft.value.started) / 1000),
    )),
  1000,
);
const guidance = computed(() => draft.value.guidance);
async function restore() {
  if (!draft.value.session || loading.value || sending.value) return;
  loading.value = true;
  error.value = "";
  try {
    const h = await api<{
      messages: Message[];
      status: string;
      guidance: Guidance | null;
      started_at: string;
      start_turn?: number;
    }>(`/v1/student/inquiry/sessions/${draft.value.session}`);
    startTurn.value = h.start_turn || 1;
    draft.value.messages = h.messages;
    draft.value.guidance = h.guidance;
    draft.value.ended = h.status === "ended";
    draft.value.started = new Date(h.started_at).getTime();
    await scrollToEnd();
  } catch (e) {
    error.value = errorText(e);
  } finally {
    loading.value = false;
  }
}
async function send() {
  if (loading.value || busy.value || props.closed || draft.value.ended) return;
  const result = await sendTurn(
    props.caseData.id,
    draft.value.session,
    (id) => {
      draft.value.session = id;
    },
  );
  if (result) {
    draft.value.guidance = result.guidance;
    await scrollToEnd();
  }
}
async function restart() {
  if (!confirm("重新开始本次问诊？已提交的成绩与记录会保留。")) return;
  draft.value = {
    session: "",
    started: Date.now(),
    messages: [],
    guidance: null,
    ended: false,
  };
  startTurn.value = 1;
  family.value = false;
  resetTurn();
  submitError.value = "";
  resetTime();
}
async function finish() {
  if (!draft.value.session || !draft.value.messages.length) return;
  if (!confirm("结束本次问诊并提交评分？")) return;
  await submit(
    { session_id: draft.value.session },
    () => {
      draft.value.ended = true;
      clear();
    },
    Math.max(0, Math.round((Date.now() - draft.value.started) / 1000)),
  );
}
onMounted(() => void restore());
onBeforeUnmount(() => clearInterval(timer));
onBeforeRouteLeave(() => {
  if (sending.value || busy.value) return false;
  return true;
});
</script>
<template>
  <div class="inquiry-session conversation-session">
    <details
      v-if="
        guidance?.feedback &&
        (!caseData.content.coachMode || caseData.content.coachMode === 'guided')
      "
      class="guidance"
    >
      <summary>
        <strong>练习引导</strong>
        <span class="guidance-preview">{{ guidance.feedback }}</span>
        <span class="guidance-toggle-label">查看建议</span>
      </summary>
      <div
        class="guidance-content"
        tabindex="0"
        aria-label="练习引导，可滚动查看"
      >
        <p>{{ guidance.feedback }}</p>
        <button
          v-for="(q, i) in guidance.next_questions || []"
          :key="i"
          :disabled="sending || busy || closed"
          @click="input = q"
        >
          {{ q }}
        </button>
        <p
          v-if="
            Array.isArray(guidance.missing_case_data) &&
            guidance.missing_case_data.length
          "
          class="guide-gap"
        >
          病例资料待补充：{{
            guidance.missing_case_data.join("；")
          }}。资料不足不代表问错了。
        </p>
      </div>
    </details>
    <section class="panel chat-panel">
      <div class="panel-title">
        <h2>{{ route.query.rehearse ? "自主重练" : "康复问诊" }}</h2>
        <label v-if="caseData.content.familyRole" class="check"
          ><input
            type="checkbox"
            v-model="family"
            :disabled="sending || loading"
          />问家属（{{ caseData.content.familyRole }}）</label
        >
        <span class="muted">已用时 {{ duration(seconds) }}</span>
      </div>
      <div class="practice-patient">
        <span class="avatar">{{
          String(caseData.patient.name || "患")[0]
        }}</span>
        <div>
          <strong>{{ patientSummary(caseData.patient) }}</strong>
          <span
            v-if="guidance?.mood"
            class="patient-mood"
            role="status"
            :class="{
              calm: ['平静', '放松', '稍有缓和'].includes(guidance.mood),
            }"
            >{{ guidance.mood }}</span
          >
          <p>{{ caseData.content.chief }}</p>
        </div>
        <RelationshipMeters
          v-if="guidance?.trust && guidance?.cooperation"
          :trust="guidance.trust"
          :cooperation="guidance.cooperation"
        />
        <span v-else class="muted" style="margin-left: auto">模拟患者</span>
      </div>
      <div ref="scroll" class="chat-messages" aria-live="polite">
        <p v-if="loading" class="muted">正在恢复问诊记录…</p>
        <div
          v-for="(m, i) in visibleMessages"
          :key="m.id || i"
          class="message"
          :class="{ user: m.role === 'user' }"
        >
          <span class="avatar">{{
            m.role === "user" ? "学" : m.role === "family" ? "家" : "患"
          }}</span>
          <div class="bubble" :data-index="i" tabindex="-1">
            {{ m.text
            }}<button
              type="button"
              class="text-button"
              v-if="m.role !== 'user'"
              @click="emit('note', m.text, i)"
            >
              摘录
            </button>
          </div>
        </div>
        <p
          v-if="!visibleMessages.length && !loading"
          class="muted"
          style="text-align: center; padding: 45px 15px"
        >
          先向患者打个招呼，介绍自己并说明本次问诊的目的。
        </p>
        <PatientTyping :family="family" v-if="sending" />
      </div>
      <p v-if="error || submitError" class="error" role="alert">
        {{ error || submitError }}
        <button
          v-if="draft.session"
          class="text-button"
          :disabled="sending || busy"
          @click="restore"
        >
          恢复会话
        </button>
      </p>
      <p v-if="draft.ended" class="notice">
        本次问诊已结束。可以查看学习记录，或重新问诊。
      </p>
      <form v-else class="chat-compose" @submit.prevent="send">
        <VoiceInput
          :disabled="sending || busy || loading || closed"
          @text="input += $event"
        />
        <textarea
          v-model="input"
          aria-label="问诊问题"
          placeholder="请输入您的问题…"
          :maxlength="family ? 1995 : 2000"
          :disabled="sending || busy || loading || closed"
          @keydown.enter.exact.prevent="send"
        /><button
          class="primary"
          :disabled="!input.trim() || sending || busy || loading || closed"
        >
          发送
        </button>
      </form>
      <div class="chat-actions">
        <button :disabled="sending || busy || loading" @click="restart">
          重新问诊</button
        ><button
          v-if="!draft.ended"
          :disabled="!canFinish || sending || busy || loading || closed"
          @click="finish"
        >
          {{ busy ? "正在评分，请稍候…" : "结束问诊并评分" }}
        </button>
      </div>
    </section>
  </div>
</template>
<style scoped>
.practice-patient .meters {
  margin-left: auto;
}
@media (max-width: 720px) {
  .practice-patient {
    flex-wrap: wrap;
    row-gap: 6px;
  }
  .practice-patient .meters {
    flex-basis: 100%;
  }
}
.bubble:focus {
  outline: 2px solid #3b82f6;
}
.bubble button {
  font-size: 12px;
  padding: 0 4px;
  margin-left: 7px;
}
.practice-patient strong {
  display: inline;
}
.patient-mood {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  margin-left: 8px;
  padding: 2px 8px;
  border-radius: 12px;
  background: #fff3df;
  color: #905014;
  font-size: 12px;
  font-weight: 600;
}
.patient-mood::before {
  content: "";
  width: 6px;
  height: 6px;
  background: currentColor;
  border-radius: 50%;
}
.patient-mood.calm {
  background: #e4f6ed;
  color: #116747;
}
</style>
