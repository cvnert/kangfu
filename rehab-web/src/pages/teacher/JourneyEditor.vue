<script setup lang="ts">
import { computed, onMounted, onBeforeUnmount, ref, watch } from "vue";
import { useRoute } from "vue-router";
import { useTeacher } from "../../core/data";
import { api, errorText } from "../../core/api";
import type {
  JourneyDraft,
  JourneyTemplate,
  JourneyTask,
} from "../../core/journey";
import ElMessage, {
  type MessageHandler,
} from "element-plus/es/components/message/index";
import "element-plus/es/components/message/style/css";
import { personalityOptions } from "../../core/patient";
import { parseJourneyTemplate } from "../../core/journeyImport";
import AppSelect from "../../components/AppSelect.vue";
import PageHead from "../../components/PageHead.vue";
const route = useRoute(),
  store = useTeacher(),
  caseID = String(route.params.id);
const item = computed(() => store.data.cases.find((c) => c.id === caseID));
const draft = ref<JourneyDraft>({ revision: 0, template: null, versions: [] }),
  form = ref<JourneyTemplate | null>(null),
  action = ref(""),
  busy = computed(() => !!action.value),
  loadError = ref(""),
  reviewed = ref(false),
  source = ref(""),
  editor = ref<HTMLFormElement>(),
  invalid = ref<{
    field: HTMLInputElement | HTMLTextAreaElement;
    message: string;
  }>(),
  fileInput = ref<HTMLInputElement>();
let active = true;
let toast: MessageHandler | undefined;
function notify(message: string, type: "success" | "error" = "success") {
  if (!active) return;
  toast?.close();
  toast = ElMessage({
    message,
    type,
    showClose: true,
    customClass: "journey-toast",
    duration: type === "error" ? 5200 : 3000,
    offset: window.matchMedia("(max-width: 760px)").matches ? 110 : 76,
  });
}
onBeforeUnmount(() => {
  active = false;
  toast?.close();
});
watch(
  form,
  () => {
    reviewed.value = false;
    if (invalid.value) {
      invalid.value.field.removeAttribute("aria-invalid");
      invalid.value.field.removeAttribute("aria-describedby");
      invalid.value = undefined;
      toast?.close();
    }
  },
  { deep: true },
);

