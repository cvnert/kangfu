<script setup lang="ts">
import { computed, ref } from "vue";
import { useTeacher } from "../../core/data";
import StudentDirectory from "../../components/StudentDirectory.vue";
import PageHead from "../../components/PageHead.vue";
import Metric from "../../components/Metric.vue";
import Empty from "../../components/Empty.vue";
const store = useTeacher(),
  directory = ref(false);
const enabled = computed(
  () => store.students.filter((s) => s.status === "active").length,
);
const todayAdded = computed(() => {
  const today = new Date().toDateString();
  return store.students.filter(
    (s) => new Date(s.created_at).toDateString() === today,
  ).length;
});
const count = (id: string) =>
  store.students.filter((s) => s.class_id === id).length;
const active = (id: string) =>
  store.students.filter((s) => s.class_id === id && s.status === "active")
    .length;
</script>
<template>
  <PageHead
    title="工作台"
    :description="`${store.current?.name || '当前学期'} · 班级与学生概况`"
    ><button @click="directory = true">查看全部学生</button
    ><RouterLink class="button-link" to="/teacher/history"
      >学期管理 / 归档</RouterLink
    ><RouterLink class="button-link primary" to="/teacher/import"
      >一键导入学生</RouterLink
    ></PageHead
  >
  <div class="metrics dashboard-metrics">
    <Metric
      label="本学期班级"
      :value="store.classes.length"
      icon="classes"
      unit="个"
    /><Metric
      label="本学期学生"
      :value="store.students.length"
      tone="green"
      icon="students"
      unit="人"
    /><Metric
      label="已启用账号"
      :value="enabled"
      tone="green"
      icon="check"
      unit="人"
    />
    <Metric
      label="今日新增学生"
      :value="todayAdded"
      icon="clock"
      unit="人"
    /><Metric
      label="已停用账号"
      :value="store.students.length - enabled"
      tone="red"
      icon="warn"
      unit="人"
    />
  </div>
  <section class="panel">
    <div class="panel-title">
      <h2>班级概览</h2>
      <span class="muted">共 {{ store.classes.length }} 个班级</span>
    </div>
    <div v-if="store.classes.length" class="table-scroll">
      <table>
        <thead>
          <tr>
            <th>班级</th>
            <th>年级 / 专业</th>
            <th>学生人数</th>
            <th>账号状态</th>
            <th>已启用占比</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="c in store.classes" :key="c.id">
            <td>
              <strong>{{ c.name }}</strong>
            </td>
            <td>{{ c.grade }}级 · {{ c.major }}</td>
            <td>{{ count(c.id) }} 人</td>
            <td>
              <span class="badge good">{{ active(c.id) }} 启用</span>
              <span v-if="count(c.id) > active(c.id)" class="badge warn"
                >{{ count(c.id) - active(c.id) }} 停用</span
              >
            </td>
            <td>
              <span class="account-ratio"
                ><span class="bar" aria-hidden="true"
                  ><i
                    :style="{
                      width: `${count(c.id) ? (active(c.id) / count(c.id)) * 100 : 0}%`,
                    }" /></span
                ><span
                  >{{
                    count(c.id)
                      ? Math.round((active(c.id) / count(c.id)) * 100)
                      : 0
                  }}%</span
                ></span
              >
            </td>
            <td>
              <RouterLink :to="`/teacher/classes/${c.id}`">查看学生</RouterLink>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <Empty
      v-else
      title="当前学期还没有班级"
      description="建立班级后，即可添加学生并布置实训。"
      ><RouterLink class="button-link primary" to="/teacher/classes"
        >创建班级</RouterLink
      ></Empty
    >
  </section>
  <StudentDirectory v-if="directory" @close="directory = false" />
</template>
