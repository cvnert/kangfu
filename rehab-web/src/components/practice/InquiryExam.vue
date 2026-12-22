<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { onBeforeRouteLeave, useRouter } from "vue-router";
import { api, errorText } from "../../core/api";
import { useStudent } from "../../core/data";
import { duration } from "../../core/format";
import { patientSummary } from "../../core/patient";
import type { Assignment, Case, Message } from "../../core/types";
import VoiceInput from "../VoiceInput.vue";
import PatientTyping from "./PatientTyping.vue";
import { useInquiryTurn } from "../../core/inquiryTurn";

interface Attempt {
  state: "ready" | "active" | "expired" | "handed" | "submitted" | "closed";
  session_id?: string;
  expires_at?: string;
  server_time: string;
  submission_id?: string;
}

const props = defineProps<{ assignment: Assignment; caseData?: Case }>();
const store = useStudent();
const router = useRouter();
const attempt = ref<Attempt>();
const messages = ref<Message[]>([]);
const {
  input,
  family,
  sending,
  error,
  scroll,
  scrollToEnd,
  sendTurn,
  visibleMessages,
} = useInquiryTurn(() => messages.value);
const loading = ref(false);

const grading = ref(false);
const attemptedHandIn = ref(false);
const now = ref(performance.now());
const due = ref(0);
const seconds = computed(() =>
  Math.max(0, Math.ceil((due.value - now.value) / 1000)),
);
const writable = computed(
  () =>
    attempt.value?.state === "active" &&
    seconds.value > 0 &&
    !attemptedHandIn.value,
);
const endpoint = `/v1/student/assignments/${encodeURIComponent(props.assignment.id)}/exam-attempt`;
let mounted = true;

async function restore(start = false) {
  if (loading.value || sending.value || grading.value) return;
  loading.value = true;
  error.value = "";
  try {
    const current = await api<Attempt>(endpoint, start ? "POST" : "GET");
    if (!mounted) return;
    now.value = performance.now();
    due.value =
      now.value +
      (Date.parse(current.expires_at ?? "") - Date.parse(current.server_time) ||
        0);
    attempt.value = current;
    attemptedHandIn.value = current.state === "handed";
    if (current.session_id && current.state !== "submitted") {
      const history = await api<{ messages: Message[] }>(
        `/v1/student/inquiry/sessions/${current.session_id}`,
      );
      messages.value = history.messages;
      await scrollToEnd();
    }
  } catch (failure) {
    error.value = errorText(failure);
  } finally {
    loading.value = false;
  }
}

async function send() {
  const session = attempt.value?.session_id;
  if (!session || !writable.value || loading.value || grading.value) return;
  await sendTurn(props.assignment.case_id, session);
}

async function handIn(automatic = false) {
  const session = attempt.value?.session_id;
  if (!session || grading.value || sending.value || loading.value) return;
  if (
    !automatic &&
    writable.value &&
    !window.confirm("确定交卷？交卷后不能继续问诊。")
  )
    return;
  attemptedHandIn.value = true;
  grading.value = true;
  error.value = "";
  try {
    const result = await api<{ id: string }>("/v1/submissions", "POST", {
      case_id: props.assignment.case_id,
      assignment_id: props.assignment.id,
      module: "inquiry",
      payload: { session_id: session },
      elapsed_seconds: 0,
    });
    attempt.value = {
      ...attempt.value!,
      state: "submitted",
      submission_id: result.id,
    };
    await store.load(true);
    grading.value = false;
    await router.push(`/student/records/${result.id}`);
  } catch (failure) {
    error.value = errorText(failure);
  } finally {
    grading.value = false;
  }
}

const timer = setInterval(() => {
  now.value = performance.now();
  if (
    (attempt.value?.state === "expired" ||
      (attempt.value?.state === "active" && seconds.value === 0)) &&
    !attemptedHandIn.value
  )
    void handIn(true);
}, 250);
onMounted(() => void restore());
onBeforeUnmount(() => {
  mounted = false;
  clearInterval(timer);
});
onBeforeRouteLeave(() => !sending.value && !grading.value);
</script>