function validate(element: HTMLFormElement) {
  const fields = element.querySelectorAll<
    HTMLInputElement | HTMLTextAreaElement
  >("input[required], textarea[required]");
  for (const field of fields) {
    const name =
      field.getAttribute("aria-label") ||
      field.labels?.[0]?.firstChild?.textContent?.trim();
    let message = "";
    if (
      field instanceof HTMLInputElement &&
      field.type === "number" &&
      !field.validity.valid
    )
      message = `${name}请填写 ${field.min} 至 ${field.max} 之间的整数`;
    else if (!field.value.trim()) message = `请填写${name}`;
    else if (
      field.maxLength > 0 &&
      Array.from(field.value.trim()).length > field.maxLength
    )
      message = `${name}不能超过 ${field.maxLength} 字`;
    if (message) {
      invalid.value = { field, message };
      field.setAttribute("aria-invalid", "true");
      field.setAttribute("aria-describedby", "journey-field-error");
      field.focus({ preventScroll: true });
      field.scrollIntoView({ block: "center" });
      notify(message, "error");
      return false;
    }
  }
  return true;
}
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
      age: Number(c?.patient.age ?? 62),
      sex: c?.patient.sex === "女" ? "女" : "男",
      personality:
        personalityOptions.find((o) => o.value === c?.patient.personality)
          ?.value ?? "焦虑型",
    },
    opening: "",
    background: String(c?.content.present || c?.content.summary || ""),
    facts: [""],
    reassessment_day: 8,
    tasks: [task()],
  };
}
async function run(name: string, work: () => Promise<void>) {
  if (busy.value) return;
  toast?.close();
  action.value = name;
  try {
    await work();
  } catch (e) {
    const message = errorText(e);
    if (name === "load") loadError.value = message;
    notify(message, "error");
  } finally {
    action.value = "";
  }
}
const path = `/v1/teacher/cases/${caseID}/journey`;
function load() {
  return run("load", async () => {
    loadError.value = "";
    draft.value = await api<JourneyDraft>(path);
    form.value = draft.value.template
      ? JSON.parse(JSON.stringify(draft.value.template))
      : fresh();
  });
}
function example() {
  if (form.value?.opening && !confirm("使用虚构示例替换当前未保存的阶段资料？"))
    return;
  return run("example", async () => {
    form.value = await api<JourneyTemplate>("/v1/teacher/journey-example");
    notify("已载入张建国虚构示例，请核对后保存。");
  });
}
function generate() {
  return run("generate", async () => {
    form.value = await api<JourneyTemplate>(`${path}/generate`, "POST", {
      source_text: source.value,
    });
    notify("草稿已生成，请逐项核对固定事实和模拟变化。");
  });
}
function importFile(event: Event) {
  const input = event.target as HTMLInputElement,
    file = input.files?.[0];
  if (!file) return;
  input.value = "";
  return run("import", async () => {
    if (file.size > 200000) throw new Error("文件请控制在200KB以内");
    const text = await file.text();
    if (/\.json$/i.test(file.name)) {
      form.value = parseJourneyTemplate(text);
      notify("已读取JSON，保存时会验证结构。");
    } else {
      if (!/\.txt$/i.test(file.name))
        throw new Error("请选择 TXT 或 JSON 文件");
      if (!text.trim()) throw new Error("文本资料为空，请选择有内容的文件");
      if (text.length > 6000) throw new Error("文本资料最多6000字");
      source.value = text;
      reviewed.value = false;
      notify("资料已载入，可生成阶段草稿后审核。");
    }
  });
}
function save(publish = false) {
  if (busy.value || !form.value || !editor.value || !validate(editor.value))
    return;
  return run(publish ? "publish" : "save", async () => {
    if (publish && !reviewed.value)
      throw new Error("请先确认已核对病例事实和阶段脚本");
    draft.value = await api<JourneyDraft>(path, "PUT", {
      revision: draft.value.revision,
      template: form.value,
    });
    if (!publish) return notify("草稿已保存。");
    await api(`${path}/publish`, "POST", {
      revision: draft.value.revision,
      reviewed: true,
    });
    reviewed.value = false;
    try {
      draft.value = await api<JourneyDraft>(path);
      notify("版本已冻结发布，可以下发给班级。");
    } catch {
      notify("发布已成功，版本列表加载失败，请刷新页面查看。", "error");
    }
  });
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
    训练包含问诊、初评和复评。作业使用发布时的版本，后续修改不会影响学生已有的记录。
  </p>
  <div v-if="loadError" class="error load-error">
    {{ loadError }} <button @click="load">重新加载</button>
  </div>
  <p v-else-if="!form" class="loading" role="status">正在加载阶段资料…</p>
  <template v-if="form">
    <section class="panel form-stack">
      <h2 class="section-title">准备阶段资料</h2>
      <label
        >补充教学资料<textarea
          v-model="source"
          :disabled="busy"
          rows="3"
          maxlength="6000"
          placeholder="使用去除身份信息的教学资料，说明生活目标和计划观察的活动。"
        />
      </label>
      <div class="actions source-actions">
        <button class="primary" :disabled="busy" @click="generate">
          {{ action === "generate" ? "正在生成…" : "根据病例生成阶段草稿" }}
        </button>
        <button :disabled="busy" @click="example">
          {{ action === "example" ? "正在载入…" : "载入张建国虚构示例" }}
        </button>
        <button :disabled="busy" @click="fileInput?.click()">
          {{ action === "import" ? "正在导入…" : "导入 TXT / JSON" }}
        </button>
        <input
          ref="fileInput"
          type="file"
          hidden
          accept=".txt,.json"
          :disabled="busy"
          @change="importFile"
        />
      </div>
      <p class="muted">
        生成的阶段变化属于教学草稿。请核实已有病史，审核模拟表现后再发布。
      </p>
    </section>
    <Teleport
      v-if="invalid?.field.parentElement"
      :to="invalid.field.parentElement"
    >
      <small id="journey-field-error">{{ invalid.message }}</small>
    </Teleport>
    <form ref="editor" novalidate @submit.prevent="save(false)">
      <fieldset :disabled="busy" class="journey-fields">
        <section class="panel form-grid">
          <h2 class="section-title full">患者资料</h2>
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
            >性别<AppSelect
              v-model="form.patient.sex"
              label="性别"
              :disabled="busy"
              :options="[
                { label: '男', value: '男' },
                { label: '女', value: '女' },
              ]" /></label
          ><label
            >性格<AppSelect
              v-model="form.patient.personality"
              label="性格"
              :disabled="busy"
              :options="personalityOptions" /></label
          ><label
            >复评模拟日期（第几天）<input
              v-model.number="form.reassessment_day"
              type="number"
              min="2"
              max="365"
              required /></label
          ><label class="full"
            >患者开场原话<textarea
              v-model="form.opening"
              placeholder="填写患者在问诊开始时说的第一句话"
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
            />
          </label>
        </section>
        <section class="panel form-stack">
          <h2 class="section-title">固定事实</h2>
          <p class="muted">
            填写病史、家庭支持、本人目标等固定事实。各阶段的活动能力在下方分别填写。
          </p>
          <div v-for="(_, i) in form.facts" :key="i" class="fact-row">
            <label
              >固定事实 {{ i + 1
              }}<textarea
                v-model="form.facts[i]"
                required
                maxlength="2000"
                rows="2"
                :aria-label="`固定事实${i + 1}`"
              /></label
            ><button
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
              :aria-label="`观察活动 ${i + 1} 的活动名称`"
              required
              maxlength="80"
              placeholder="例如扶杯子、扣扣子" /></label
          ><label
            >初评和复评共同的观察条件<textarea
              v-model="t.condition"
              :aria-label="`观察活动 ${i + 1} 的观察条件`"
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
                  :aria-label="`观察活动 ${i + 1} 的初评独立完成时的表现`"
                  required
                  maxlength="1500"
                  rows="4"
                /></label
              ><label
                >有人协助时<textarea
                  v-model="t.initial.assisted"
                  :aria-label="`观察活动 ${i + 1} 的初评有人协助时的表现`"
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
                  :aria-label="`观察活动 ${i + 1} 的复评独立完成时的表现`"
                  required
                  maxlength="1500"
                  rows="4"
                /></label
              ><label
                >有人协助时<textarea
                  v-model="t.reassessment.assisted"
                  :aria-label="`观察活动 ${i + 1} 的复评有人协助时的表现`"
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
      <section class="panel review-panel">
        <label class="review-confirm"
          ><input v-model="reviewed" type="checkbox" :disabled="busy" /><span
            >我已核对患者事实、观察条件及模拟变化，确认可用于本次教学</span
          ></label
        >
        <div class="actions">
          <button type="submit" :disabled="busy">
            {{ action === "save" ? "保存中…" : "保存草稿" }}</button><button
            type="button"
            class="green-button"
            :disabled="busy || !reviewed"
            @click="save(true)"
          >
            {{ action === "publish" ? "发布中…" : "审核并发布版本" }}
          </button>
        </div>
      </section>
    </form>
    <section v-if="draft.versions.length" class="panel">
      <h2 class="section-title">已发布版本</h2>
      <p class="version-row" v-for="v in draft.versions" :key="v.id">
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
</template>
<style scoped>
:global(.journey-toast.el-message) {
  border-radius: 10px;
  box-shadow: 0 4px 18px #17376420;
  overflow-wrap: anywhere;
}
.notice,
.load-error {
  margin-bottom: 18px;
}
.form-stack,
.form-grid {
  gap: 16px;
}
.muted {
  color: #60738c;
}
label {
  min-width: 0;
}
.source-actions + p {
  margin-top: -6px;
}
.source-actions button,
.review-panel button {
  min-height: 40px;
}
.journey-fields {
  border: 0;
  padding: 0;
  margin: 0 0 20px;
  min-width: 0;
}
.journey-fields > button,
.form-stack > button {
  width: 100%;
  color: var(--blue);
  border: 1px dashed #adc7f8;
  background: #f8fbff;
}
#journey-field-error {
  color: #b42331;
}
:global(.journey-toast.el-message--error) {
  --el-message-text-color: #b42331;
}
:global(.journey-toast.el-message--success) {
  --el-message-text-color: #116d3d;
}
.journey-fields [aria-invalid="true"] {
  border-color: #cf3f48;
  outline: 2px solid #cf3f481a;
}
.form-grid input {
  min-height: 40px;
}
@media (min-width: 1080px) {
  .form-grid {
    grid-template-columns: 1.3fr 0.7fr 0.8fr 1.1fr 1.2fr;
  }
}
.fact-row {
  display: flex;
  gap: 12px;
  align-items: center;
}
.fact-row label {
  flex: 1;
}
.fact-row textarea {
  min-height: 64px;
}
.fact-row button {
  margin-top: 24px;
}
.panel-title {
  margin: 0;
}
.phase-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}
.phase-grid > div {
  min-width: 0;
  padding: 16px;
  border-radius: 10px;
  background: #f4f8ff;
}
.phase-grid h3 {
  color: #2354ad;
}
.phase-grid > div + div {
  background: #f1faf6;
}
.phase-grid > div + div h3 {
  color: #127346;
}
.phase-grid label {
  margin-top: 12px;
}
.review-panel,
.version-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}
.version-row {
  padding: 14px 0;
}
.version-row + .version-row {
  border-top: 1px solid var(--line);
}
.review-panel .green-button {
  background: #108247;
  border-color: #108247;
}
.review-panel .green-button:hover:not(:disabled) {
  background: #0c713c;
}
.review-confirm {
  display: flex;
  flex-direction: row;
  gap: 8px;
  align-items: flex-start;
  line-height: 1.6;
  cursor: pointer;
}
.review-confirm input {
  flex: 0 0 16px;
  width: 16px;
  height: 16px;
  margin: 2px 0 0;
  padding: 0;
}
.review-confirm span {
  min-width: 0;
}

@media (max-width: 760px) {
  .phase-grid {
    grid-template-columns: minmax(0, 1fr);
  }
  .source-actions,
  .review-panel .actions {
    display: grid;
    width: 100%;
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .source-actions .primary {
    grid-column: 1/-1;
  }
  button {
    min-height: 44px;
    padding: 9px 10px;
  }
  .source-actions button,
  .review-panel button {
    min-height: 44px;
    font-size: 13px;
  }
  .phase-grid > div {
    padding: 12px;
  }
  .form-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}
@media (max-width: 405px) {
  .source-actions,
  .review-panel .actions {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
