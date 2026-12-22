<script setup lang="ts">
import { ref, computed } from "vue";
import { useTeacher } from "../../core/data";
import { api, errorText } from "../../core/api";
import type { ClassRoom } from "../../core/types";
import PageHead from "../../components/PageHead.vue";
import Modal from "../../components/Modal.vue";
import Empty from "../../components/Empty.vue";
const store = useTeacher(),
  search = ref(""),
  edit = ref<ClassRoom | null>(null),
  busy = ref(false),
  error = ref("");
const rows = computed(() =>
  store.classes.filter((c) => c.name.includes(search.value)),
);
function open(c?: ClassRoom) {
  edit.value = c
    ? { ...c }
    : {
        id: "",
        name: "",
        grade: String(new Date().getFullYear()),
        major: "康复治疗学",
        teacher: "",
        semester_id: store.semester,
        is_archived: 0,
        created_at: "",
      };
  error.value = "";
}
async function save() {
  if (!edit.value) return;
  busy.value = true;
  error.value = "";
  try {
    const c = edit.value;
    if (c.id) await store.sync({ classes: [c] });
    else {
      await api("/v1/teacher/classes", "POST", {
        name: c.name,
        grade: c.grade,
        major: c.major,
        teacher: c.teacher,
        semester_id: c.semester_id,
      });
      await store.load(true);
    }
    edit.value = null;
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
async function remove(c: ClassRoom) {
  if (!confirm(`删除“${c.name}”？有学生或作业引用的班级不能删除。`)) return;
  busy.value = true;
  error.value = "";
  try {
    await api(`/v1/teacher/catalog/classes/${c.id}`, "DELETE");
    await store.load(true);
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <PageHead title="班级管理" description="管理班级、学生名单与实训账号。"
    ><button
      class="primary"
      :disabled="!!store.current?.is_archived"
      @click="open()"
    >
      ＋ 新建班级
    </button></PageHead
  >
  <div class="toolbar">
    <input v-model="search" aria-label="搜索班级" placeholder="搜索班级名称…" />
  </div>
  <p v-if="error && !edit" class="error">{{ error }}</p>
  <section class="panel table-panel">
    <div v-if="rows.length" class="table-scroll">
      <table>
        <thead>
          <tr>
            <th>班级</th>
            <th>年级</th>
            <th>专业</th>
            <th>任课教师</th>
            <th>学生人数</th>
            <th>状态</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="c in rows" :key="c.id">
            <td>
              <RouterLink :to="`/teacher/classes/${c.id}`"
                ><strong>{{ c.name }}</strong></RouterLink
              >
            </td>
            <td>{{ c.grade }}级</td>
            <td>{{ c.major }}</td>
            <td>{{ c.teacher || "—" }}</td>
            <td>
              {{ store.students.filter((s) => s.class_id === c.id).length }}
            </td>
            <td>
              <span class="badge" :class="c.is_archived ? 'warn' : 'good'">{{
                c.is_archived ? "已归档" : "使用中"
              }}</span>
            </td>
            <td>
              <div class="actions">
                <RouterLink :to="`/teacher/classes/${c.id}`"
                  >查看学生</RouterLink
                ><button
                  v-if="!store.current?.is_archived && !c.is_archived"
                  class="text-button"
                  @click="open(c)"
                >
                  编辑</button
                ><button
                  v-if="!store.current?.is_archived && !c.is_archived"
                  class="text-button danger"
                  :disabled="busy"
                  @click="remove(c)"
                >
                  删除
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <Empty v-else title="没有符合条件的班级" />
  </section>
  <Modal
    v-if="edit"
    :title="edit.id ? '编辑班级' : '新建班级'"
    @close="!busy && (edit = null)"
    ><form class="form-grid" @submit.prevent="save">
      <label class="full"
        >班级名称<input v-model="edit.name" required maxlength="100" /></label
      ><label>年级<input v-model="edit.grade" required /></label
      ><label>专业<input v-model="edit.major" required /></label
      ><label class="full">任课教师<input v-model="edit.teacher" /></label>
      <p v-if="error" class="error full" role="alert">{{ error }}</p>
      <div class="form-footer full">
        <button type="button" :disabled="busy" @click="edit = null">取消</button
        ><button class="primary" :disabled="busy">
          {{ busy ? "保存中…" : "保存班级" }}
        </button>
      </div>
    </form></Modal
  >
</template>
