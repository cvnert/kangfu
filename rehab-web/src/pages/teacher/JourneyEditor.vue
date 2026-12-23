<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useRoute } from "vue-router";
import { useTeacher } from "../../core/data";
import { api, errorText } from "../../core/api";
import type {
  JourneyDraft,
  JourneyTemplate,
  JourneyTask,
} from "../../core/journey";
import PageHead from "../../components/PageHead.vue";
const route = useRoute(),
  store = useTeacher(),
  caseID = String(route.params.id);
const item = computed(() => store.data.cases.find((c) => c.id === caseID));
const draft = ref<JourneyDraft>({ revision: 0, template: null, versions: [] }),
  form = ref<JourneyTemplate | null>(null),
  busy = ref(false),
  error = ref(""),
  saved = ref(""),
  reviewed = ref(false),
  source = ref("");
function task(): JourneyTask {
  return {
    id: "task_" + crypto.randomUUID().slice(0, 8),
    label: "",
    condition: "",
    initial: { alone: "", assisted: "" },
    reassessment: { alone: "", assisted: "" },
  };
}
function fresh(): JourneyTemplate {
  const c = item.value;
  return {
    patient: {
      name: String(c?.patient.name || ""),
      age: Number(c?.patient.age || 62),
      sex: c?.patient.sex === "女" ? "女" : "男",
      personality: String(c?.patient.personality || "焦虑型"),
    },
    opening: "",
    background: String(c?.content.present || c?.content.summary || ""),
    facts: [""],
    reassessment_day: 8,
    tasks: [task()],
  };
}
async function load() {
  busy.value = true;
  try {
    draft.value = await api<JourneyDraft>(
      `/v1/teacher/cases/${caseID}/journey`,
    );
    form.value = draft.value.template
      ? JSON.parse(JSON.stringify(draft.value.template))
      : fresh();
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
async function example() {
  if (form.value?.opening && !confirm("使用虚构示例替换当前未保存的阶段资料？"))
    return;
  busy.value = true;
  error.value = "";
  try {
    form.value = await api<JourneyTemplate>("/v1/teacher/journey-example");
    reviewed.value = false;
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
async function generate() {
  busy.value = true;
  error.value = "";
  try {
    form.value = await api<JourneyTemplate>(
      `/v1/teacher/cases/${caseID}/journey/generate`,
      "POST",
      { source_text: source.value },
    );
    reviewed.value = false;
    saved.value = "草稿已生成，请逐项核对固定事实和模拟变化。";
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
async function importFile(event: Event) {
  const input = event.target as HTMLInputElement,
    file = input.files?.[0];
  if (!file) return;
  error.value = "";
  try {
    if (file.size > 200000) throw new Error("文件请控制在200KB以内");
    const text = await file.text();
    if (file.name.toLowerCase().endsWith(".json")) {
      const value = JSON.parse(text);
      if (
        !value?.patient ||
        typeof value.patient !== "object" ||
        !Array.isArray(value.facts) ||
        !value.facts.every((f: unknown) => typeof f === "string") ||
        !Array.isArray(value.tasks) ||
        !value.tasks.length ||
        !value.tasks.every(
          (t: JourneyTask) =>
            t &&
            typeof t.id === "string" &&
            typeof t.label === "string" &&
            typeof t.condition === "string" &&
            t.initial &&
            t.reassessment &&
            [
              t.initial.alone,
              t.initial.assisted,
              t.reassessment.alone,
              t.reassessment.assisted,
            ].every((v) => typeof v === "string"),
        )
      )
        throw new Error("JSON结构不完整，请按阶段模板格式导入");
      form.value = value as JourneyTemplate;
      saved.value = "已读取JSON，保存时会验证结构。";
    } else {
      if (text.length > 6000) throw new Error("文本资料最多6000字");
      source.value = text;
      saved.value = "资料已载入，可生成阶段草稿后审核。";
    }
    reviewed.value = false;
  } catch (e) {
    error.value = errorText(e);
  }
  input.value = "";
}
async function save(publish = false) {
  if (!form.value) return;
  busy.value = true;
  error.value = "";
  saved.value = "";
  try {
    if (publish && !reviewed.value)
      throw new Error("请先确认已核对病例事实和阶段脚本");
    draft.value = await api<JourneyDraft>(
      `/v1/teacher/cases/${caseID}/journey`,
      "PUT",
      { revision: draft.value.revision, template: form.value },
    );
    if (publish) {
      await api(`/v1/teacher/cases/${caseID}/journey/publish`, "POST", {
        revision: draft.value.revision,
        reviewed: true,
      });
      draft.value = await api<JourneyDraft>(
        `/v1/teacher/cases/${caseID}/journey`,
      );
    }
    saved.value = publish ? "版本已冻结发布，可以下发给班级。" : "草稿已保存。";
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
onMounted(load);
</script>
<template>
  <PageHead
    title="连续康复实训配置"
    :description="item?.title || '病例阶段资料'"
    ><RouterLink class="button-link" :to="`/teacher/cases/${caseID}`"
      >返回病例</RouterLink
    ></PageHead
  >
  <p class="notice">
    本次训练包括问诊、初评和复评。发布版本会随作业固定，后续修改不影响学生已经开始的记录。
  </p>
  <p v-if="error" role="alert" class="error">{{ error }}</p>
  <p v-if="saved" role="status" class="success">{{ saved }}</p>
  <section class="panel form-stack">
    <h2>准备阶段资料</h2>
    <label
      >补充教学资料<textarea
        v-model="source"
        rows="3"
        maxlength="6000"
        placeholder="使用去除身份信息的教学资料，说明生活目标和计划观察的活动。"
      />
    </label>
    <div class="actions">
      <button :disabled="busy" @click="generate">
        {{ busy ? "处理中…" : "根据病例生成阶段草稿" }}</button
      ><button :disabled="busy" @click="example">载入张建国虚构示例</button
      ><label class="button-link"
        >导入 TXT / JSON<input
          type="file"
          accept=".txt,.json"
          :disabled="busy"
          @change="importFile"
      /></label>
    </div>
    <p class="muted">
      生成的阶段变化属于教学草稿。请核实已有病史，审核模拟表现后再发布。
    </p>
  </section>
  <form v-if="form" @submit.prevent="save(false)">
    <fieldset
      @input="reviewed = false"
      @click="reviewed = false"
      :disabled="busy"
      class="journey-fields"
    >
      <section class="panel form-grid">
        <label
          >患者姓名<input
            v-model="form.patient.name"
            required
            maxlength="80" /></label
        ><label
          >年龄<input
            v-model.number="form.patient.age"
            required
            type="number"
            min="0"
            max="120" /></label
        ><label
          >性别<select v-model="form.patient.sex">
            <option>男</option>
            <option>女</option>
          </select></label
        ><label
          >性格<select v-model="form.patient.personality">
            <option
              v-for="v in [
                '配合型',
                '焦虑型',
                '抵触型',
                '沉默型',
                '健谈型',
                '情绪低落型',
                '认知障碍模拟',
                '家属主导型',
              ]"
              :key="v"
            >
              {{ v }}
            </option>
          </select></label
        ><label class="full"
          >患者开场原话<textarea
            v-model="form.opening"
            required
            maxlength="500"
            rows="2"
          /></label
        ><label class="full"
          >固定病例背景<textarea
            v-model="form.background"
            required
            maxlength="6000"
            rows="4"
          /></label
        ><label
          >复评模拟日期（第几天）<input
            v-model.number="form.reassessment_day"
            type="number"
            min="2"
            max="365"
            required
        /></label>
      </section>
      <section class="panel form-stack">
        <h2>固定事实</h2>
        <p class="muted">
          填写病史、家庭支持、本人目标等固定事实。各阶段的活动能力在下方分别填写。
        </p>
        <div v-for="(_, i) in form.facts" :key="i" class="fact-row">
          <textarea
            v-model="form.facts[i]"
            required
            maxlength="2000"
            rows="2"
            :aria-label="`固定事实${i + 1}`"
          /><button
            type="button"
            :disabled="form.facts.length === 1"
            @click="form.facts.splice(i, 1)"
          >
            移除
          </button>
        </div>
        <button
          type="button"
          :disabled="form.facts.length >= 30"
          @click="form.facts.push('')"
        >
          增加事实
        </button>
      </section>
      <section
        v-for="(t, i) in form.tasks"
        :key="t.id"
        class="panel form-stack"
      >
        <div class="panel-title">
          <h2>观察活动 {{ i + 1 }}</h2>
          <button
            type="button"
            :disabled="form.tasks.length === 1"
            @click="form.tasks.splice(i, 1)"
          >
            移除活动
          </button>
        </div>
        <label
          >活动名称<input
            v-model="t.label"
            required
            maxlength="80"
            placeholder="例如扶杯子、扣扣子" /></label
        ><label
          >初评和复评共同的观察条件<textarea
            v-model="t.condition"
            required
            maxlength="1500"
            rows="2"
          />
        </label>
        <div class="phase-grid">
          <div>
            <h3>初次评定 · 第 1 天</h3>
            <label
              >独立完成时<textarea
                v-model="t.initial.alone"
                required
                maxlength="1500"
                rows="4"
              /></label
            ><label
              >有人协助时<textarea
                v-model="t.initial.assisted"
                required
                maxlength="1500"
                rows="4"
              />
            </label>
          </div>
          <div>
            <h3>阶段复评 · 第 {{ form.reassessment_day }} 天</h3>
            <label
              >独立完成时<textarea
                v-model="t.reassessment.alone"
                required
                maxlength="1500"
                rows="4"
              /></label
            ><label
              >有人协助时<textarea
                v-model="t.reassessment.assisted"
                required
                maxlength="1500"
                rows="4"
              />
            </label>
          </div>
        </div>
      </section>
      <button
        type="button"
        :disabled="form.tasks.length >= 10"
        @click="form.tasks.push(task())"
      >
        增加观察活动
      </button>
    </fieldset>
    <section class="panel form-stack">
      <label class="review-confirm"
        ><input
          v-model="reviewed"
          type="checkbox"
          :disabled="busy"
        />我已核对患者事实、观察条件及模拟变化，确认可用于本次教学</label
      >
      <div class="actions">
        <button :disabled="busy">保存草稿</button
        ><button
          type="button"
          class="green-button"
          :disabled="busy || !reviewed"
          @click="save(true)"
        >
          审核并发布版本
        </button>
      </div>
    </section>
  </form>
  <section v-if="draft.versions.length" class="panel">
    <h2>已发布版本</h2>
    <p v-for="v in draft.versions" :key="v.id">
      版本 {{ v.revision }} · {{ new Date(v.published_at).toLocaleString() }}
      <RouterLink
        class="button-link"
        :to="{
          path: '/teacher/assignments',
          query: { case: caseID, journey: v.id },
        }"
        >用此版本布置作业</RouterLink
      >
    </p>
    <p class="muted">基础病例需先发布，才可布置作业。</p>
  </section>
</template>
<style scoped>
.journey-fields {
  border: 0;
  padding: 0;
  min-width: 0;
}
.fact-row {
  display: flex;
  gap: 12px;
  align-items: start;
}
.fact-row textarea {
  flex: 1;
}
.phase-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 24px;
}
.phase-grid label {
  display: grid;
  gap: 8px;
  margin-top: 12px;
}
.review-confirm {
  display: flex;
  gap: 8px;
  align-items: center;
}
.review-confirm input {
  width: auto;
}
input[type="file"] {
  max-width: 230px;
  font-size: 12px;
}
@media (max-width: 750px) {
  .phase-grid {
    grid-template-columns: 1fr;
  }
}
</style>
