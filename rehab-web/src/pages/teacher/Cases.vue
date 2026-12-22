<script setup lang="ts">
import AppSelect from "../../components/AppSelect.vue";
import { computed, ref } from "vue";
import { useRoute } from "vue-router";
import { useTable } from "../../core/table";
import Pager from "../../components/Pager.vue";
import CasePreview from "../../components/CasePreview.vue";
import AssignCases from "../../components/AssignCases.vue";
import { useTeacher } from "../../core/data";
import { api, errorText } from "../../core/api";
import type { Case } from "../../core/types";
import { date } from "../../core/format";
import { patientSummary } from "../../core/patient";
import PageHead from "../../components/PageHead.vue";
import Metric from "../../components/Metric.vue";
import Empty from "../../components/Empty.vue";
import CaseGaps from "../../components/CaseGaps.vue";
import CaseGenerator from "../../components/CaseGenerator.vue";
const gaps = ref(false);
const store = useTeacher(),
  search = ref(""),
  status = ref(""),
  type = ref(String(useRoute().query.type || "")),
  busy = ref(false),
  error = ref(""),
  generate = ref(!!useRoute().query.generate);
const diseaseFilter = ref(""),
  source = ref(""),
  sort = ref("updated"),
  preview = ref<Case | null>(null),
  studentPreview = ref(false),
  assigning = ref(false);
