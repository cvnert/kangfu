<script setup lang="ts">
import { computed, ref } from "vue";
import { onBeforeRouteLeave } from "vue-router";
import Modal from "./Modal.vue";
import AppSelect from "./AppSelect.vue";
import { useTeacher } from "../core/data";
import { api, errorText } from "../core/api";
import { patientSummary, personalityOptions } from "../core/patient";
import { readCaseDocument } from "../core/caseDocument";
import type { Case } from "../core/types";

const props = defineProps<{ initialType: string }>();
const emit = defineEmits<{ close: [] }>();
const store = useTeacher();
const type = ref(props.initialType),
  disease = ref(""),
  difficulty = ref("基础"),
  personality = ref("配合型"),
  age = ref<number | "">(""),
  count = ref(1),
  focus = ref(""),
  source = ref(""),
  confirmed = ref(false);
const created = ref<Case[]>([]),
  busy = ref(false),
  reading = ref(false),
  error = ref("");
const types = computed(() =>
  store.data.rehab_types.filter(
    (t) => t.enabled !== false && Number(t.enabled) !== 0,
  ),
);
const diseases = computed(() =>
  store.data.diseases.filter((d) => d.rehab_type_id === type.value),
);
const total = computed(() => (source.value.trim() ? 1 : count.value));
const locked = computed(() => busy.value || created.value.length > 0);
onBeforeRouteLeave(() => !busy.value);

async function readWord(event: Event) {
  const input = event.target as HTMLInputElement;
  const file = input.files?.[0];
  if (!file) return;
  input.value = "";
  reading.value = true;
  error.value = "";
  confirmed.value = false;
  try {
    source.value = await readCaseDocument(file);
  } catch (e) {
    error.value = errorText(e);
  } finally {
    reading.value = false;
  }
}

