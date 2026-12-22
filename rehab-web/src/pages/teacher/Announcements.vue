<script setup lang="ts">
import { ref, onMounted, watch } from "vue";
import { useTeacher } from "../../core/data";
import { api, errorText } from "../../core/api";
import { date } from "../../core/format";
import PageHead from "../../components/PageHead.vue";
import Empty from "../../components/Empty.vue";
interface Announcement {
  id: string;
  title: string;
  content: string;
  class_ids: string[];
  author: string;
  created_at: string;
}
const store = useTeacher(),
  rows = ref<Announcement[]>([]),
  title = ref(""),
  content = ref(""),
  classes = ref<string[]>([]),
  busy = ref(false),
  error = ref(""),
  success = ref("");
watch(
  () => store.semester,
  () => {
    classes.value = [];
  },
);
async function load() {
  try {
    rows.value = await api<Announcement[]>("/v1/teacher/announcements");
  } catch (e) {
    error.value = errorText(e);
  }
}
async function publish() {
  if (busy.value || !classes.value.length) return;
  busy.value = true;
  error.value = "";
  success.value = "";
  try {
    await api("/v1/teacher/announcements", "POST", {
      title: title.value,
      content: content.value,
      class_ids: classes.value,
    });
    title.value = "";
    content.value = "";
    classes.value = [];
    success.value = "公告已发布，所选班级学生将收到站内消息。";
    await load();
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
onMounted(load);
</script>
<template>
  <PageHead
    title="班级公告"
    description="向指定班级发布课程安排、实训要求和教学通知。"
  />
  <form class="panel form-stack" @submit.prevent="publish">
    <h2>发布公告</h2>
    <label
      >标题<input
        v-model.trim="title"
        required
        maxlength="100"
        :disabled="busy" /></label
    ><label
      >正文<textarea
        v-model.trim="content"
        required
        maxlength="5000"
        rows="5"
        :disabled="busy"
      />
    </label>
    <fieldset :disabled="busy">
      <legend>接收班级 · {{ store.current?.name }}</legend>
      <div class="class-options">
        <label
          v-for="c in store.classes.filter(
            (c) => !c.is_archived && !store.current?.is_archived,
          )"
          :key="c.id"
          ><input type="checkbox" v-model="classes" :value="c.id" />{{
            c.name
          }}</label
        >
      </div>
      <p
        v-if="!store.classes.length || store.current?.is_archived"
        class="muted"
      >
        当前学期暂无可接收公告的班级。
      </p>
    </fieldset>
    <button class="primary" :disabled="busy || !classes.length">
      {{ busy ? "发布中…" : "发布并发送站内通知" }}
    </button>
    <p v-if="success" class="success" role="status">{{ success }}</p>
    <p v-if="error" class="error" role="alert">{{ error }}</p>
  </form>
  <h2>最近发布</h2>
  <article v-for="row in rows" :key="row.id" class="panel">
    <h3>{{ row.title }}</h3>
    <p class="muted">{{ row.author }} · {{ date(row.created_at) }}</p>
    <p class="muted">
      {{
        row.class_ids
          .map(
            (id) =>
              store.data.classes.find((c) => c.id === id)?.name || "历史班级",
          )
          .join("、")
      }}
    </p>
    <p class="text-pre">{{ row.content }}</p>
  </article>
  <Empty v-if="!rows.length" title="暂无公告" />
</template>
<style scoped>
.class-options {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
}
.class-options label {
  display: flex;
  gap: 6px;
  align-items: center;
}
.text-pre {
  overflow-wrap: anywhere;
}
fieldset {
  border: 1px solid var(--line);
  border-radius: 8px;
  padding: 12px;
}
</style>
