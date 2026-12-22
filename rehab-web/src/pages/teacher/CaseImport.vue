<script setup lang="ts">
import AppSelect from "../../components/AppSelect.vue";
import { computed, ref } from "vue";
import { useTeacher } from "../../core/data";
import {
  parseTable,
  decodeFile,
  detectColumns,
  caseFields,
} from "../../core/importTable";
import { api, errorText } from "../../core/api";
import { download } from "../../core/format";
import PageHead from "../../components/PageHead.vue";
import EntryTabs from "../../components/EntryTabs.vue";
const store = useTeacher(),
  text = ref(""),
  table = ref<string[][]>([]),
  mapping = ref<Record<string, number>>({}),
  hasHeader = ref(true),
  error = ref(""),
  busy = ref(false),
  done = ref<number[]>([]);
const headers = computed(() => table.value[0] || []),
  data = computed(() => (hasHeader.value ? table.value.slice(1) : table.value));
function load() {
  try {
    table.value = parseTable(text.value);
    mapping.value = detectColumns(table.value[0] || [], caseFields);
    done.value = [];
    error.value = "";
  } catch (e) {
    error.value = errorText(e);
  }
}
async function file(e: Event) {
  try {
    const f = (e.target as HTMLInputElement).files?.[0];
    if (f) {
      text.value = await decodeFile(f);
      load();
    }
  } catch (e) {
    error.value = errorText(e);
  }
}
const rows = computed(() =>
  data.value.map((cells, index) => {
    const get = (key: string) => cells[mapping.value[key] ?? -1] || "";
    const type = store.data.rehab_types.find(
      (t) => t.name === get("rehabType"),
    );
    const disease = store.data.diseases.find(
      (d) => d.name === get("disease") && d.rehab_type_id === type?.id,
    );
    const title = get("title");
    let error = "";
    if (!title || !type || !disease)
      error = "病例名称、已存在的康复类型和病种为必填";
    if (
      get("age") &&
      (!/^\d{1,3}$/.test(get("age")) || Number(get("age")) > 120)
    )
      error = "年龄须在 0～120 之间";
    if (
      store.data.cases.some((c) => c.title === title) ||
      data.value
        .slice(0, index)
        .some((c) => c[mapping.value.title ?? -1] === title)
    )
      error = "病例名称重复，跳过";
    const content = Object.fromEntries(
      caseFields.slice(8, 17).map(([key]) => [key, get(key)]),
    );
    return {
      index,
      error,
      item: {
        title,
        rehab_type_id: type?.id || "",
        disease_id: disease?.id || "",
        difficulty: get("difficulty") || "基础",
        source: "import",
        patient: {
          name: get("patientName"),
          sex: get("sex"),
          age: get("age"),
          occupation: get("occupation"),
        },
        content,
        tags: get("tags")
          .split(/[,，;；、]/)
          .filter(Boolean),
      },
    };
  }),
);
async function run() {
  const valid = rows.value.filter(
    (r) => !r.error && !done.value.includes(r.index),
  );
  if (
    !valid.length ||
    !confirm(`将导入 ${valid.length} 道病例为草稿，是否继续？`)
  )
    return;
  busy.value = true;
  error.value = "";
  const errors: string[] = [];
  for (const row of valid)
    try {
      await api("/v1/teacher/cases", "POST", row.item);
      done.value.push(row.index);
    } catch (e) {
      errors.push(`第 ${row.index + 1} 行：${errorText(e)}`);
    }
  try {
    await store.load(true);
  } catch (e) {
    errors.push(errorText(e));
  }
  error.value = errors.join("；");
  busy.value = false;
}
function demo() {
  download(
    "病例导入示例.txt",
    caseFields.map((f) => f[1]).join("\t") +
      "\r\n" +
      [
        "教学示例病例（请按教学目标修改）",
        store.data.rehab_types[0]?.name || "神经康复",
        store.data.diseases.find(
          (d) => d.rehab_type_id === store.data.rehab_types[0]?.id,
        )?.name || "脑卒中",
        "基础",
        "示例患者",
        "男",
        "62",
        "退休",
        "右侧肢体无力2周",
        "请填写发病经过与具体生活活动能力",
        "请填写既往史和用药",
        "请填写体检资料",
        "请填写确切诊断",
        "请填写评定要求",
        "请填写近期目标",
        "请填写远期目标",
        "请填写安全与家庭照护要点",
        "教学示例",
      ].join("\t") +
      "\r\n",
  );
}
</script>
<template>
  <PageHead
    title="批量导入病例"
    description="支持原版 CSV / TXT 字段，先预览并映射，再保存草稿。"
    ><button @click="demo">下载 TXT 模板</button
    ><RouterLink class="button-link" to="/teacher/taxonomy"
      >分类管理</RouterLink
    ></PageHead
  ><EntryTabs />
  <section class="panel form-stack">
    <label
      >上传文件<input
        type="file"
        accept=".txt,.csv"
        :disabled="busy"
        @change="file" /></label
    ><label
      >或粘贴表格内容<textarea
        v-model="text"
        rows="5"
        :disabled="busy"
      /></label
    ><button :disabled="busy || !text.trim()" @click="load">解析并预览</button>
    <p v-if="error" class="error">{{ error }}</p>
    <p v-if="done.length" class="success">
      已成功保存 {{ done.length }} 道草稿。已保存行不会重复导入。
    </p>
  </section>
  <section v-if="table.length" class="panel">
    <label class="check"
      ><input v-model="hasHeader" type="checkbox" />首行为表头</label
    >
    <div class="form-grid">
      <label v-for="field in caseFields" :key="field[0]"
        >{{ field[1]
        }}<AppSelect
          v-model="mapping[field[0]]"
          :disabled="busy"
          :label="String(field[1])"
          :options="[
            { label: '未映射', value: -1 },
            ...headers.map((h, i) => ({
              label: String(hasHeader ? h : `第 ${i + 1} 列`),
              value: i,
            })),
          ]"
      /></label>
    </div>
    <div class="table-scroll">
      <table>
        <thead>
          <tr>
            <th>行号</th>
            <th>病例名称</th>
            <th>患者</th>
            <th>校验</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in rows" :key="r.index">
            <td>{{ r.index + 1 }}</td>
            <td>{{ r.item.title }}</td>
            <td>{{ r.item.patient.name }}</td>
            <td>
              {{ done.includes(r.index) ? "已导入" : r.error || "可导入" }}
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <div class="form-footer">
      <button
        class="primary"
        :disabled="
          busy || !rows.some((r) => !r.error && !done.includes(r.index))
        "
        @click="run"
      >
        {{ busy ? "导入中…" : "导入为草稿" }}
      </button>
    </div>
  </section>
</template>
