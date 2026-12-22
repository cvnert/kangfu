<script setup lang="ts">
import { ref } from "vue";
import { useTeacher } from "../core/data";
import { api, errorText } from "../core/api";
import Modal from "./Modal.vue";
const props = defineProps<{ ids: string[] }>(),
  emit = defineEmits<{ close: [] }>();
const store = useTeacher(),
  classes = ref<string[]>([]),
  deadline = ref(""),
  prefix = ref(""),
  busy = ref(false),
  error = ref(""),
  done = ref<string[]>([]);
async function save() {
  busy.value = true;
  error.value = "";
  try {
    for (const id of props.ids.filter((id) => !done.value.includes(id))) {
      const c = store.data.cases.find((c) => c.id === id);
      if (!c || c.status !== "published")
        throw new Error("请先发布所有选中病例，再布置作业");
      await api("/v1/teacher/assignments", "POST", {
        title: prefix.value.trim()
          ? `${prefix.value.trim()} · ${c.title}`
          : c.title,
        case_id: id,
        class_ids: classes.value,
        semester_id: store.semester,
        deadline: deadline.value
          ? new Date(deadline.value).toISOString()
          : null,
      });
      done.value.push(id);
    }
    await store.load(true);
    emit("close");
  } catch (e) {
    error.value = `已下发 ${done.value.length} 项。${errorText(e)}`;
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <Modal title="批量布置作业" @close="!busy && $emit('close')"
    ><form class="form-stack" @submit.prevent="save">
      <p>
        选中
        {{ ids.length }}
        道病例，每道病例创建一项作业。已成功下发的项目不会重复创建。
      </p>
      <label>作业名称前缀（可选）<input v-model="prefix" /></label>
      <fieldset>
        <legend>选择班级</legend>
        <label
          v-for="c in store.classes.filter((c) => !c.is_archived)"
          :key="c.id"
          class="check"
          ><input v-model="classes" type="checkbox" :value="c.id" />{{
            c.name
          }}</label
        >
      </fieldset>
      <label>截止时间<input type="datetime-local" v-model="deadline" /></label>
      <p v-if="error" class="error">{{ error }}</p>
      <button
        class="primary"
        :disabled="busy || !classes.length || !!store.current?.is_archived"
      >
        {{ busy ? "正在下发…" : "保存并下发" }}
      </button>
    </form></Modal
  >
</template>
