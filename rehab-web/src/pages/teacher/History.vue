<script setup lang="ts">
import AppSelect from "../../components/AppSelect.vue";
import { ref } from "vue";
import { useTeacher } from "../../core/data";
import type { Semester } from "../../core/types";
import { errorText } from "../../core/api";
import { localId, date } from "../../core/format";
import ArchiveTree from "../../components/ArchiveTree.vue";
import PageHead from "../../components/PageHead.vue";
import Modal from "../../components/Modal.vue";
const store = useTeacher(),
  creating = ref(false),
  year = ref("2026-2027"),
  term = ref("第一学期"),
  busy = ref(false),
  error = ref("");
async function create() {
  busy.value = true;
  error.value = "";
  try {
    if (
      store.data.semesters.some(
        (x) => x.name === `${year.value}学年${term.value}`,
      )
    )
      throw new Error("该学期已存在");
    const id = localId("sem");
    const s: Semester = {
      id,
      name: `${year.value}学年${term.value}`,
      academic_year: year.value,
      term: term.value,
      is_active: 1,
      is_archived: 0,
      created_at: new Date().toISOString(),
    };
    await store.sync({
      semesters: [
        ...store.data.semesters.map((x) => ({ ...x, is_active: 0 })),
        s,
      ],
    });
    store.semester = id;
    creating.value = false;
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
async function archive(s: Semester) {
  if (!confirm(`归档“${s.name}”？班级名单和历史成绩将保留为只读。`)) return;
  busy.value = true;
  error.value = "";
  try {
    await store.sync({
      semesters: [
        {
          ...s,
          is_active: 0,
          is_archived: 1,
          archived_at: new Date().toISOString(),
        },
      ],
      classes: store.data.classes
        .filter((c) => c.semester_id === s.id)
        .map((c) => ({ ...c, is_archived: 1 })),
    });
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
async function activate(s: Semester) {
  busy.value = true;
  error.value = "";
  try {
    await store.sync({
      semesters: store.data.semesters.map((x) => ({
        ...x,
        is_active: x.id === s.id ? 1 : 0,
      })),
    });
    store.semester = s.id;
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <PageHead
    title="学期与历史归档"
    description="切换当前学期，保留历史班级与学生的学习记录。"
    ><button class="primary" @click="creating = true">
      ＋ 新建学期
    </button></PageHead
  >
  <p v-if="error && !creating" class="error">{{ error }}</p>
  <section class="panel table-panel">
    <div class="table-scroll">
      <table>
        <thead>
          <tr>
            <th>学期</th>
            <th>班级数</th>
            <th>学生数</th>
            <th>状态</th>
            <th>归档时间</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="s in store.data.semesters" :key="s.id">
            <td>
              <strong>{{ s.name }}</strong>
            </td>
            <td>
              {{
                store.data.classes.filter((c) => c.semester_id === s.id).length
              }}
            </td>
            <td>
              {{
                store.data.students.filter((x) => x.semester_id === s.id).length
              }}
            </td>
            <td>
              <span class="badge" :class="s.is_archived ? 'warn' : 'good'">{{
                s.is_archived ? "已归档" : s.is_active ? "当前启用" : "未启用"
              }}</span>
            </td>
            <td>{{ s.archived_at ? date(s.archived_at) : "—" }}</td>
            <td>
              <div class="actions">
                <button class="text-button" @click="store.semester = s.id">
                  查看</button
                ><button
                  v-if="!s.is_archived && !s.is_active"
                  class="text-button"
                  :disabled="busy"
                  @click="activate(s)"
                >
                  设为当前</button
                ><button
                  v-if="!s.is_archived"
                  class="text-button"
                  :disabled="busy"
                  @click="archive(s)"
                >
                  结束并归档
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
  <ArchiveTree />
  <Modal v-if="creating" title="创建新学期" @close="!busy && (creating = false)"
    ><form class="form-stack" @submit.prevent="create">
      <label
        >学年<input
          v-model="year"
          placeholder="2026-2027"
          pattern="[0-9]{4}-[0-9]{4}"
          required /></label
      ><label
        >学期<AppSelect
          v-model="term"
          :label="'学期'"
          :options="[
            { label: '第一学期', value: '第一学期' },
            { label: '第二学期', value: '第二学期' },
          ]"
      /></label>
      <p class="notice">新学期将设为当前启用学期，历史数据会保留。</p>
      <p v-if="error" class="error" role="alert">{{ error }}</p>
      <button class="primary" :disabled="busy">
        {{ busy ? "创建中…" : "创建并启用" }}
      </button>
    </form></Modal
  >
</template>
