<script setup lang="ts">
import AppSelect from "./AppSelect.vue";
import { computed, ref } from "vue";
import { useTeacher } from "../core/data";
import { date, csv } from "../core/format";
import { useTable } from "../core/table";
import type { Student } from "../core/types";
import Modal from "./Modal.vue";
import StudentDetail from "./StudentDetail.vue";
import Pager from "./Pager.vue";
defineEmits<{ close: [] }>();
const store = useTeacher(),
  search = ref(""),
  status = ref(""),
  detail = ref<Student | null>(null);
const rows = computed(() =>
  store.students.filter(
    (s) =>
      (!status.value || s.status === status.value) &&
      (!search.value ||
        s.sid.includes(search.value) ||
        s.name.includes(search.value)),
  ),
);
const { page, size, visible } = useTable(rows);
function exportRows() {
  csv("本学期学生.csv", [
    ["学号", "姓名", "班级", "状态", "最近登录"],
    ...rows.value.map((s) => [
      s.sid,
      s.name,
      store.classes.find((c) => c.id === s.class_id)?.name,
      s.status,
      date(s.last_login_at),
    ]),
  ]);
}
</script>
<template>
  <Modal title="本学期学生账号" wide @close="$emit('close')"
    ><div class="toolbar">
      <input
        v-model="search"
        aria-label="搜索学号姓名"
        placeholder="搜索学号、姓名"
      /><AppSelect
        v-model="status"
        label="账号状态"
        :options="[
          { label: '全部状态', value: '' },
          { label: '启用', value: 'active' },
          { label: '停用', value: 'disabled' },
        ]"
      /><button @click="exportRows">导出名单</button>
    </div>
    <div class="table-scroll">
      <table>
        <thead>
          <tr>
            <th>学号</th>
            <th>姓名</th>
            <th>班级</th>
            <th>状态</th>
            <th>最近登录</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="s in visible" :key="s.id">
            <td>{{ s.sid }}</td>
            <td>{{ s.name }}</td>
            <td>{{ store.classes.find((c) => c.id === s.class_id)?.name }}</td>
            <td>{{ s.status === "active" ? "已启用" : "已停用" }}</td>
            <td>
              {{ s.last_login_at ? date(s.last_login_at) : "暂无登录记录" }}
            </td>
            <td>
              <button class="text-button" @click="detail = s">详情</button
              ><RouterLink :to="`/teacher/classes/${s.class_id}`"
                >进入班级管理</RouterLink
              >
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <Pager
      v-model:page="page"
      v-model:size="size"
      :total="rows.length" /></Modal
  ><StudentDetail v-if="detail" :student="detail" @close="detail = null" />
</template>
