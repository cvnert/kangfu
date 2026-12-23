<script setup lang="ts">
import TrialInquiry from "../../components/TrialInquiry.vue";
import CaseExercises from "../../components/CaseExercises.vue";
import CaseChecklist from "../../components/CaseChecklist.vue";
import CaseScenario from "../../components/CaseScenario.vue";
import AppSelect from "../../components/AppSelect.vue";
import { ref, computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useTeacher } from "../../core/data";
import type { Case } from "../../core/types";
import { personalityOptions, teachingFields } from "../../core/patient";
import { api, errorText } from "../../core/api";
import { clone } from "../../core/format";
import { localId } from "../../core/format";
import EntryTabs from "../../components/EntryTabs.vue";
import PageHead from "../../components/PageHead.vue";
const route = useRoute(),
  router = useRouter(),
  store = useTeacher(),
  error = ref(""),
  busy = ref(false),
  saved = ref("");
const trial = ref(false);
const existing = store.data.cases.find((x) => x.id === route.params.id);
const form = ref<Case>(
  existing
    ? clone(existing)
    : {
        id: "",
        title: "",
        rehab_type_id: "",
        disease_id: "",
        difficulty: "基础",
        source: "manual",
        status: "draft",
        patient: { name: "", sex: "男", age: 60, occupation: "" },
        content: {},
        tags: [],
      },
);
form.value.content.coachMode ||= "guided";
form.value.patient.personality ||= "配合型";
const tags = ref((form.value.tags || []).join("，"));
const diseases = computed(() =>
  store.data.diseases.filter(
    (x) => x.rehab_type_id === form.value.rehab_type_id,
  ),
);
async function addTaxon(kind: string) {
  const name = prompt(kind === "type" ? "新康复类型名称" : "新病种名称");
  if (!name?.trim()) return;
  try {
    if (kind === "type") {
      const item = {
        id: localId("rt"),
        name: name.trim(),
        enabled: true,
        sort_order: store.data.rehab_types.length,
      };
      await store.sync({ rehab_types: [item] });
      form.value.rehab_type_id = item.id;
      form.value.disease_id = "";
    } else {
      if (!form.value.rehab_type_id) throw new Error("请先选择康复类型");
      const item = {
        id: localId("dis"),
        name: name.trim(),
        rehab_type_id: form.value.rehab_type_id,
      };
      await store.sync({ diseases: [item] });
      form.value.disease_id = item.id;
    }
  } catch (e) {
    error.value = errorText(e);
  }
}
function reset() {
  if (confirm("清空当前表单？已保存病例不受影响。")) {
    form.value.title = "";
    form.value.patient = {
      name: "",
      sex: "男",
      age: 60,
      occupation: "",
      personality: "配合型",
    };
    form.value.content = { coachMode: "guided" };
    tags.value = "";
  }
}
const fields = [
  ["chief", "主诉"],
  ["present", "现病史"],
  ["past", "既往史、用药及个人史"],
  ["exam", "体格检查"],
  ["diagnosis", "诊断"],
  ["assessment", "康复评定要点"],
  ["goalShort", "近期目标"],
  ["goalLong", "远期目标"],
  ["education", "宣教要点"],
];
async function save(publish: boolean) {
  busy.value = true;
  error.value = "";
  saved.value = "";
  try {
    const c = form.value;
    const goals = (c.content.educationGoals || "")
      .split(/\r?\n/)
      .map((s) => s.trim())
      .filter(Boolean);
    if (goals.length > 12 || new Set(goals).size !== goals.length)
      throw new Error("请填写至多 12 个不同的宣教目标");
    if (
      JSON.parse(c.content.exercises || "[]").some(
        (r: {
          name: string;
          criteria: string;
          observation: string;
          reference: number;
        }) =>
          !r.name ||
          !r.criteria ||
          !r.observation ||
          !Number.isInteger(r.reference) ||
          r.reference < 0 ||
          r.reference > 4,
      )
    )
      throw new Error("请填写模拟评定任务、标准和 0 到 4 的参考分");
    const items = JSON.parse(c.content.checklist || "[]") as {
      name: string;
      weight: number;
    }[];
    if (
      items.some(
        (item) =>
          !item.name ||
          !Number.isInteger(item.weight) ||
          item.weight > 100 ||
          item.weight < 1,
      ) ||
      new Set(items.map((p) => p.name)).size !== items.length
    )
      throw new Error("考核项需要不同的名称，权重为 1 到 100 的整数");
    if (
      JSON.parse(c.content.disclosures || "[]").some(
        (item: { topic: string; fact: string; owner: string }) =>
          !item.topic ||
          !item.fact ||
          (item.owner === "family" && !c.content.familyRole),
      )
    )
      throw new Error("请补全隐藏信息的主题、事实和对应家属身份");
    c.tags = tags.value
      .split(/[,，]/)
      .map((s) => s.trim())
      .filter(Boolean);
    c.status = publish ? "published" : "draft";
    if (!c.title.trim() || !c.rehab_type_id || !c.disease_id)
      throw new Error("请填写标题、康复类型和病种");
    if (c.id) {
      await store.sync({
        cases: [{ ...c, updated_at: new Date().toISOString() }],
      });
    } else {
      const { id } = await api<{ id: string }>("/v1/teacher/cases", "POST", {
        title: c.title,
        rehab_type_id: c.rehab_type_id,
        disease_id: c.disease_id,
        difficulty: c.difficulty,
        source: c.source,
        patient: c.patient,
        content: c.content,
        tags: c.tags,
      });
      if (publish)
        await api(`/v1/teacher/cases/${id}`, "PUT", { status: "published" });
      c.id = id;
      await store.load(true);
      await router.replace(`/teacher/cases/${id}`);
    }
    saved.value = publish ? "病例已发布，学生端可以读取。" : "已保存草稿。";
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <PageHead
    :title="existing ? '编辑病例' : '录入病例'"
    description="资料越具体，模拟患者越能准确回答学生的生活情境追问。"
    ><RouterLink class="button-link" to="/teacher/cases">返回题库</RouterLink
    ><RouterLink
      v-if="existing"
      class="button-link"
      :to="`/teacher/journeys/cases/${form.id}`"
      >配置全周期实训</RouterLink
    ></PageHead
  >
  <EntryTabs v-if="!existing" />
  <form @submit.prevent="save(false)">
    <section class="panel form-grid">
      <label class="full"
        >病例名称<input v-model="form.title" required maxlength="150" /></label
      ><label
        >康复类型<AppSelect
          v-model="form.rehab_type_id"
          required
          @change="form.disease_id = ''"
          :label="'康复类型'"
          :options="[
            { label: '请选择', value: '' },
            ...store.data.rehab_types.map((t) => ({
              label: String(t.name),
              value: t.id,
            })),
          ]"
        /><button type="button" class="text-button" @click="addTaxon('type')">
          ＋ 新建康复类型
        </button></label
      ><label
        >病种<AppSelect
          v-model="form.disease_id"
          required
          :label="'病种'"
          :options="[
            { label: '请选择', value: '' },
            ...diseases.map((d) => ({ label: String(d.name), value: d.id })),
          ]"
        /><button
          type="button"
          class="text-button"
          @click="addTaxon('disease')"
        >
          ＋ 新建病种
        </button></label
      ><label
        >难度<AppSelect
          v-model="form.difficulty"
          :label="'难度'"
          :options="[
            { label: '基础', value: '基础' },
            { label: '进阶', value: '进阶' },
            { label: '挑战', value: '挑战' },
          ]" /></label
      ><label>标签（逗号分隔）<input v-model="tags" /></label>
    </section>
    <section class="panel">
      <div class="panel-title"><h2>患者信息</h2></div>
      <p v-if="form.patient.description" class="notice">
        原始患者资料：{{
          form.patient.description
        }}。姓名等缺失信息请核对后补充。
      </p>
      <div class="form-grid">
        <label>姓名<input v-model="form.patient.name" required /></label
        ><label
          >性别<AppSelect
            v-model="form.patient.sex"
            :label="'性别'"
            :options="[
              { label: '男', value: '男' },
              { label: '女', value: '女' },
            ]" /></label
        ><label
          >年龄<input
            v-model.number="form.patient.age"
            type="number"
            min="0"
            max="120"
            required /></label
        ><label>职业<input v-model="form.patient.occupation" /></label>
        <label class="full"
          >患者性格<AppSelect
            v-model="form.patient.personality"
            label="患者性格"
            :options="personalityOptions"
          />
          <small class="muted"
            >性格决定开始时的表达方式。问诊时，患者会根据学生的语气、追问和回应逐步改变情绪。</small
          >
        </label>
      </div>
    </section>
    <section class="panel">
      <div class="panel-title"><h2>临床资料与康复要点</h2></div>
      <div class="form-stack">
        <label v-for="[key, name] in fields" :key="key"
          >{{ name
          }}<textarea
            v-model="form.content[key!]"
            :rows="key === 'present' ? 7 : 4"
            :placeholder="
              key === 'present'
                ? '描述发病经过、饮水进食、穿衣如厕、转移步行、家庭支持等实际能力。'
                : ''
            "
          />
        </label>
      </div>
    </section>
    <section class="panel form-stack">
      <label
        >AI 带教模式<AppSelect
          label="AI 带教模式"
          v-model="form.content.coachMode"
          :options="[
            { label: '新手 · 主动提示与答疑', value: 'guided' },
            { label: '练习 · 仅主动求助', value: 'ondemand' },
            { label: '独立 · 提交后反馈', value: 'independent' },
          ]"
      /></label>
      <p class="muted">限时考站始终关闭带教提示。</p>
    </section>
    <CaseScenario :content="form.content" />
    <section class="panel form-stack">
      <h2>康复宣教</h2>
      <label
        >宣教目标 · 每行一项，最多 12 项
        <textarea
          v-model="form.content.educationGoals"
          rows="3"
          placeholder="例如，说明起居时需要家人协助的环节"
        />
      </label>
      <p class="muted">
        留空时采用通用目标。患者和家属分别记录理解情况，独立模式在提交后显示。目标请用简短的行为描述，避免填写标准答案。
      </p>
      <label
        >病例宣教问题 ·
        每行一题，用“患者：”或“家属：”开头。缺少某个角色时会补充一个通用问题。
        <textarea
          v-model="form.content.educationQuestions"
          rows="4"
          placeholder="患者：回家后，我最需要注意什么？"
        />
      </label>
    </section>
    <section class="panel form-stack">
      <h2>教师备课资料</h2>
      <p class="muted">
        仅教师可见。请核对病例事实和参考答案，评分仍按已配置的维度与分值执行。
      </p>
      <label v-for="[key, name] in teachingFields" :key="key"
        >{{ name }}
        <textarea v-model="form.content[key]" :rows="key === 'focus' ? 2 : 5" />
      </label>
    </section>
    <p v-if="error" class="error" role="alert">{{ error }}</p>
    <p v-if="saved" class="success" role="status">{{ saved }}</p>
    <CaseExercises :content="form.content" /><CaseChecklist
      :content="form.content"
    />
    <div class="sticky-footer">
      <button type="button" @click="trial = true">发布前试问</button>
      <button type="button" :disabled="busy" @click="reset">清空表单</button>
      <button :disabled="busy">
        {{ busy ? "保存中…" : "保存为草稿" }}</button><button
        type="button"
        class="green-button"
        :disabled="busy"
        @click="save(true)"
      >
        保存并发布
      </button>
    </div>
  </form>
  <TrialInquiry v-if="trial" :item="form" @close="trial = false" />
</template>
<style scoped>
@media (max-width: 560px) {
  .sticky-footer {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 6px;
    padding: 9px;
  }
  .sticky-footer button {
    padding: 8px 6px;
    white-space: nowrap;
    font-size: 13px;
  }
}
</style>