async function generate() {
  if (busy.value || reading.value) return;
  const rehab = types.value.find((t) => t.id === type.value);
  const diagnosis = diseases.value.find((d) => d.id === disease.value);
  if (!rehab || !diagnosis) {
    error.value = "请选择康复类型与病种";
    return;
  }
  if (source.value.length > 6000 || (source.value.trim() && !confirmed.value)) {
    error.value = "请将资料精简至 6000 字以内并确认已脱敏";
    return;
  }
  busy.value = true;
  error.value = "";
  try {
    // One long draft per model call keeps the output and timeout bounded.
    while (created.value.length < total.value) {
      const result = await api<{ cases: Case[] }>(
        "/v1/teacher/cases/ai-generate",
        "POST",
        {
          rehab_type: rehab.name,
          disease: diagnosis.name,
          difficulty: difficulty.value,
          age: age.value === "" ? null : age.value,
          personality: personality.value,
          focus: focus.value.trim(),
          count: 1,
          source_text: source.value.trim(),
          previous_titles: created.value.map((c) => c.title),
        },
      );
      if (!result.cases?.[0]?.id)
        throw new Error("未收到草稿，请刷新题库确认保存情况");
      created.value.push(result.cases[0]);
    }
  } catch (e) {
    error.value = errorText(e);
  } finally {
    if (created.value.length) {
      try {
        await store.load(true);
      } catch {
        error.value += " 草稿已保存，题库刷新失败，请重新加载页面。";
      }
    }
    busy.value = false;
  }
}
</script>
<template>
  <Modal
    title="AI 生成病例草稿"
    panel-class="case-generator"
    @close="!busy && emit('close')"
  >
    <form class="form-stack" @submit.prevent="generate">
      <template v-if="!locked">
        <div class="form-grid">
          <label
            >康复类型<AppSelect
              v-model="type"
              required
              @change="disease = ''"
              label="康复类型"
              :options="[
                { label: '请选择', value: '' },
                ...types.map((t) => ({ label: t.name, value: t.id })),
              ]"
          /></label>
          <label
            >病种<AppSelect
              v-model="disease"
              required
              label="病种"
              :disabled="!type"
              :options="[
                { label: '请选择', value: '' },
                ...diseases.map((d) => ({ label: d.name, value: d.id })),
              ]"
          /></label>
          <label
            >难度<AppSelect
              v-model="difficulty"
              label="难度"
              :options="
                ['基础', '进阶', '挑战'].map((value) => ({
                  label: value,
                  value,
                }))
              "
          /></label>
          <label
            >患者性格<AppSelect
              v-model="personality"
              label="患者性格"
              :options="personalityOptions"
          /></label>
          <label
            >患者年龄（岁）<input
              v-model.number="age"
              type="number"
              min="0"
              max="120"
              placeholder="由 AI 设定"
          /></label>
          <label
            >数量（1–5 份）<input
              v-if="!source.trim()"
              v-model.number="count"
              required
              type="number"
              min="1"
              max="5" />
            <input v-else disabled value="1 份 · 按资料整理"
          /></label>
          <label class="full"
            >教学重点<textarea
              v-model="focus"
              rows="2"
              maxlength="200"
              placeholder="例如，追问穿衣和进食时需要的帮助，回应患者对依赖家人的担忧"
            />
          </label>
        </div>
        <details>
          <summary>从 Word 或粘贴的教学资料整理（可选）</summary>
          <div class="form-stack document">
            <label
              >读取 Word 正文（.docx，最多 5 MB）<input
                type="file"
                accept=".docx"
                :disabled="reading"
                @change="readWord"
            /></label>
            <label
              >待发送的教学资料（{{ source.length }} / 6000 字）
              <textarea
                v-model="source"
                rows="5"
                @input="confirmed = false"
                placeholder="请先移除真实姓名、住址、联系方式等身份信息"
              />
            </label>
          </div>
        </details>
        <label v-if="source.trim()" class="check">
          <input v-model="confirmed" type="checkbox" required />
          已核对并脱敏，同意将上述文字发给 AI 整理
        </label>
        <p class="muted">
          草稿包含病例资料、问诊信息点、参考答案、评分要点和宣教问题。请审核后再发布。
        </p>
      </template>
      <template v-else>
        <div role="status">
          <h3>
            {{
              busy && created.length < total
                ? "正在生成第 " + (created.length + 1) + " 份病例"
                : "已保存 " + created.length + " 份草稿"
            }}
          </h3>
          <progress :value="created.length" :max="total"></progress>
          <p class="muted">
            草稿仅教师可见。请核对患者资料、教学目标和评分要点。
          </p>
        </div>
        <div class="draft" v-for="c in created" :key="c.id">
          <div>
            <h3>{{ c.title }}</h3>
            <p class="muted">
              {{ patientSummary(c.patient) }} · {{ c.patient.personality }}
            </p>
          </div>
          <RouterLink
            v-if="!busy && store.data.cases.some((item) => item.id === c.id)"
            class="button-link"
            :to="'/teacher/cases/' + c.id"
            >审核草稿</RouterLink
          >
        </div>
      </template>
      <p v-if="error" role="alert" class="error">{{ error }}</p>
      <div class="actions">
        <button type="button" :disabled="busy" @click="emit('close')">
          {{ created.length ? "返回题库" : "取消" }}
        </button>
        <button
          v-if="created.length < total || !locked"
          class="primary"
          :disabled="busy || reading"
        >
          {{
            busy
              ? "正在生成…"
              : created.length
                ? "继续生成剩余草稿"
                : "生成草稿"
          }}
        </button>
      </div>
    </form>
  </Modal>
</template>
<style scoped>
:global(.modal.case-generator) {
  width: min(680px, 100%);
}
.form-grid {
  gap: 14px 20px;
}
.form-stack {
  gap: 16px;
}
summary {
  cursor: pointer;
  font-weight: 500;
  color: var(--blue);
}
.document {
  padding-top: 14px;
}
.actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
progress {
  display: block;
  width: 100%;
  height: 9px;
  margin: 12px 0;
  accent-color: var(--green);
}
.draft {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  border: 1px solid var(--line);
  padding: 14px;
  border-radius: 10px;
}
.draft a {
  flex-shrink: 0;
}
</style>
