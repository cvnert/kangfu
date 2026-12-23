<script setup lang="ts">
import { onMounted, ref } from "vue";
import { useRoute } from "vue-router";
import { api, errorText, ApiError } from "../../core/api";
import { useTeacher } from "../../core/data";
import type { JourneyView } from "../../core/journey";
import JourneyReport from "../../components/JourneyReport.vue";
import PageHead from "../../components/PageHead.vue";
const route = useRoute(),
  store = useTeacher(),
  view = ref<JourneyView | null>(null),
  busy = ref(false),
  error = ref(""),
  notice = ref("");
const grades = ref<
  { module: string; label: string; score: string | number; reason: string }[]
>([]);
const pending = ref<{
  request_id: string;
  reviews: { module: string; score: number; reason: string }[];
} | null>(null);
async function load() {
  view.value = await api(`/v1/teacher/journeys/${route.params.id}`);
  grades.value = view
    .value!.capabilities.filter((c) => c.module !== "education")
    .map((c) => ({
      module: c.module,
      label: c.label,
      score: c.score === null ? "" : String(c.score),
      reason:
        view.value!.reviews.find((r) => r.module === c.module)?.reason || "",
    }));
}
async function save() {
  busy.value = true;
  error.value = "";
  notice.value = "";
  try {
    if (!pending.value) {
      const reviews = grades.value
        .filter((g) => String(g.score).trim() !== "")
        .map((g) => ({
          module: g.module,
          score: Number(g.score),
          reason: g.reason.trim(),
        }));
      if (!reviews.length) throw new Error("请填写至少一项成绩");
      if (
        reviews.some(
          (g) =>
            !Number.isFinite(g.score) ||
            g.score < 0 ||
            g.score > 100 ||
            !g.reason,
        )
      )
        throw new Error("成绩为0至100分，每项需填写复核依据");
      pending.value = { request_id: crypto.randomUUID(), reviews };
    }
    view.value = await api(
      `/v1/teacher/journeys/${route.params.id}/review`,
      "POST",
      pending.value,
    );
    pending.value = null;
    notice.value = "复核已保存，成绩已计入对应能力。";
    await store.load(true);
    await load();
  } catch (e) {
    error.value = errorText(e);
    if (e instanceof ApiError && [403, 404, 409, 422].includes(e.status))
      pending.value = null;
  } finally {
    busy.value = false;
  }
}
onMounted(async () => {
  busy.value = true;
  try {
    await load();
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
});
</script>
<template>
  <PageHead
    title="全周期实训复核"
    :description="view ? `${view.patient.name} · ${view.stage_name}` : ''"
    ><RouterLink
      class="button-link"
      :to="
        view
          ? `/teacher/assignments/${view.assignment_id}`
          : '/teacher/journeys'
      "
      >返回学生进度</RouterLink
    ></PageHead
  >
  <p v-if="error" class="error" role="alert">{{ error }}</p>
  <p v-if="notice" role="status">{{ notice }}</p>
  <template v-if="view"
    ><section class="panel"><JourneyReport :view="view" /></section>
    <form
      v-if="view.stage === 'complete'"
      class="panel form-stack"
      @submit.prevent="save"
    >
      <h2>能力复核</h2>
      <p class="muted">
        请依据上方对话、观察和方案评分。留空表示暂不评分，0分会作为有效成绩记录。当前训练未开展宣教。
      </p>
      <p v-if="pending" class="notice">
        上次复核请求尚未确认，请点击保存按钮重试。确认结果后可继续修改。
      </p>
      <fieldset :disabled="busy || !!pending" class="review-fields">
        <label v-for="g in grades" :key="g.module"
          >{{ g.label
          }}<input
            v-model="g.score"
            type="number"
            min="0"
            max="100"
            step="0.1"
            :aria-label="`${g.label}成绩`"
            placeholder="暂未评分"
          /><textarea
            v-model="g.reason"
            maxlength="1500"
            rows="3"
            :aria-label="`${g.label}复核依据`"
            placeholder="引用对话、观察或方案，说明评价依据"
          />
        </label>
      </fieldset>
      <button class="primary" :disabled="busy">
        {{ busy ? "正在保存…" : "保存复核 / 重试" }}
      </button>
    </form>
    <p v-else class="notice">
      学生完成三阶段后，开放成绩复核。当前记录可查阅和导出。
    </p></template
  >
</template>
<style scoped>
.review-fields {
  border: 0;
  padding: 0;
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 20px;
}
.review-fields label {
  display: grid;
  gap: 10px;
}
@media (max-width: 700px) {
  .review-fields {
    grid-template-columns: 1fr;
  }
}
</style>
