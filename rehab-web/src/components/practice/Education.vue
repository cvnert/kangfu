<script setup lang="ts">
import { ref, computed, nextTick, onMounted } from "vue";
import { useRoute, onBeforeRouteLeave, onBeforeRouteUpdate } from "vue-router";
import type { Case } from "../../core/types";
import { useDraft } from "../../core/draft";
import { useSubmission } from "../../core/practice";
import { api, errorText } from "../../core/api";
import { localId } from "../../core/format";
import {
  people,
  lastState,
  goalSummary,
  draftEducation,
  restoreDraft,
  type EducationSession,
  type Role,
} from "../../core/education";
import VoiceInput from "../VoiceInput.vue";
import AppSelect from "../AppSelect.vue";
import RelationshipMeters from "../RelationshipMeters.vue";
import EducationGoals from "../EducationGoals.vue";
import PatientTyping from "./PatientTyping.vue";
const props = defineProps<{ caseData: Case; closed?: boolean }>();
const route = useRoute();
const scope = {
  case_id: props.caseData.id,
  assignment_id: route.query.assignment || null,
};
const { draft, clear } = useDraft(
  `education.v3.${scope.case_id}.${route.query.revision || scope.assignment_id || "self"}`,
  draftEducation(),
);
const { busy, error, submit } = useSubmission(scope.case_id, "education");
const scroll = ref<HTMLElement>(),
  editor = ref<HTMLTextAreaElement>();
const session = ref<EducationSession>(),
  loading = ref(false),
  sending = ref(false);
