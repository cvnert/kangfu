<script setup lang="ts">
import { computed } from "vue";
import type { Student } from "../core/types";
import { useTeacher } from "../core/data";
import { finalScore, ordered } from "../core/analytics";
import { date, mean, score } from "../core/format";
import Modal from "./Modal.vue";
const props = defineProps<{ student: Student }>();
defineEmits<{ close: [] }>();
const store = useTeacher();
const records = computed(() =>
  ordered(
    store.data.submissions.filter((x) => x.student_id === props.student.id),
  ).reverse(),
);
</script>
<template>
  <Modal :title="`${student.name} · 学生详情`" @close="$emit('close')"
    ><dl class="form-grid">
      <div>学号：{{ student.sid }}</div>
      <div>性别：{{ student.sex || "未知" }}</div>
      <div>
        班级：{{
          store.data.classes.find((c) => c.id === student.class_id)?.name
        }}
      </div>
      <div>账号：{{ student.status === "active" ? "已启用" : "已停用" }}</div>
      <div>
        最近登录：{{
          student.last_login_at ? date(student.last_login_at) : "暂无登录记录"
        }}
      </div>
      <div>
        提交 {{ records.length }} 次 · 平均
        {{ score(mean(records.map(finalScore))) }} 分
      </div>
    </dl>
    <RouterLink
      class="button-link"
      :to="{
        path: '/teacher/ability',
        query: { student: student.id, class: student.class_id },
      }"
      >查看能力图谱</RouterLink
    ><RouterLink
      class="button-link"
      :to="{
        path: '/teacher/growth',
        query: { student: student.id, class: student.class_id },
      }"
      >查看成长报告</RouterLink
    >
    <div v-for="r in records" :key="r.id" class="evidence">
      {{ store.data.cases.find((c) => c.id === r.case_id)?.title }} ·
      {{ r.module }} · {{ score(finalScore(r)) }} 分 ·
      {{ date(r.submitted_at) }}
    </div>
    <p v-if="!records.length" class="notice">该学生尚未提交实训。</p></Modal
  >
</template>