<template>
  <div class="conversation-page">
    <div class="practice-toolbar">
      <RouterLink
        class="button-link"
        :to="{ path: '/student/cases', query: { tab: 'assignments' } }"
      >
        返回作业列表
      </RouterLink>
      <strong>{{ assignment.title }}</strong>
    </div>
    <section
      class="panel chat-panel exam-station"
      :aria-busy="loading || grading"
    >
      <div class="panel-title">
        <h2>问诊考站</h2>
        <label v-if="caseData?.content.familyRole && writable" class="check"
          ><input
            v-model="family"
            type="checkbox"
            :disabled="sending"
          />问家属（{{ caseData.content.familyRole }}）</label
        >
        <strong
          v-if="attempt?.state === 'active' && !attemptedHandIn"
          class="exam-timer"
          role="timer"
        >
          剩余 {{ duration(seconds) }}
        </strong>
      </div>
      <p v-if="error" class="error" role="alert">{{ error }}</p>
      <p v-if="loading" role="status">正在读取考站…</p>
      <template v-else-if="attempt?.state === 'ready'">
        <p>
          确认后开始计时，限时
          {{ assignment.exam_minutes }}
          分钟。每人一次，刷新或离开页面后计时继续。
        </p>
        <p>请向模拟患者提问。交卷后可查看评分和解析。</p>
        <div class="exam-actions">
          <button class="primary" @click="restore(true)">
            确认进站并开始计时
          </button>
        </div>
      </template>
      <p v-else-if="attempt?.state === 'closed'" class="notice">
        考站已结束，当前无法进站。
      </p>
      <div v-else-if="attempt?.state === 'submitted'" class="exam-actions">
        <RouterLink
          class="button-link primary"
          :to="`/student/records/${attempt.submission_id}`"
          >查看成绩</RouterLink
        >
      </div>
      <template v-else-if="attempt?.session_id">
        <div v-if="caseData" class="practice-patient">
          <div>
            <strong>{{ patientSummary(caseData.patient) }}</strong>
            <p>{{ caseData.content.chief }}</p>
          </div>
        </div>
        <div ref="scroll" class="chat-messages" aria-live="polite">
          <div
            v-for="(message, index) in visibleMessages"
            :key="message.id || index"
            class="message"
            :class="{ user: message.role === 'user' }"
          >
            <span class="avatar">{{
              message.role === "user"
                ? "学"
                : message.role === "family"
                  ? "家"
                  : "患"
            }}</span>
            <div class="bubble">{{ message.text }}</div>
          </div>
          <PatientTyping :family="family" v-if="sending" />
        </div>
        <form v-if="writable" class="chat-compose" @submit.prevent="send">
          <VoiceInput :disabled="sending || grading" @text="input += $event" />
          <textarea
            v-model="input"
            aria-label="问诊问题"
            placeholder="请输入您的问题…"
            :maxlength="family ? 1995 : 2000"
            :disabled="sending || grading"
            @keydown.enter.exact.prevent="send"
          />
          <button
            class="primary"
            :disabled="!input.trim() || sending || grading"
          >
            发送
          </button>
        </form>
        <div class="exam-actions">
          <p v-if="grading" class="muted" role="status">正在交卷并评分…</p>
          <p v-else-if="attemptedHandIn || attempt.state === 'handed'">
            可重试交卷，已保存的问诊记录会保留。
          </p>
          <p v-else-if="!writable">作答时间已结束，请提交已保存的问诊记录。</p>
          <button
            class="primary"
            :disabled="sending || grading"
            @click="handIn()"
          >
            {{ attemptedHandIn ? "重试交卷" : "交卷" }}
          </button>
        </div>
      </template>
      <div v-if="error && !grading" class="exam-actions">
        <button :disabled="sending || loading" @click="restore()">
          刷新考站状态
        </button>
      </div>
    </section>
  </div>
</template>

<style scoped>
.exam-station {
  width: min(100%, 1000px);
  margin-inline: auto;
  min-height: 0;
}
.exam-actions {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px 16px;
  margin-top: 12px;
}
.exam-timer {
  color: #225ab4;
  font-variant-numeric: tabular-nums;
}
</style>
