<script setup lang="ts">
import type { Case } from "../core/types";
import { patientSummary, teachingFields } from "../core/patient";
import Modal from "./Modal.vue";
const props = defineProps<{ item: Case; student?: boolean }>();
defineEmits<{ close: [] }>();
const fields = [
  ["chief", "主诉"],
  ["present", "现病史"],
  ["past", "既往史"],
  ["exam", "体格检查"],
  ["diagnosis", "诊断"],
  ["assessment", "康复评定"],
  ["goalShort", "近期目标"],
  ["goalLong", "远期目标"],
  ["education", "宣教要点"],
  ["educationQuestions", "病例宣教问题"],
  ...(!props.student || props.item.content.coachMode !== "independent"
    ? [["educationGoals", "宣教目标"]]
    : []),
];
</script>
<template>
  <Modal
    :title="(student ? '学生视角预览 · ' : '病例预览 · ') + item.title"
    @close="$emit('close')"
    ><div class="tabs" v-if="student">
      <span>康复问诊</span><span>康复评定</span><span>康复治疗</span
      ><span>康复宣教</span>
    </div>
    <h3>{{ patientSummary(item.patient) }}</h3>
    <p class="muted">
      {{ item.patient.occupation || "" }} · {{ item.difficulty }} ·
      {{ item.patient.personality || "配合型" }}
    </p>
    <div v-for="[key, label] in fields" :key="key" class="evidence">
      <h3>{{ label }}</h3>
      <p style="white-space: pre-wrap">{{ item.content[key!] || "未填写" }}</p>
    </div>
    <template v-if="!student">
      <div v-for="[key, label] in teachingFields" :key="key" class="evidence">
        <h3>{{ label }} · 仅教师可见</h3>
        <p style="white-space: pre-wrap">{{ item.content[key] || "未填写" }}</p>
      </div>
    </template>
    <p v-if="student" class="notice">
      此处展示学生可读取的病例资料。实际对话、作答和提交需由学生账号进入实训。
    </p></Modal
  >
</template>
