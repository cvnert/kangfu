<script setup lang="ts">
import { computed } from "vue";
import type { Submission } from "../core/types";
import { pointProgress } from "../core/learning";
const props = defineProps<{ records: Submission[] }>();
const progress = computed(() => pointProgress(props.records));
</script>
<template>
  <section class="panel">
    <h2>要点掌握变化</h2>
    <p class="muted">
      同一学生、病例、作业和环节内比较首次与最近提交；未记录的覆盖信息不作判断。
    </p>
    <template v-if="progress.recorded">
      <h3>已攻克的要点</h3>
      <div class="actions">
        <span v-for="p in progress.gained" :key="p" class="badge good">{{
          p
        }}</span>
      </div>
      <p v-if="!progress.gained.length" class="muted">
        尚无可确认的新增掌握要点。
      </p>
      <h3>最近仍需补强</h3>
      <div class="actions">
        <span v-for="p in progress.missing" :key="p" class="badge warn">{{
          p
        }}</span>
      </div>
      <p v-if="!progress.missing.length" class="muted">
        最近已记录的要点中暂无遗漏。
      </p>
      <template v-if="progress.lost.length"
        ><h3>需要回顾的要点</h3>
        <p>{{ progress.lost.join("、") }}</p></template
      >
    </template>
    <p v-else class="notice">
      所选记录未保存逐项覆盖信息，请结合原始作答和评分依据查看。
    </p>
  </section>
</template>
