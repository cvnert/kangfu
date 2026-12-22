<script setup lang="ts">
import { computed, ref } from "vue";
import { api, errorText } from "../core/api";
import { date } from "../core/format";
import type { Submission, CommentEntry } from "../core/types";
const props = defineProps<{
  record: Submission;
  index: number;
  teacher?: boolean;
  student?: boolean;
}>();
const entries = computed(() =>
  (props.record.payload.comments || []).filter((x) => x.index === props.index),
);
const open = ref(false),
  text = ref(""),
  busy = ref(false),
  error = ref("");
async function save() {
  if (!text.value.trim() || busy.value) return;
  busy.value = true;
  error.value = "";
  try {
    props.record.payload.comments = await api<CommentEntry[]>(
      "/v1/" +
        (props.teacher ? "teacher" : "student") +
        "/submissions/" +
        props.record.id +
        "/comment",
      "POST",
      { index: props.index, text: text.value.trim() },
    );
    text.value = "";
    open.value = false;
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <div v-if="teacher || entries.length">
    <div v-for="(entry, i) in entries" :key="i" class="annotation">
      <strong>{{ entry.role === "teacher" ? "教师批注" : "学生回复" }}</strong>
      <small class="muted">{{ date(entry.time) }}</small>
      <p class="text-pre">{{ entry.text }}</p>
    </div>
    <button
      v-if="student || teacher"
      class="text-button"
      type="button"
      @click="open = !open"
    >
      {{ open ? "收起" : teacher ? "批注这句话" : "回复批注" }}
    </button>
    <form v-if="open" @submit.prevent="save">
      <textarea
        v-model="text"
        rows="2"
        aria-label="批注内容"
        maxlength="1200"
        :disabled="busy"
      />
      <button class="primary" :disabled="busy || !text.trim()">
        保存{{ teacher ? "批注" : "回复" }}
      </button>
      <p class="error" v-if="error">{{ error }}</p>
    </form>
  </div>
</template>
<style scoped>
.annotation {
  padding: 10px 14px;
  background: #fff7e3;
  border-radius: 8px;
  margin: 6px 0;
}
textarea {
  display: block;
  width: 100%;
  margin-bottom: 6px;
}
</style>
