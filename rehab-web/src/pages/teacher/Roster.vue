<script setup lang="ts">
import AppSelect from "../../components/AppSelect.vue";
import { computed, ref } from "vue";
import { useRoute } from "vue-router";
import { useTeacher } from "../../core/data";
import { api, errorText } from "../../core/api";
import { mean, score, date, csv } from "../../core/format";
import { finalScore } from "../../core/analytics";
import type { Student } from "../../core/types";
import PageHead from "../../components/PageHead.vue";
import Modal from "../../components/Modal.vue";
import Metric from "../../components/Metric.vue";
import Pager from "../../components/Pager.vue";
import StudentDetail from "../../components/StudentDetail.vue";
import { useTable } from "../../core/table";
import Empty from "../../components/Empty.vue";
const route = useRoute(),
  store = useTeacher(),
  search = ref(""),
  status = ref(""),
  edit = ref<Partial<Student> | null>(null),
  password = ref("123456"),
  busy = ref(false),
  error = ref(""),
  notice = ref("");
const classroom = computed(() =>
  store.data.classes.find((c) => c.id === route.params.id),
);
const readOnly = computed(
  () =>
    !!classroom.value?.is_archived ||
    !!store.data.semesters.find((x) => x.id === classroom.value?.semester_id)
      ?.is_archived,
);
const all = computed(() =>
  store.data.students.filter((s) => s.class_id === classroom.value?.id),
);
const filtered = computed(() =>
  all.value.filter(
    (s) =>
      (s.sid.includes(search.value) || s.name.includes(search.value)) &&
      (!status.value || s.status === status.value),
  ),
);
const sort = ref("sid"),
  detail = ref<Student | null>(null);
