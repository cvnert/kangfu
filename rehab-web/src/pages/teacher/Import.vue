<script setup lang="ts">
import AppSelect from "../../components/AppSelect.vue";
import { computed, ref } from "vue";
import { useRoute } from "vue-router";
import { useTeacher } from "../../core/data";
import { api, errorText } from "../../core/api";
import { parseTable, decodeFile, detectColumns } from "../../core/importTable";
import { download, csv } from "../../core/format";
import PageHead from "../../components/PageHead.vue";
import Modal from "../../components/Modal.vue";
const store = useTeacher(),
  route = useRoute(),
  classID = ref(String(route.query.class || "")),
  text = ref(""),
  table = ref<string[][]>([]),
  mapping = ref<Record<string, number>>({}),
  header = ref(true),
  duplicate = ref("skip"),
  autoClass = ref(true),
  password = ref("123456"),
  error = ref(""),
  busy = ref(false),
  confirming = ref(false),
  logs = ref<{ sid: string; name: string; result: string }[]>([]),
  done = ref<number[]>([]);
const fields = [
  ["sid", "学号", "student_id"],
  ["name", "姓名"],
  ["sex", "性别", "gender"],
  ["className", "班级", "class"],
] as const;
const classes = computed(() =>
  store.classes.filter((c) => !c.is_archived && !store.current?.is_archived),
);
if (!classID.value) classID.value = classes.value[0]?.id || "";
const rows = computed(() => {
  const seen = new Set<string>();
  return (header.value ? table.value.slice(1) : table.value).map(
    (cells, index) => {
      const get = (key: string) => cells[mapping.value[key] ?? -1] || "";
      const sid = get("sid"),
        name = get("name"),
        sex = get("sex") || "未知",
        className = get("className"),
        existing = store.data.students.find((s) => s.sid === sid);
      let error =
        !sid || !name
          ? "学号和姓名不能为空"
          : seen.has(sid)
            ? "文件内学号重复"
            : "";
      seen.add(sid);
      if (existing && existing.semester_id !== store.semester)
        error = "该学号属于其他学期，不能覆盖";
      if (existing && duplicate.value === "skip") error = "已有学号，跳过";
      if (
        className &&
        !classes.value.some((c) => c.name === className) &&
        !autoClass.value
      )
        error = "班级不存在，请创建或启用自动创建";
      return { index, sid, name, sex, className, existing, error };
    },
  );
});
const valid = computed(() =>
  rows.value.filter((r) => !r.error && !done.value.includes(r.index)),
);
function load() {
  error.value = "";
  try {
    table.value = parseTable(text.value);
    mapping.value = detectColumns(table.value[0] || [], fields);
    done.value = [];
    logs.value = [];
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
function demo() {
  download(
    "学生导入示例.txt",
    "学号\t姓名\t性别\t班级\r\n20260006\t王小明\t男\t\r\n20260007\t陈小雨\t女\t\r\n20260008\t刘同学\t男\t\r\n",
  );
}
async function run() {
  confirming.value = false;
  busy.value = true;
  error.value = "";
  const targets = new Map(classes.value.map((c) => [c.name, c.id]));
  const batch = [...valid.value];
  for (const row of batch) {
    try {
      let id = row.className ? targets.get(row.className) : classID.value;
      if (!id && row.className && autoClass.value) {
        const created = await api<{ id: string }>(
          "/v1/teacher/classes",
          "POST",
          {
            name: row.className,
            grade: String(new Date().getFullYear()),
            major: "康复治疗学",
            teacher: "",
            semester_id: store.semester,
          },
        );
        id = created.id;
        targets.set(row.className, id);
      }
      if (!id) throw new Error("请选择默认班级");
      if (row.existing)
        await api(`/v1/teacher/students/${row.existing.id}`, "PATCH", {
          name: row.name,
          sex: row.sex,
          class_id: id,
        });
      else
        await api("/v1/teacher/students", "POST", {
          sid: row.sid,
          name: row.name,
          sex: row.sex,
          class_id: id,
          password: password.value,
        });
      done.value.push(row.index);
      logs.value.push({
        sid: row.sid,
        name: row.name,
        result: row.existing ? "已更新" : "已创建",
      });
    } catch (e) {
      logs.value.push({ sid: row.sid, name: row.name, result: errorText(e) });
    }
  }
  try {
    await store.load(true);
  } catch (e) {
    error.value = errorText(e);
  }
  busy.value = false;
}
function exportLog() {
  csv("学生导入结果.csv", [
    ["学号", "姓名", "结果"],
    ...logs.value.map((r) => [r.sid, r.name, r.result]),
  ]);
}
</script>
<template>
  <PageHead
    title="一键导入学生"
    description="上传或粘贴 TXT / CSV 名单，映射列、预览校验后创建真实学生账号。"
    ><button @click="demo">下载 TXT 示例</button
    ><RouterLink class="button-link" to="/teacher/classes"
      >班级管理</RouterLink
    ></PageHead
  >
  <section class="panel form-stack">
    <div class="form-grid">
      <label
        >默认导入班级<AppSelect
          v-model="classID"
          :disabled="busy"
          :label="'默认导入班级'"
          :options="[
            { label: '请选择班级', value: '' },
            ...classes.map((c) => ({ label: String(c.name), value: c.id })),
          ]" /></label
      ><label
        >选择名单文件<input
          type="file"
          accept=".txt,.csv"
          :disabled="busy"
          @change="file"
      /></label>
    </div>
    <label
      >或粘贴名单<textarea
        v-model="text"
        rows="4"
        :disabled="busy"
        placeholder="学号、姓名为必填，可选性别和班级"
      /></label
    ><button :disabled="busy || !text.trim()" @click="load">解析预览</button>
    <p v-if="error" class="error">{{ error }}</p>
    <p v-if="busy" class="notice">
      正在导入，已成功 {{ done.length }} 名，请勿关闭页面。
    </p>
    <p v-if="done.length && !busy" class="success">
      成功导入
      {{ done.length }} 名，初始密码按下方设置；更新已有学生时保留原密码。
    </p>
  </section>
  <section v-if="table.length" class="panel form-stack">
    <h2>列映射与导入选项</h2>
    <label class="check"
      ><input
        v-model="header"
        type="checkbox"
        :disabled="busy"
      />首行是表头</label
    >
    <div class="form-grid">
      <label v-for="f in fields" :key="f[0]"
        >{{ f[1]
        }}<AppSelect
          v-model="mapping[f[0]]"
          :disabled="busy"
          :label="String(f[1])"
          :options="[
            { label: '未映射', value: -1 },
            ...table[0].map((h, i) => ({
              label: String(header ? h : `第 ${i + 1} 列`),
              value: i,
            })),
          ]" /></label
      ><label
        >重复学号<AppSelect
          v-model="duplicate"
          :disabled="busy"
          :label="'重复学号'"
          :options="[
            { label: '跳过已有学生', value: 'skip' },
            {
              label: '更新姓名、性别和班级（保留密码和历史）',
              value: 'update',
            },
          ]" /></label
      ><label
        >新账号初始密码<input
          v-model="password"
          minlength="6"
          :disabled="busy" /></label
      ><label class="check"
        ><input
          v-model="autoClass"
          type="checkbox"
          :disabled="busy"
        />自动创建名单中不存在的班级</label
      >
    </div>
    <p class="muted">
      名单中的班级优先；留空时使用默认班级。可导入 {{ valid.length }} /
      {{ rows.length }} 名。
    </p>
    <div class="table-scroll">
      <table>
        <thead>
          <tr>
            <th>学号</th>
            <th>姓名</th>
            <th>性别</th>
            <th>班级</th>
            <th>校验说明</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in rows" :key="r.index">
            <td>{{ r.sid }}</td>
            <td>{{ r.name }}</td>
            <td>{{ r.sex }}</td>
            <td>
              {{
                r.className ||
                classes.find((c) => c.id === classID)?.name ||
                "未选择"
              }}
            </td>
            <td>
              {{ done.includes(r.index) ? "已导入" : r.error || "可导入" }}
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <button
      class="primary"
      :disabled="
        busy ||
        !valid.length ||
        password.length < 6 ||
        !!store.current?.is_archived
      "
      @click="confirming = true"
    >
      开始导入 {{ valid.length }} 名学生
    </button>
  </section>
  <section v-if="logs.length" class="panel">
    <div class="panel-title">
      <h2>导入结果</h2>
      <button @click="exportLog">导出结果</button>
    </div>
    <p v-for="(r, i) in logs" :key="i">
      {{ r.sid }} · {{ r.name }} · {{ r.result }}
    </p>
  </section>
  <Modal v-if="confirming" title="确认导入" @close="confirming = false"
    ><p>
      将导入 {{ valid.length }} 名学生。{{
        duplicate === "update"
          ? "已有学生将更新个人资料，密码和实训记录保留。"
          : "已有学号会跳过。"
      }}
      新账号使用设置的初始密码。
    </p>
    <div class="form-footer">
      <button @click="confirming = false">取消</button
      ><button class="primary" @click="run">确认导入</button>
    </div></Modal
  >
</template>