const rows = computed(() =>
  store.data.cases
    .filter(
      (c) =>
        (c.title.includes(search.value) ||
          String(c.patient.name || "").includes(search.value)) &&
        (!status.value || c.status === status.value) &&
        (!type.value || c.rehab_type_id === type.value) &&
        (!diseaseFilter.value || c.disease_id === diseaseFilter.value) &&
        (!source.value || c.source === source.value),
    )
    .sort((a, b) =>
      sort.value === "title"
        ? a.title.localeCompare(b.title, "zh")
        : (b.updated_at || "").localeCompare(a.updated_at || ""),
    ),
);
const { page, size, visible, selected, all: selectAll } = useTable(rows);
async function bulk(action: string, ids = selected.value) {
  if (
    !ids.length ||
    !confirm(
      `对 ${ids.length} 道病例执行${action === "delete" ? "删除" : action === "published" ? "发布" : "下架"}？`,
    )
  )
    return;
  busy.value = true;
  error.value = "";
  const failures: string[] = [];
  for (const id of ids)
    try {
      await api(
        action === "delete"
          ? `/v1/teacher/catalog/cases/${id}`
          : `/v1/teacher/cases/${id}`,
        action === "delete" ? "DELETE" : "PUT",
        action === "delete" ? undefined : { status: action },
      );
    } catch (e) {
      failures.push(errorText(e));
    }
  try {
    await store.load(true);
  } catch (e) {
    failures.push(errorText(e));
  }
  selected.value = [];
  busy.value = false;
  error.value = failures.join("；");
}
async function toggle(c: Case) {
  busy.value = true;
  error.value = "";
  try {
    await api(`/v1/teacher/cases/${c.id}`, "PUT", {
      status: c.status === "published" ? "draft" : "published",
    });
    await store.load(true);
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
async function duplicate(c: Case) {
  busy.value = true;
  error.value = "";
  try {
    await api("/v1/teacher/cases", "POST", {
      title: c.title + "（副本）",
      rehab_type_id: c.rehab_type_id,
      disease_id: c.disease_id,
      difficulty: c.difficulty,
      source: "manual",
      patient: c.patient,
      content: c.content,
      tags: c.tags,
    });
    await store.load(true);
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <PageHead
    title="题库管理"
    description="维护临床资料与训练目标，发布后学生即可进入实训。"
    ><RouterLink class="button-link" to="/teacher/taxonomy">分类管理</RouterLink
    ><button @click="gaps = true">资料缺失反馈</button
    ><button @click="generate = true">AI 生成病例</button
    ><RouterLink class="button-link primary" to="/teacher/cases/new"
      >＋ 录入题库</RouterLink
    ></PageHead
  >
  <div class="metrics">
    <Metric label="题库总量" :value="store.data.cases.length" /><Metric
      label="已发布 · 学生可见"
      :value="store.data.cases.filter((x) => x.status === 'published').length"
      tone="green"
    /><Metric
      label="草稿"
      :value="store.data.cases.filter((x) => x.status !== 'published').length"
      tone="orange"
    />
  </div>
  <p v-if="error && !generate" class="error" role="alert">{{ error }}</p>
  <div class="toolbar">
    <input
      v-model="search"
      aria-label="搜索病例"
      placeholder="搜索病例名称、患者…"
    /><AppSelect
      v-model="type"
      label="康复类型"
      :options="[
        { label: '全部康复类型', value: '' },
        ...store.data.rehab_types.map((t) => ({
          label: String(t.name),
          value: t.id,
        })),
      ]"
    /><AppSelect
      v-model="status"
      label="病例状态"
      :options="[
        { label: '全部状态', value: '' },
        { label: '已发布', value: 'published' },
        { label: '草稿', value: 'draft' },
      ]"
    />
  </div>
  <div class="toolbar">
    <AppSelect
      v-model="diseaseFilter"
      label="病种筛选"
      :options="[
        { label: '全部病种', value: '' },
        ...store.data.diseases
          .filter((d) => !type || d.rehab_type_id === type)
          .map((d) => ({ label: String(d.name), value: d.id })),
      ]"
    /><AppSelect
      v-model="source"
      label="病例来源"
      :options="[
        { label: '全部来源', value: '' },
        { label: '手动录入', value: 'manual' },
        { label: '批量导入', value: 'import' },
        { label: 'AI 生成', value: 'ai' },
      ]"
    /><AppSelect
      v-model="sort"
      label="排序"
      :options="[
        { label: '更新时间倒序', value: 'updated' },
        { label: '名称排序', value: 'title' },
      ]"
    /><button
      @click="
        search = '';
        type = '';
        status = '';
        diseaseFilter = '';
        source = '';
      "
    >
      重置条件
    </button>
  </div>
  <div v-if="selected.length" class="toolbar">
    <strong>已选 {{ selected.length }} 道</strong
    ><button :disabled="busy" @click="bulk('published')">批量发布</button
    ><button :disabled="busy" @click="bulk('draft')">批量下架</button
    ><button :disabled="busy" @click="assigning = true">布置作业</button
    ><button :disabled="busy" @click="bulk('delete')">批量删除</button>
  </div>
  <section class="panel table-panel">
    <div v-if="rows.length" class="table-scroll">
      <table>
        <thead>
          <tr>
            <th>
              <input
                v-model="selectAll"
                type="checkbox"
                aria-label="选择本页病例"
              />
            </th>
            <th>病例名称</th>
            <th>康复类型</th>
            <th>患者</th>
            <th>难度</th>
            <th>状态</th>
            <th>更新时间</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="c in visible" :key="c.id">
            <td>
              <input
                v-model="selected"
                type="checkbox"
                :value="c.id"
                :aria-label="`选择 ${c.title}`"
              />
            </td>
            <td>
              <RouterLink :to="`/teacher/cases/${c.id}`"
                ><strong>{{ c.title }}</strong></RouterLink
              >
              <p class="muted">{{ (c.tags || []).join(" · ") }}</p>
            </td>
            <td>
              {{
                store.data.rehab_types.find((x) => x.id === c.rehab_type_id)
                  ?.name || "未分类"
              }}
            </td>
            <td>
              {{ patientSummary(c.patient) }}
            </td>
            <td>
              <span class="badge">{{ c.difficulty }}</span>
            </td>
            <td>
              <span
                class="badge"
                :class="c.status === 'published' ? 'good' : 'warn'"
                >{{ c.status === "published" ? "已发布" : "草稿" }}</span
              >
            </td>
            <td>{{ date(c.updated_at) }}</td>
            <td>
              <div class="actions">
                <button
                  class="text-button"
                  @click="
                    preview = c;
                    studentPreview = false;
                  "
                >
                  预览</button
                ><button
                  class="text-button"
                  @click="
                    preview = c;
                    studentPreview = true;
                  "
                >
                  学生端预览</button
                ><RouterLink :to="`/teacher/cases/${c.id}`">编辑</RouterLink
                ><button
                  class="text-button"
                  :disabled="busy"
                  @click="toggle(c)"
                >
                  {{ c.status === "published" ? "下架" : "发布" }}</button
                ><RouterLink
                  v-if="c.status === 'published'"
                  :to="{ path: '/teacher/assignments', query: { case: c.id } }"
                  >布置作业</RouterLink
                ><button
                  class="text-button"
                  :disabled="busy"
                  @click="duplicate(c)"
                >
                  复制</button
                ><button
                  class="text-button danger"
                  :disabled="busy"
                  @click="bulk('delete', [c.id])"
                >
                  删除
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <Empty v-else title="没有符合条件的病例" />
    <Pager v-model:page="page" v-model:size="size" :total="rows.length" />
  </section>
  <CaseGaps v-if="gaps" @close="gaps = false" /><CaseGenerator
    v-if="generate"
    :initial-type="type"
    @close="generate = false"
  />
  <CasePreview
    v-if="preview"
    :item="preview"
    :student="studentPreview"
    @close="preview = null"
  /><AssignCases v-if="assigning" :ids="selected" @close="assigning = false" />
</template>
<style scoped>
td:nth-child(4) {
  white-space: nowrap;
}
td:last-child .actions > * {
  white-space: nowrap;
  flex-shrink: 0;
}
td:nth-child(2) {
  min-width: 260px;
}
</style>
