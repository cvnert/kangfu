<script setup lang="ts">
import { computed } from "vue";
import { useStudent } from "../../core/data";
import PageHead from "../../components/PageHead.vue";
import Empty from "../../components/Empty.vue";
const store = useStudent();
const types = computed(() =>
  [
    ...new Map(
      store.cases.map((c) => [c.rehab_type_id, c.rehab_type || "其他康复"]),
    ).entries(),
  ].map(([id, name]) => ({
    id,
    name,
    count: store.cases.filter((c) => c.rehab_type_id === id).length,
  })),
);
</script>
<template>
  <PageHead
    title="选择实训类型"
    description="选择康复方向，再进入病例完成问诊、评定、治疗和宣教。"
    ><RouterLink class="button-link" to="/student/cases?tab=assignments"
      >我的作业</RouterLink
    ></PageHead
  >
  <div class="card-grid">
    <article v-for="t in types" :key="t.id" class="case-card">
      <span class="case-icon">▤</span>
      <h2>{{ t.name }}</h2>
      <p>已发布 {{ t.count }} 道病例</p>
      <RouterLink
        class="button-link primary"
        :to="{ path: '/student/cases', query: { type: t.id } }"
        >查看病例 →</RouterLink
      >
    </article>
  </div>
  <Empty
    v-if="!types.length"
    title="暂无已发布病例"
    description="教师发布病例后，这里会显示对应实训类型。"
  />
</template>
