<script setup lang="ts">
import { computed, nextTick, ref } from "vue";
import { useTeacher } from "../core/data";
import { errorText } from "../core/api";
import { localId } from "../core/format";
import { semesterFields } from "../core/semesters";
import type { Semester } from "../core/types";
import AppIcon from "./AppIcon.vue";
import Modal from "./Modal.vue";

const emit = defineEmits<{ close: [] }>();
const store = useTeacher();
const busy = ref(false),
  error = ref(""),
  name = ref(""),
  editing = ref<Semester | null>(null);
const nameInput = ref<HTMLInputElement>(),
  renameInput = ref<HTMLInputElement>();
const openSemesters = computed(() =>
  store.data.semesters
    .filter((s) => !s.is_archived)
    .sort((a, b) => b.created_at.localeCompare(a.created_at)),
);
const archived = computed(() =>
  store.data.semesters.filter((s) => s.is_archived),
);
const suggestions = computed(() => {
  const now = new Date();
  const firstYear = now.getFullYear() - (now.getMonth() < 7 ? 1 : 0);
  return ["第一学期", "第二学期"].map(
    (term) => `${firstYear}-${firstYear + 1}学年${term}`,
  );
});
function counts(id: string) {
  return `${store.data.classes.filter((c) => c.semester_id === id).length} 个班级 · ${store.data.students.filter((s) => s.semester_id === id).length} 名学生 · ${store.data.assignments.filter((a) => a.semester_id === id).length} 个作业`;
}
function close() {
  if (!busy.value) emit("close");
}
async function perform(action: () => Promise<void>) {
  if (busy.value) return;
  busy.value = true;
  error.value = "";
  try {
    await action();
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
async function selectSemester(id: string) {
  await perform(async () => {
    await store.load(true);
    const target = store.data.semesters.find((s) => s.id === id);
    if (!target || target.is_archived)
      throw new Error("该学期不存在或已归档，请关闭后重新打开列表");
    if (!target.is_active) {
      await store.sync({
        semesters: store.data.semesters.map((s) => ({
          ...s,
          is_active: s.id === id ? 1 : 0,
        })),
      });
    }
    store.semester = id;
    emit("close");
  });
}
async function create() {
  await perform(async () => {
    semesterFields(name.value, store.data.semesters);
    await store.load(true);
    const fields = semesterFields(name.value, store.data.semesters);
    const id = localId("sem");
    const semester: Semester = {
      id,
      ...fields,
      is_active: 1,
      is_archived: 0,
      created_at: new Date().toISOString(),
    };
    await store.sync({
      semesters: [
        ...store.data.semesters.map((s) => ({ ...s, is_active: 0 })),
        semester,
      ],
    });
    store.semester = id;
    emit("close");
  });
}
async function beginRename(s: Semester) {
  editing.value = s;
  name.value = s.name;
  error.value = "";
  await nextTick();
  renameInput.value?.focus();
  renameInput.value?.select();
}
async function rename() {
  const id = editing.value?.id;
  if (!id) return;
  await perform(async () => {
    semesterFields(name.value, store.data.semesters, id);
    await store.load(true);
    const s = store.data.semesters.find((s) => s.id === id);
    if (!s || s.is_archived) throw new Error("该学期不存在或已归档，不能改名");
    await store.sync({
      semesters: [
        { ...s, ...semesterFields(name.value, store.data.semesters, id) },
      ],
    });
    back();
  });
}
function back() {
  editing.value = null;
  name.value = "";
  error.value = "";
}
async function focusCreate(value?: string) {
  if (value) name.value = value;
  error.value = "";
  await nextTick();
  nameInput.value?.focus();
}
</script>
<template>
  <Modal
    :title="editing ? '修改学期名称' : '切换当前学期'"
    panel-class="semester-modal"
    @close="close"
  >
    <div :aria-busy="busy">
      <template v-if="!editing">
        <p class="semester-description">
          点下面的学期即可切换为「当前学期」。切换后，工作台、班级管理、作业、成绩端、学情分析的数据都会随之变化。
        </p>
        <div class="semester-list">
          <div
            v-for="s in openSemesters"
            :key="s.id"
            class="semester-item"
            :class="{ current: s.id === store.semester }"
            :data-semester-id="s.id"
          >
            <button
              class="semester-select"
              :disabled="busy"
              :aria-label="`切换到${s.name}`"
              :aria-pressed="s.id === store.semester"
              @click="selectSemester(s.id)"
            >
              <span class="semester-icon"><AppIcon name="calendar" /></span>
              <span class="semester-info"
                ><strong>{{ s.name }}</strong
                ><small>{{ counts(s.id) }}</small></span
              >
              <span class="semester-state">{{
                s.id === store.semester ? "当前学期" : "点击切换"
              }}</span>
            </button>
            <button
              class="semester-rename"
              :disabled="busy"
              :aria-label="`修改${s.name}的名称`"
              @click="beginRename(s)"
            >
              改名
            </button>
          </div>
        </div>
        <p v-if="!openSemesters.length" class="notice">
          当前没有未归档的学期。可以在下方新建学期，或到「历史归档」查看已有数据。
        </p>
        <form class="semester-manual" @submit.prevent="create">
          <label for="semester-name">手动输入学期名称</label>
          <div class="semester-create-row">
            <input
              id="semester-name"
              ref="nameInput"
              v-model="name"
              :disabled="busy"
              maxlength="40"
              :placeholder="`例如：${suggestions[0]}`"
              :aria-invalid="!!error"
              :aria-describedby="error ? 'semester-error' : undefined"
            />
            <button class="primary" :disabled="busy" type="submit">
              {{ busy ? "保存中…" : "新建并切换" }}
            </button>
          </div>
          <p class="semester-hint">
            名称可以自由填写；写成「XXXX学年XX学期」的形式时，系统会自动拆分学年与学期。新建后会立刻成为当前学期。
          </p>
          <div class="semester-quick">
            <button
              v-for="suggestion in suggestions"
              :key="suggestion"
              type="button"
              :disabled="busy"
              @click="focusCreate(suggestion)"
            >
              {{ suggestion }}
            </button>
          </div>
        </form>
        <p v-if="archived.length" class="semester-hint semester-archived">
          另有 {{ archived.length }} 个已归档学期（{{
            archived.map((s) => s.name).join("、")
          }}），可在「历史归档」中查看与导出。
        </p>
      </template>
      <form
        v-else
        id="rename-semester"
        class="form-stack"
        @submit.prevent="rename"
      >
        <p class="semester-description">
          改名只影响该学期的名称和学年信息，班级、学生、作业与成绩保持关联。
        </p>
        <label
          >学期名称<input
            ref="renameInput"
            v-model="name"
            maxlength="40"
            :disabled="busy"
            :aria-invalid="!!error"
            :aria-describedby="error ? 'semester-error' : undefined"
        /></label>
      </form>
      <p
        v-if="error"
        id="semester-error"
        class="error semester-error"
        role="alert"
      >
        {{ error }}
      </p>
    </div>
    <template #footer>
      <template v-if="editing">
        <button :disabled="busy" @click="back">取消</button
        ><button
          class="primary"
          type="submit"
          form="rename-semester"
          :disabled="busy"
        >
          {{ busy ? "保存中…" : "保存" }}
        </button>
      </template>
      <template v-else>
        <button :disabled="busy" @click="focusCreate()">＋ 新建学期</button
        ><button :disabled="busy" @click="close">关闭</button>
      </template>
    </template>
  </Modal>
</template>