const rows = computed(() =>
  [...filtered.value].sort((a, b) =>
    sort.value === "name"
      ? a.name.localeCompare(b.name, "zh")
      : sort.value === "login"
        ? (b.last_login_at || "").localeCompare(a.last_login_at || "")
        : a.sid.localeCompare(b.sid),
  ),
);
const { page, size, visible, selected, all: selectAll } = useTable(rows);
async function bulk(action: string) {
  if (
    readOnly.value ||
    !selected.value.length ||
    !confirm(
      `对选中的 ${selected.value.length} 名学生执行${{ active: "启用", disabled: "停用", password: "重置密码为 123456", delete: "删除（有实训记录者保留）" }[action]}？`,
    )
  )
    return;
  busy.value = true;
  error.value = "";
  let success = 0;
  const failures: string[] = [];
  for (const id of selected.value) {
    try {
      await api(
        `/v1/teacher/students/${id}`,
        action === "delete" ? "DELETE" : "PATCH",
        action === "delete"
          ? undefined
          : action === "password"
            ? { password: "123456" }
            : { status: action },
      );
      success++;
    } catch (e) {
      failures.push(
        `${all.value.find((s) => s.id === id)?.name}: ${errorText(e)}`,
      );
    }
  }
  try {
    await store.load(true);
  } catch (e) {
    failures.push(errorText(e));
  }
  selected.value = [];
  busy.value = false;
  notice.value = `已完成 ${success} 名学生的操作`;
  error.value = failures.join("；");
}
const average = computed(() =>
  mean(
    store.data.submissions
      .filter((s) => all.value.some((x) => x.id === s.student_id))
      .map(finalScore),
  ),
);
function open(s?: Student) {
  edit.value = s
    ? { ...s }
    : {
        sid: "",
        name: "",
        sex: "未知",
        class_id: classroom.value?.id,
        semester_id: classroom.value?.semester_id,
        status: "active",
      };
  error.value = "";
  password.value = "123456";
}
async function save() {
  if (!edit.value) return;
  busy.value = true;
  error.value = "";
  try {
    const s = edit.value;
    if (s.id)
      await api(`/v1/teacher/students/${s.id}`, "PATCH", {
        name: s.name,
        sex: s.sex,
        class_id: s.class_id,
        status: s.status,
      });
    else
      await api("/v1/teacher/students", "POST", {
        sid: s.sid,
        name: s.name,
        sex: s.sex,
        class_id: s.class_id,
        password: password.value,
      });
    await store.load(true);
    edit.value = null;
    notice.value = "学生信息已保存";
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
async function act(s: Student, action: string) {
  if (readOnly.value) return;
  if (
    action === "delete" &&
    !confirm(`删除 ${s.name}（${s.sid}）？有实训记录的学生请使用停用。`)
  )
    return;
  if (action === "password" && !confirm(`将 ${s.name} 的密码重置为 123456？`))
    return;
  busy.value = true;
  error.value = "";
  try {
    if (action === "delete")
      await api(`/v1/teacher/students/${s.id}`, "DELETE");
    else
      await api(
        `/v1/teacher/students/${s.id}`,
        "PATCH",
        action === "password"
          ? { password: "123456" }
          : { status: s.status === "active" ? "disabled" : "active" },
      );
    await store.load(true);
    notice.value = action === "password" ? "密码已重置为 123456" : "操作已保存";
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
function exportRows() {
  csv("学生名单.csv", [
    ["学号", "姓名", "性别", "班级", "状态", "最近登录"],
    ...rows.value.map((s) => [
      s.sid,
      s.name,
      s.sex,
      classroom.value?.name,
      s.status === "active" ? "启用" : "停用",
      date(s.last_login_at),
    ]),
  ]);
}
</script>
<template>
  <RouterLink to="/teacher/classes" class="button-link"
    >‹ 返回班级列表</RouterLink
  ><PageHead
    class="section-gap"
    :title="`${classroom?.name || '班级'} · 学生名单`"
    description="管理本班学生，查看学习表现和能力图谱。"
    ><template v-if="!readOnly"
      ><button class="primary" @click="open()">＋ 添加学生</button
      ><RouterLink
        class="button-link"
        :to="{ path: '/teacher/import', query: { class: classroom?.id } }"
        >一键导入</RouterLink
      ></template
    ><button @click="exportRows">导出名单</button></PageHead
  >
  <p v-if="readOnly" class="notice">该班级已归档，学生名单只读。</p>
  <p v-if="error && !edit" class="error" role="alert">{{ error }}</p>
  <p v-if="notice" class="success">{{ notice }}</p>
  <div class="metrics">
    <Metric label="总人数" :value="all.length" /><Metric
      label="已启用"
      :value="all.filter((x) => x.status === 'active').length"
      tone="green"
    /><Metric label="平均提交评分" :value="score(average)" />
  </div>
  <div class="toolbar">
    <input
      v-model="search"
      aria-label="搜索学生"
      placeholder="搜索学号或姓名…"
    /><AppSelect
      v-model="status"
      label="账号状态"
      :options="[
        { label: '全部状态', value: '' },
        { label: '已启用', value: 'active' },
        { label: '已停用', value: 'disabled' },
      ]"
    /><button
      @click="
        search = '';
        status = '';
      "
    >
      重置条件</button
    ><AppSelect
      v-model="sort"
      label="排序"
      :options="[
        { label: '按学号排序', value: 'sid' },
        { label: '按姓名排序', value: 'name' },
        { label: '按最近登录排序', value: 'login' },
      ]"
    />
  </div>
  <div v-if="selected.length && !readOnly" class="toolbar">
    <strong>已选 {{ selected.length }} 人</strong
    ><button :disabled="busy" @click="bulk('active')">批量启用</button
    ><button :disabled="busy" @click="bulk('disabled')">批量停用</button
    ><button :disabled="busy" @click="bulk('password')">批量重置密码</button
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
                aria-label="选择本页学生"
              />
            </th>
            <th>学号</th>
            <th>姓名</th>
            <th>性别</th>
            <th>状态</th>
            <th>最近登录</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="s in visible" :key="s.id">
            <td>
              <input
                v-model="selected"
                type="checkbox"
                :value="s.id"
                :aria-label="`选择 ${s.name}`"
              />
            </td>
            <td>{{ s.sid }}</td>
            <td>
              <strong>{{ s.name }}</strong>
            </td>
            <td>{{ s.sex || "未知" }}</td>
            <td>
              <span
                class="badge"
                :class="s.status === 'active' ? 'good' : 'warn'"
                >{{ s.status === "active" ? "已启用" : "已停用" }}</span
              >
            </td>
            <td>{{ date(s.last_login_at) }}</td>
            <td>
              <div class="actions">
                <button class="text-button" @click="detail = s">详情</button
                ><RouterLink
                  :to="{
                    path: '/teacher/ability',
                    query: { class: s.class_id, student: s.id },
                  }"
                  >能力图谱</RouterLink
                ><template v-if="!readOnly"
                  ><button class="text-button" @click="open(s)">编辑</button
                  ><button
                    class="text-button"
                    :disabled="busy"
                    @click="act(s, 'password')"
                  >
                    重置密码</button
                  ><button
                    class="text-button"
                    :disabled="busy"
                    @click="act(s, 'status')"
                  >
                    {{ s.status === "active" ? "停用" : "启用" }}</button
                  ><button
                    class="text-button danger"
                    :disabled="busy"
                    @click="act(s, 'delete')"
                  >
                    删除
                  </button></template
                >
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <Empty v-else title="没有符合条件的学生" />
    <Pager v-model:page="page" v-model:size="size" :total="rows.length" />
  </section>
  <Modal
    v-if="edit"
    :title="edit.id ? '编辑学生' : '添加学生'"
    @close="!busy && (edit = null)"
    ><form class="form-grid" @submit.prevent="save">
      <label
        >学号<input
          v-model="edit.sid"
          required
          :disabled="!!edit.id"
          maxlength="50" /></label
      ><label>姓名<input v-model="edit.name" required maxlength="50" /></label
      ><label
        >性别<AppSelect
          v-model="edit.sex"
          :label="'性别'"
          :options="[
            { label: '男', value: '男' },
            { label: '女', value: '女' },
            { label: '未知', value: '未知' },
          ]" /></label
      ><label v-if="!edit.id"
        >初始密码<input
          v-model="password"
          required
          minlength="6"
          autocomplete="new-password"
      /></label>
      <label
        >所属班级<AppSelect
          v-model="edit.class_id"
          required
          :label="'所属班级'"
          :options="[
            ...store.classes
              .filter((c) => !c.is_archived)
              .map((c) => ({ label: String(c.name), value: c.id })),
          ]"
      /></label>
      <p v-if="error" class="error full" role="alert">{{ error }}</p>
      <div class="form-footer full">
        <button type="button" :disabled="busy" @click="edit = null">取消</button
        ><button class="primary" :disabled="busy">
          {{ busy ? "保存中…" : "保存学生" }}
        </button>
      </div>
    </form></Modal
  >
  <StudentDetail v-if="detail" :student="detail" @close="detail = null" />
</template>