const locked = computed(() => busy.value || loading.value || sending.value);
const disabled = computed(
  () => locked.value || props.closed || !!session.value?.submission,
);
const topic = computed(() => draft.value.topic);
const current = computed(() => session.value?.questions[topic.value]);
const role = computed(() => current.value?.role || "patient");
const turns = computed(() => session.value?.transcript || []);
const thread = computed(() =>
  turns.value.filter((t) => t.topic === topic.value),
);
const answered = computed(() => new Set(turns.value.map((t) => t.topic)));
const state = computed(() => lastState(turns.value, role.value));
const progress = computed(() => goalSummary(state.value));
const input = computed({
  get: () => draft.value.messages[topic.value] || "",
  set: (text: string) => {
    draft.value.messages[topic.value] = text;
  },
});
const topics = computed(
  () =>
    session.value?.questions
      .map((q, i) => ({
        label: (answered.value.has(i) ? "已交流 · " : "") + q.text,
        value: i,
        role: q.role,
      }))
      .filter((q) => q.role === role.value) || [],
);
const names = computed(() => ({
  ...people,
  family: props.caseData.content.familyRole || "家属",
}));
const lastTopics: Partial<Record<Role, number>> = {};
async function down() {
  await nextTick();
  if (scroll.value) scroll.value.scrollTop = scroll.value.scrollHeight;
}
function choose(index: number) {
  if (locked.value || index < 0) return;
  lastTopics[role.value] = topic.value;
  draft.value.topic = index;
  error.value = "";
  void down();
}
function switchRole(target: Role) {
  if (role.value === target || !session.value) return;
  choose(
    lastTopics[target] ??
      session.value.questions.findIndex((q) => q.role === target),
  );
}
async function open(reset = false) {
  if (locked.value || props.closed) return;
  loading.value = true;
  error.value = "";
  try {
    const result = await api<EducationSession>(
      "/v1/student/education/sessions" +
        (route.query.revision
          ? "?revision_id=" + encodeURIComponent(String(route.query.revision))
          : ""),
      "POST",
      { ...scope, session_id: reset ? "" : draft.value.session },
    );
    if (reset) {
      draft.value = draftEducation();
      delete lastTopics.patient;
      delete lastTopics.family;
    }
    restoreDraft(draft.value, result);
    session.value = result;
    if (draft.value.pending)
      error.value = "上一条消息还未确认送达，请检查后再次发送。";
    if (result.submission) {
      await nextTick();
      clear();
    }
  } catch (e) {
    error.value = errorText(e);
  } finally {
    loading.value = false;
    void down();
  }
}
function invite() {
  if (
    disabled.value ||
    (!state.value && !turns.value.some((t) => t.role === role.value))
  )
    return;
  const text =
    "为了看看我有没有讲清楚，您能用自己的话说说刚才讲的要点，以及回家后准备怎么做吗？";
  if (!input.value.includes(text))
    input.value += (input.value ? "\n" : "") + text;
  editor.value?.focus();
}
function enter(event: KeyboardEvent) {
  if (event.isComposing || event.keyCode === 229) return;
  event.preventDefault();
  void send();
}
async function send() {
  if (
    disabled.value ||
    !session.value ||
    !input.value.trim() ||
    input.value.length > 4000
  )
    return;
  const message = input.value.trim(),
    version = turns.value.length;
  const old = draft.value.pending;
  const pending =
    old &&
    old.message === message &&
    old.version === version &&
    old.topic === topic.value
      ? old
      : { request_id: localId("edu"), message, version, topic: topic.value };
  draft.value.pending = pending;
  error.value = "";
  sending.value = true;
  void down();
  try {
    const result = await api<EducationSession>(
      "/v1/student/education/messages" +
        (route.query.revision
          ? "?revision_id=" + encodeURIComponent(String(route.query.revision))
          : ""),
      "POST",
      { ...scope, session_id: draft.value.session, ...pending },
    );
    restoreDraft(draft.value, result);
    session.value = result;
  } catch (e) {
    error.value = errorText(e);
  } finally {
    sending.value = false;
    await down();
    editor.value?.focus();
  }
}
async function finish() {
  if (disabled.value || !session.value || !turns.value.length) return;
  const remaining = session.value.questions.length - answered.value.size;
  const unsent = Object.values(draft.value.messages).some((t) => t.trim());
  const note = [
    unsent ? "有未发送的文字，提交后将丢弃。" : "",
    remaining ? `还有 ${remaining} 个话题未交流。` : "",
  ].join("");
  if (!confirm(note + "结束宣教并提交当前对话评分？")) return;
  await submit(
    { session_id: session.value.id, version: turns.value.length },
    clear,
    Math.max(0, Math.round((Date.now() - draft.value.started) / 1000)),
  );
}
function restart() {
  if (confirm("重新开始宣教？当前未提交的对话将不再显示，已提交的成绩保留。"))
    void open(true);
}
onMounted(() => open());
onBeforeRouteLeave(() => !locked.value);
onBeforeRouteUpdate(() => !locked.value);
</script>
<template>
  <div class="education-session conversation-session">
    <section class="panel chat-panel">
      <p v-if="closed" class="notice">当前作业已截止，无法继续宣教。</p>
      <p v-else-if="loading" role="status">正在载入宣教对话…</p>
      <template v-else-if="session && current">
        <div class="edu-top">
          <div class="role-group" aria-label="宣教对象">
            <button
              v-for="(label, key) in people"
              :key="key"
              :disabled="locked"
              :aria-pressed="key === role"
              @click="switchRole(key)"
            >
              {{ label
              }}<span v-if="key === 'family' && names.family !== label">
                · {{ names.family }}</span
              >
            </button>
          </div>
          <div class="topics">
            <AppSelect
              label="宣教话题"
              :model-value="topic"
              :options="topics"
              :disabled="locked"
              @change="choose(Number($event))"
            />
          </div>
          <span class="count"
            >已交流 {{ answered.size }} /
            {{ session.questions.length }} 个话题</span
          >
        </div>
        <div v-if="session.goals" class="edu-track">
          <div class="readout">
            <span class="mood" v-if="state">{{ state.emotion.mood }}</span>
            <span
              title="根据对话估计当前理解程度，1 为理解较少，5 为理解充分。具体目标以复述结果为准。"
              class="understanding"
              >理解程度
              <strong>{{
                state ? state.understanding + " / 5" : "待交流"
              }}</strong></span
            >
            <RelationshipMeters
              v-if="state"
              :trust="state.trust"
              :cooperation="state.cooperation"
            />
            <span v-else class="muted hint"
              >交流后将显示对方的情绪、信任度和配合度</span
            >
          </div>
          <details class="progress-panel" @toggle="down">
            <summary>
              宣教目标
              <span
                >已讲解 {{ progress.explained }} / {{ session.goals.length }} ·
                已确认 {{ progress.confirmed }}</span
              ><b v-if="progress.confused">
                · {{ progress.confused }} 项存在误解</b
              >
            </summary>
            <EducationGoals :goals="session.goals" :state="state" />
          </details>
        </div>
        <div ref="scroll" class="chat-messages" aria-live="polite">
          <div class="message">
            <span class="avatar">{{ role === "family" ? "家" : "患" }}</span>
            <div class="bubble">
              <small>{{ names[role] }}</small>{{ current.text }}
            </div>
          </div>
          <template v-for="t in thread" :key="t.request_id">
            <div class="message user">
              <span class="avatar">学</span>
              <div class="bubble">{{ t.answer }}</div>
            </div>
            <div class="message">
              <span class="avatar">{{ role === "family" ? "家" : "患" }}</span>
              <div class="bubble">
                <small
                  >{{ names[role]
                  }}{{ t.teachBack ? " · 复述回应" : "" }}</small
                >{{ t.reply }}
              </div>
            </div>
          </template>
          <template v-if="sending">
            <div class="message user">
              <span class="avatar">学</span>
              <div class="bubble">{{ draft.pending?.message }}</div>
            </div>
            <PatientTyping :family="role === 'family'" />
          </template>
        </div>
        <RouterLink
          v-if="session.submission"
          :to="'/student/records/' + session.submission"
          >本次已提交，查看评分报告</RouterLink
        >
        <template v-else>
          <p v-if="error" role="alert" class="error">{{ error }}</p>
          <form class="chat-compose" @submit.prevent="send()">
            <VoiceInput
              :key="topic"
              :disabled="disabled"
              @text="input = (input + $event).slice(0, 4000)"
            />
            <textarea
              ref="editor"
              aria-label="宣教回答"
              maxlength="4000"
              :value="sending ? '' : input"
              @input="input = ($event.target as HTMLTextAreaElement).value"
              :placeholder="'向' + names[role] + '解释，或回应对方的疑问…'"
              :disabled="disabled"
              @keydown.enter.exact="enter"
            />
            <button
              class="primary"
              :disabled="disabled || !input.trim() || input.length > 4000"
            >
              {{ sending ? "回复中…" : "发送" }}
            </button>
          </form>
          <div class="chat-actions">
            <button
              class="teach"
              :disabled="
                disabled ||
                !turns.some((t) => t.role === role) ||
                input.length > 3900
              "
              title="在输入框中加入复述邀请，修改后发送"
              @click="invite"
            >
              邀请复述
            </button>
            <button :disabled="disabled" @click="restart">重新宣教</button>
            <button
              class="primary"
              :disabled="disabled || !turns.length"
              @click="finish"
            >
              {{ busy ? "正在评分…" : "结束宣教并评分" }}
            </button>
          </div>
        </template>
      </template>
      <div v-else>
        <p class="error" role="alert">{{ error }}</p>
        <button @click="open()">重试加载</button
        ><button v-if="draft.session" @click="restart">重新宣教</button>
      </div>
    </section>
  </div>
