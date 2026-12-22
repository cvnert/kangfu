<script setup lang="ts">
import AppSelect from "./AppSelect.vue";
import { computed, ref } from "vue";
import type { Submission } from "../core/types";
import { modules } from "../core/types";
import { useTeacher } from "../core/data";
import { attempts, finalScore } from "../core/analytics";
import { date, duration, score, mean } from "../core/format";
import { useTable } from "../core/table";
import Pager from "./Pager.vue";
const props = defineProps<{ records: Submission[] }>();
defineEmits<{ select: [record: Submission] }>();
const store = useTeacher(),
  group = ref("none");
const rows = computed(() => props.records),
  { page, size, visible } = useTable(rows);
const attempt = computed(() => attempts(store.data.submissions));
const name = (s: Submission) =>
  group.value === "class"
    ? store.data.classes.find(
        (c) =>
          c.id ===
          store.data.students.find((x) => x.id === s.student_id)?.class_id,
      )?.name
    : group.value === "student"
      ? store.data.students.find((x) => x.id === s.student_id)?.name
      : group.value === "case"
        ? store.data.cases.find((c) => c.id === s.case_id)?.title
        : group.value === "module"
          ? modules.find((m) => m.id === s.module)?.name
          : "提交记录";
const groups = computed(() => {
  const map = new Map<string, Submission[]>();
  for (const r of visible.value) {
    const key = name(r) || "未分类";
    map.set(key, [...(map.get(key) || []), r]);
  }
  return [...map].map(([name, records]) => ({ name, records }));
});
</script>
<template>
  <div class="toolbar">
    <AppSelect
      v-model="group"
      label="记录分组"
      :options="[
        { label: '不分组', value: 'none' },
        { label: '按班级分组', value: 'class' },
        { label: '按学生分组', value: 'student' },
        { label: '按病例分组', value: 'case' },
        { label: '按环节分组', value: 'module' },
      ]"
    /><span class="muted"
      >共 {{ records.length }} 条 · 平均
      {{ score(mean(records.map(finalScore))) }} 分</span
    >
  </div>
  <section class="panel table-panel">
    <details v-for="g in groups" :key="g.name" open>
      <summary v-if="group !== 'none'" class="section-title">
        {{ g.name }} · 本页 {{ g.records.length }} 条
      </summary>
      <div class="table-scroll">
        <table>
          <thead>
            <tr>
              <th>学号</th>
              <th>姓名</th>
              <th>班级</th>
              <th>病例</th>
              <th>环节</th>
              <th>次数</th>
              <th>提交时间</th>
              <th>用时</th>
              <th>AI 分</th>
              <th>最终分</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="r in g.records" :key="r.id">
              <td>
                {{
                  store.data.students.find((s) => s.id === r.student_id)?.sid
                }}
              </td>
              <td>
                {{
                  store.data.students.find((s) => s.id === r.student_id)?.name
                }}
              </td>
              <td>
                {{
                  store.data.classes.find(
                    (c) =>
                      c.id ===
                      store.data.students.find((s) => s.id === r.student_id)
                        ?.class_id,
                  )?.name
                }}
              </td>
              <td>
                {{ store.data.cases.find((c) => c.id === r.case_id)?.title }}
                <span v-if="r.elapsed_seconds < 240" class="badge warn"
                  >用时偏短</span
                >
              </td>
              <td>{{ modules.find((m) => m.id === r.module)?.name }}</td>
              <td>第 {{ attempt[r.id] }} 次</td>
              <td>{{ date(r.submitted_at) }}</td>
              <td>{{ duration(r.elapsed_seconds) }}</td>
              <td>{{ score(r.ai_score) }}</td>
              <td>
                {{ score(finalScore(r))
                }}<span v-if="r.teacher_score !== null" class="badge"
                  >教师调分</span
                >
              </td>
              <td>
                <button class="text-button" @click="$emit('select', r)">
                  查看作答
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </details>
    <p v-if="!records.length" class="notice">没有符合条件的提交记录。</p>
    <Pager v-model:page="page" v-model:size="size" :total="records.length" />
  </section>
</template>
