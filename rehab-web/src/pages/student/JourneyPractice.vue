<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from "vue";
import { useRoute } from "vue-router";
import { useAuth } from "../../core/auth";
import { useStudent } from "../../core/data";
import { api, ApiError, errorText } from "../../core/api";
import {
  journeyStages,
  type JourneyView,
  type JourneyOperation,
} from "../../core/journey";
import PageHead from "../../components/PageHead.vue";
import JourneyReport from "../../components/JourneyReport.vue";
import RelationshipMeters from "../../components/RelationshipMeters.vue";
const route = useRoute(),
  auth = useAuth(),
  store = useStudent(),
  view = ref<JourneyView | null>(null),
  busy = ref(false),
  error = ref(""),
  storageWarning = ref(""),
  chat = ref<HTMLElement>();
const message = ref(""),
  summary = ref(""),
  goal = ref(""),
  evidence = ref<string[]>([]),
  task = ref(""),
  reason = ref(""),
  interpretation = ref(""),
  plan = ref(""),
  pending = ref<JourneyOperation | null>(null);
const root = `kangfu.journey.${auth.user?.student_id || auth.user?.sub || auth.user?.id}.${route.params.assignmentID}`;
const writable = computed(
  () => !!view.value?.can_write && !busy.value && !pending.value,
);
const last = computed(() => view.value?.turns.at(-1));
const tasks = computed(
  () =>
    view.value?.tasks.filter(
      (t) =>
        view.value?.stage !== "reassessment" ||
        view.value.observations.some(
          (o) => o.stage === "assessment" && o.task === t.id,
        ),
    ) || [],
);
const currentObs = computed(
  () =>
    view.value?.observations.filter((o) => o.stage === view.value?.stage) || [],
);
const scene = computed(() =>
  view.value?.emotion.level! >= 2
    ? "angry"
    : view.value?.emotion.level! >= 1
      ? "concern"
      : "calm",
);
const wardImages = {
  "--ward-image": `url(${import.meta.env.BASE_URL}ward/ward.png)`,
  "--faces-image": `url(${import.meta.env.BASE_URL}ward/faces.png)`,
};
const sample = computed(
  () =>
    view.value?.patient.name === "张建国" &&
    view.value?.patient.age === 62 &&
    view.value?.patient.sex === "男",
);
function persist() {
  try {
    if (!view.value) return;
    localStorage.setItem(
      `${root}.${view.value.id}.${view.value.stage}`,
      JSON.stringify({
        message: message.value,
        summary: summary.value,
        goal: goal.value,
        evidence: evidence.value,
        task: task.value,
        reason: reason.value,
        interpretation: interpretation.value,
        plan: plan.value,
      }),
    );
    if (pending.value)
      localStorage.setItem(root + ".pending", JSON.stringify(pending.value));
    else localStorage.removeItem(root + ".pending");
  } catch {
    storageWarning.value =
      "浏览器无法保存本地草稿，请保持页面打开。已提交记录仍由服务器保存。";
  }
}
function restore() {
  try {
    const d = JSON.parse(
      localStorage.getItem(`${root}.${view.value!.id}.${view.value!.stage}`) ||
        "{}",
    );
    message.value = d.message || "";
    summary.value = d.summary || "";
    goal.value = d.goal || "";
    evidence.value = Array.isArray(d.evidence) ? d.evidence : [];
    task.value = d.task || "";
    reason.value = d.reason || "";
    interpretation.value = d.interpretation || "";
    plan.value = d.plan || "";
  } catch {}
}
watch(
  [
    message,
    summary,
    goal,
    evidence,
    task,
    reason,
    interpretation,
    plan,
    pending,
  ],
  persist,
  { deep: true, flush: "sync" },
);
async function scroll() {
  await nextTick();
  chat.value?.scrollTo({ top: chat.value.scrollHeight, behavior: "smooth" });
}
async function load() {
  busy.value = true;
  error.value = "";
  try {
    view.value = await api<JourneyView>("/v1/student/journeys", "POST", {
      assignment_id: String(route.params.assignmentID),
    });
    const draft = JSON.parse(localStorage.getItem(root + ".pending") || "null");
    restore();
    if (draft?.request_id && typeof draft.version === "number" && draft.command)
      pending.value = draft;
    await scroll();
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
async function command(value?: Record<string, unknown>) {
  if (!view.value || busy.value) return;
  if (!pending.value) {
    if (!value || !view.value.can_write) return;
    pending.value = {
      request_id: crypto.randomUUID(),
      version: view.value.version,
      command: value,
    };
  }
  persist();
  busy.value = true;
  error.value = "";
  await scroll();
  try {
    const operation = pending.value!,
      oldStage = view.value.stage;
    const updated = await api<JourneyView>(
      `/v1/student/journeys/${view.value.id}/commands`,
      "POST",
      operation,
    );
    pending.value = null;
    if (["talk", "cancel_rewrite"].includes(String(operation.command.action)))
      message.value = "";
    if (operation.command.action === "observe") reason.value = "";
    view.value = updated;
    evidence.value = evidence.value.filter((id) =>
      updated.turns.some((t) => t.id === id),
    );
    if (oldStage !== updated.stage) restore();
    if (operation.command.action === "rewind")
      message.value = updated.pending_rewrite?.message || "";
    persist();
    await scroll();
    void store.load(true).catch(() => {});
  } catch (e) {
    error.value = errorText(e);
    if (e instanceof ApiError && [403, 404, 409, 422].includes(e.status)) {
      // A rejected operation has no new server-side effects. Fetch current state before editing again.
      pending.value = null;
      try {
        view.value = await api(`/v1/student/journeys/${view.value.id}`);
      } catch {}
    }
  } finally {
    busy.value = false;
    persist();
  }
}
function advance() {
  if (
    !confirm(
      view.value?.stage === "reassessment"
        ? "完成本次训练并保存复盘？"
        : "保存本阶段记录并进入下一阶段？进入后本阶段对话将不能重练。",
    )
  )
    return;
  void command({
    action: "advance",
    summary: summary.value,
    goal: goal.value,
    evidence_ids: evidence.value,
    interpretation: interpretation.value,
    plan: plan.value,
  });
}
onMounted(load);
</script>
<template>
  <PageHead
    title="康复全周期实训"
    :description="
      view
        ? `${view.patient.name} · ${view.stage_name} · 模拟第 ${view.day} 天`
        : '正在进入病房'
    "
    ><RouterLink class="button-link" to="/student/journeys"
      >返回训练列表</RouterLink
    ></PageHead
  >
  <p v-if="error" class="error" role="alert">{{ error }}</p>
  <p v-if="storageWarning" class="notice">{{ storageWarning }}</p>
  <button v-if="!view && !busy" @click="load">重新进入</button>
  <template v-if="view">
    <ol class="journey-steps" aria-label="实训阶段">
      <li
        v-for="s in ['inquiry', 'assessment', 'reassessment', 'complete']"
        :key="s"
        :aria-current="view.stage === s ? 'step' : undefined"
        :class="{ active: view.stage === s }"
      >
        {{ journeyStages[s] }}
      </li>
    </ol>
    <p v-if="!view.can_write && view.stage !== 'complete'" class="notice">
      当前任务已截止、结束或不可继续提交，你仍可查看已保存记录。
    </p>
    <div v-if="pending" class="notice" role="status">
      {{
        busy
          ? "请求处理中，请稍候。"
          : "上次请求尚未确认，请重试以获取保存结果。"
      }}<button v-if="!busy" @click="command()">重试上次请求</button>
    </div>
    <div
      v-if="view.stage !== 'complete'"
      class="ward-layout"
      :style="wardImages"
    >
      <section class="ward-patient">
        <div
          v-if="sample"
          class="ward-scene"
          :class="scene"
          role="img"
          :aria-label="`患者当前心情${view.emotion.mood}`"
        >
          <span>橘子病房 · 虚构教学患者</span>
        </div>
        <div v-else class="generic-patient" aria-label="虚构患者">
          <span>床旁交流</span><strong>{{ view.patient.name }}</strong>
          <p>{{ view.patient.age }} 岁 · {{ view.patient.sex }}</p>
        </div>
        <div class="patient-info">
          <h2>
            {{ view.patient.name }} <small>{{ view.patient.age }} 岁</small>
          </h2>
          <p class="patient-quote">{{ last?.reply || view.opening }}</p>
          <p>心情 · {{ view.emotion.mood }}</p>
          <RelationshipMeters
            :trust="view.relationship.trust"
            :cooperation="view.relationship.cooperation"
          />
          <p v-if="view.relationship.pending" class="concern-note">
            患者正在关心　{{ view.relationship.pending }}
          </p>
        </div>
      </section>
      <section class="ward-chat">
        <div ref="chat" class="chat-history" aria-label="对话记录">
          <p class="bubble">{{ view.opening }}</p>
          <article v-for="(t, i) in view.turns" :key="t.id">
            <small>{{ journeyStages[t.stage] }} · 第 {{ i + 1 }} 轮</small>
            <p class="bubble mine">{{ t.message }}</p>
            <p class="bubble">{{ t.reply }}</p>
            <details>
              <summary>沟通反馈 · {{ t.reaction.mood }}</summary>
              <p>{{ t.reaction.reason }}</p>
              <p v-if="t.reaction.concern">
                患者疑问　{{ t.reaction.concern }}<br />回应情况　{{
                  t.reaction.response
                }}
              </p>
              <p>{{ t.guidance?.feedback }}</p>
            </details>
            <button
              v-if="t.stage === view.stage && !view.pending_rewrite"
              class="rephrase"
              :disabled="!writable"
              @click="command({ action: 'rewind', turn_id: t.id })"
            >
              换个说法
            </button>
          </article>
          <template v-if="pending?.command.action === 'talk'"
            ><p class="bubble mine pending">{{ pending.command.message }}</p>
            <p class="bubble loading" role="status">
              {{ busy ? "患者正在回答…" : "回答尚未确认，可重试上次请求。" }}
            </p></template
          >
        </div>
        <div v-if="view.pending_rewrite" class="notice">
          正在重练原句“{{ view.pending_rewrite.message }}”，原回复“{{
            view.pending_rewrite.reply
          }}”。<button
            :disabled="!writable"
            @click="command({ action: 'cancel_rewrite' })"
          >
            取消重练
          </button>
        </div>
        <form
          class="message-form"
          @submit.prevent="command({ action: 'talk', message })"
        >
          <label for="journey-message">与患者交流</label
          ><textarea
            id="journey-message"
            v-model="message"
            :disabled="!writable"
            maxlength="2000"
            rows="3"
            placeholder="可以沿着患者刚才的话继续追问…"
          /><button class="primary" :disabled="!writable || !message.trim()">
            {{ busy ? "正在处理…" : "发送" }}
          </button>
        </form>
      </section>
    </div>
    <form
      v-if="view.stage !== 'complete'"
      class="panel form-stack stage-form"
      @submit.prevent="advance"
    >
      <h2>{{ view.stage_name }}记录</h2>
      <p class="muted">填写你的判断和依据，阶段记录会延续到复评和教师复核。</p>
      <fieldset
        :disabled="!writable || !!view.pending_rewrite"
        class="stage-fields"
      >
        <template v-if="view.stage === 'inquiry'"
          ><label
            >生活困难与已获信息<textarea
              v-model="summary"
              required
              maxlength="3000"
              rows="3"
            /></label
          ><label
            >患者本人的目标<textarea
              v-model="goal"
              required
              maxlength="3000"
              rows="2"
            />
          </label>
          <div>
            <h3>选择作为依据的对话</h3>
            <p v-if="!view.turns.length">请先与患者交流。</p>
            <label
              v-for="(t, i) in view.turns"
              :key="t.id"
              class="evidence-choice"
              ><input v-model="evidence" type="checkbox" :value="t.id" />第
              {{ i + 1 }} 轮 · {{ t.reply }}</label
            >
          </div></template
        >
        <template v-else
          ><div v-if="view.notes.inquiry" class="prior-note">
            <h3>前阶段记录</h3>
            <p>生活困难　{{ view.notes.inquiry.summary }}</p>
            <p>本人目标　{{ view.notes.inquiry.goal }}</p>
            <template v-if="view.stage === 'reassessment'"
              ><p>初评解释　{{ view.notes.assessment?.interpretation }}</p>
              <p>原计划　{{ view.notes.assessment?.plan }}</p></template
            >
          </div>
          <label
            >选择观察活动<select v-model="task">
              <option value="">请选择</option>
              <option v-for="t in tasks" :key="t.id" :value="t.id">
                {{ t.label }}
              </option>
            </select></label
          ><label
            >选择理由<textarea
              v-model="reason"
              rows="2"
              maxlength="1500"
            /></label
          ><button
            type="button"
            :disabled="!task || !reason.trim()"
            @click="command({ action: 'observe', task, reason })"
          >
            记录模拟观察
          </button>
          <p class="muted">观察结果按教师审核的教学情境呈现。</p>
          <article v-for="o in currentObs" :key="o.id" class="observation">
            <h3>{{ o.label }}</h3>
            <p>条件　{{ o.condition }}</p>
            <p>独立时　{{ o.alone }}</p>
            <p>协助时　{{ o.assisted }}</p>
            <p v-if="o.baseline_id">
              初评独立时　{{
                view.observations.find((b) => b.id === o.baseline_id)?.alone
              }}<br />初评协助时　{{
                view.observations.find((b) => b.id === o.baseline_id)?.assisted
              }}
            </p>
          </article>
          <label
            >{{
              view.stage === "reassessment"
                ? "前后变化的解释"
                : "初评结果的解释"
            }}<textarea
              v-model="interpretation"
              required
              rows="3"
              maxlength="3000"
            /></label
          ><label
            >{{
              view.stage === "reassessment"
                ? "调整计划及理由"
                : "初步计划及理由"
            }}<textarea
              v-model="plan"
              required
              rows="3"
              maxlength="3000"
            /></label
        ></template>
        <button class="primary">
          {{
            view.stage === "reassessment"
              ? "完成训练并保存复盘"
              : "保存并进入下一阶段"
          }}
        </button>
      </fieldset>
    </form>
    <section class="panel"><JourneyReport :view="view" /></section>
  </template>
</template>
<style scoped>
.journey-steps {
  display: flex;
  gap: 10px;
  list-style: none;
  padding: 0;
  flex-wrap: wrap;
}
.journey-steps li {
  padding: 10px 18px;
  border-radius: 24px;
  background: #f4eee1;
  color: #7a603e;
}
.journey-steps .active {
  background: #f5ac42;
  color: #38280d;
  font-weight: 700;
}
.ward-layout {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 22px;
  margin: 24px 0;
}
.ward-patient,
.ward-chat {
  background: #fffaf0;
  border: 1px solid #d7bf94;
  border-radius: 20px;
  overflow: hidden;
}
.ward-scene {
  aspect-ratio: 1.5;
  background: var(--ward-image) center/100% 100%;
  position: relative;
}
.ward-scene.concern,
.ward-scene.concern {
  background-position: center top;
}
.ward-scene.angry {
  background-image: var(--faces-image);
  background-size: 100% 200.8%;
}
.ward-scene.concern {
  background-position: center top;
}
.ward-scene.angry {
  background-position: center bottom;
}
.ward-scene span {
  position: absolute;
  left: 12px;
  top: 12px;
  background: #fffae8d9;
  border-radius: 16px;
  padding: 7px 12px;
  font-size: 12px;
}
.patient-info {
  padding: 20px;
}
.patient-info small {
  font-weight: 400;
  font-size: 14px;
}
.patient-quote {
  line-height: 1.8;
  white-space: pre-wrap;
}
.concern-note {
  background: #fbe7b6;
  border-radius: 10px;
  padding: 12px;
  font-size: 13px;
}
.generic-patient {
  min-height: 250px;
  background: linear-gradient(130deg, #ffefbd, #e5f1df);
  display: grid;
  place-content: center;
  text-align: center;
  gap: 18px;
}
.generic-patient strong {
  font-size: 30px;
}
.ward-chat {
  padding: 18px;
  display: flex;
  flex-direction: column;
}
.chat-history {
  height: 380px;
  overflow: auto;
  flex: 1;
  min-height: 300px;
  max-height: 560px;
  padding: 0 5px 10px;
  overflow-wrap: anywhere;
}
.chat-history article {
  margin-top: 16px;
}
.chat-history small {
  font-size: 11px;
  color: #856947;
}
.bubble {
  width: fit-content;
  max-width: 95%;
  background: white;
  padding: 12px 14px;
  border: 1px solid #d8c5a7;
  border-radius: 4px 14px 14px;
  white-space: pre-wrap;
  line-height: 1.7;
  margin: 8px 0;
}
.bubble.mine {
  margin-left: auto;
  background: #d7eedd;
  border-color: #abc7b4;
  border-radius: 14px 4px 14px 14px;
}
.pending {
  opacity: 0.75;
}
.chat-history details {
  font-size: 12px;
  color: #736047;
  line-height: 1.6;
}
.rephrase {
  padding: 4px 8px;
  font-size: 12px;
  margin-top: 6px;
}
.message-form {
  display: grid;
  gap: 10px;
  border-top: 1px dashed #d6ba90;
  padding-top: 14px;
}
.message-form button {
  justify-self: end;
}
.stage-fields {
  border: 0;
  padding: 0;
  display: grid;
  gap: 18px;
}
.stage-fields label {
  display: grid;
  gap: 8px;
}
.stage-fields .evidence-choice {
  display: flex;
  align-items: start;
  line-height: 1.6;
}
.evidence-choice input {
  width: auto;
  margin-top: 4px;
}
.prior-note,
.observation {
  background: #f6f8f6;
  border-radius: 10px;
  padding: 16px;
  white-space: pre-wrap;
  line-height: 1.7;
}
.stage-fields button {
  justify-self: start;
}
@media (max-width: 850px) {
  .ward-layout {
    grid-template-columns: 1fr;
  }
  .ward-scene {
    max-height: 330px;
  }
  .chat-history {
    height: 340px;
    flex: none;
  }
}
</style>