</template>
<style scoped>
.edu-top,
.role-group,
.readout {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px 16px;
}
.edu-top {
  padding-bottom: 12px;
}
.role-group {
  padding: 3px;
  background: #f0f3f9;
  border-radius: 9px;
  gap: 0;
}
.role-group button {
  font-size: 13px;
  min-height: 30px;
  padding: 5px 16px;
  background: transparent;
  border: none;
  color: #526481;
  max-width: 165px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.role-group button[aria-pressed="true"] {
  color: var(--blue);
  background: white;
  box-shadow: 0 1px 4px #163e7c1c;
  font-weight: 600;
}
.topics :deep(.app-select) {
  width: 100%;
}
.progress-panel :deep(.edu-goals) {
  max-height: min(19vh, 152px);
  overflow-y: auto;
}
.chat-messages {
  scroll-behavior: auto;
}
.chat-messages .message {
  margin-bottom: 14px;
}
.chat-messages .message:last-child {
  margin-bottom: 0;
}
.topics {
  flex: 1;
  min-width: 180px;
}
.count,
.edu-track {
  font-size: 12px;
  color: #566781;
}
.edu-track {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 9px 20px;
  background: #f6f8fc;
  border-radius: 9px;
  padding: 10px 14px;
}
.readout {
  gap: 6px 16px;
}
.mood {
  font-weight: 600;
  color: #2352a3;
}
.understanding strong {
  color: #146956;
  margin-left: 4px;
}
.progress-panel {
  flex: 1;
  min-width: max-content;
}
.progress-panel[open] {
  flex-basis: 100%;
  min-width: 0;
}
.progress-panel summary {
  cursor: pointer;
  color: #275bb5;
  font-weight: 600;
  text-align: right;
}
.progress-panel[open] summary {
  text-align: left;
}
.progress-panel summary span {
  font-weight: 400;
  margin-left: 6px;
}
.progress-panel b {
  color: #a24603;
}
.bubble small {
  display: block;
  color: #4f6789;
  font-size: 12px;
  font-weight: 600;
}
.bubble {
  overflow-wrap: anywhere;
}
.teach {
  margin-right: auto;
  color: var(--blue);
}
@media (max-width: 760px) {
  .edu-top {
    gap: 8px;
    padding-bottom: 8px;
  }
  .role-group button {
    padding: 4px 11px;
    max-width: 130px;
  }
  .topics {
    flex-basis: 100%;
    order: 3;
  }
  .count {
    margin-left: auto;
    font-size: 11px;
  }
  .edu-track {
    padding: 8px 10px;
    gap: 6px;
  }
  .progress-panel :deep(.edu-goals) {
    max-height: 88px;
  }
  .chat-messages {
    padding: 10px 0;
  }
  .chat-messages .bubble {
    padding: 8px 12px;
    line-height: 1.65;
  }
  .chat-messages .message {
    margin-bottom: 10px;
  }
  .hint {
    display: none;
  }
  .progress-panel {
    min-width: 0;
    flex-basis: 100%;
  }
  .progress-panel summary {
    text-align: left;
  }
  .readout {
    gap: 4px 12px;
  }
}
</style>
