<script setup lang="ts">
import { ref, onMounted } from "vue";
import { api, errorText } from "../core/api";
import { journeyStages } from "../core/journey";
import type { Assignment } from "../core/types";
import PageHead from "./PageHead.vue";
const props = defineProps<{ assignment: Assignment }>(),
  rows = ref<
    {
      student_id: string;
      sid: string;
      name: string;
      id: string | null;
      stage: string;
    }[]
  >([]),
  busy = ref(false),
  error = ref("");
async function load() {
  busy.value = true;
  error.value = "";
  try {
    rows.value = await api(
      `/v1/teacher/assignments/${props.assignment.id}/journeys`,
    );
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
    :title="assignment.title"
    description="查看同一患者的阶段进度、对话记录和决策证据。完成三阶段后可逐项复核能力成绩。"
    ><RouterLink class="button-link" to="/teacher/journeys"
      >返回全周期实训</RouterLink
    ><button :disabled="busy" @click="load">刷新进度</button></PageHead
  >
  <p v-if="error" role="alert" class="error">{{ error }}</p>
  <section class="panel table-scroll">
    <table>
      <thead>
        <tr>
          <th>学号</th>
          <th>姓名</th>
          <th>阶段</th>
          <th>操作</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="s in rows" :key="s.student_id">
          <td>{{ s.sid }}</td>
          <td>{{ s.name }}</td>
          <td>{{ journeyStages[s.stage] }}</td>
          <td>
            <RouterLink v-if="s.id" :to="`/teacher/journeys/${s.id}`"
              >查看证据 / 复核</RouterLink
            ><span v-else>尚未进入</span>
          </td>
        </tr>
      </tbody>
    </table>
    <p v-if="!busy && !rows.length">暂无可查看的学生记录。</p>
  </section>
</template>
