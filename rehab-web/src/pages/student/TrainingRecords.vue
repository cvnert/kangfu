<script setup lang="ts">
import { ref, onMounted } from "vue";
import { useRoute } from "vue-router";
import { api, errorText } from "../../core/api";
import { modules } from "../../core/types";
import { date } from "../../core/format";
import type { TrainingRecord } from "../../core/trainingRecords";
import TrainingQuestion from "../../components/TrainingQuestion.vue";
import PageHead from "../../components/PageHead.vue";
import Empty from "../../components/Empty.vue";
const rows = ref<TrainingRecord[]>([]),
  filter = ref("all"),
  module = ref(""),
  selected = ref(String(useRoute().query.id || "")),
  busy = ref(false),
  error = ref(""),
  more = ref(false);
async function load(append = false) {
  if (busy.value) return;
  busy.value = true;
  error.value = "";
  try {
    const query = new URLSearchParams({
      module: module.value,
      wrong: filter.value === "wrong" ? "1" : "0",
      favorite: filter.value === "favorite" ? "1" : "0",
      offset: String(append ? rows.value.length : 0),
    });
    const r = await api<{ items: TrainingRecord[]; has_more: boolean }>(
      `/v1/student/training/records?${query}`,
    );
    rows.value = append ? [...rows.value, ...r.items] : r.items;
    more.value = r.has_more;
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
onMounted(() => load());
</script>
<template>
  <PageHead
    title="训练记录与错题本"
    description="保存每道题的作答、解析与练习历史。重练已有题目无需再次生成。"
    ><RouterLink class="button-link primary" to="/student/training"
      >练习新题</RouterLink
    ></PageHead
  >
  <TrainingQuestion
    v-if="selected"
    :key="selected"
    :id="selected"
    @updated="load()"
  />
  <section class="panel">
    <div class="toolbar">
      <label
        >范围
        <select v-model="filter" :disabled="busy" @change="load()">
          <option value="all">全部题目</option>
          <option value="wrong">错题 · 待复习</option>
          <option value="favorite">我的收藏</option>
        </select></label
      ><label
        >环节
        <select v-model="module" :disabled="busy" @change="load()">
          <option value="">全部环节</option>
          <option v-for="m in modules" :key="m.id" :value="m.id">
            {{ m.name }}
          </option>
        </select></label
      ><button :disabled="busy" @click="load()">刷新</button>
    </div>
    <p v-if="error" class="error" role="alert">{{ error }}</p>
    <div v-if="rows.length" class="table-scroll">
      <table>
        <thead>
          <tr>
            <th>题目</th>
            <th>练习情况</th>
            <th>状态</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in rows" :key="r.id">
            <td class="stem">
              <strong>{{ r.stem }}</strong>
              <p class="muted">
                {{ modules.find((m) => m.id === r.module)?.name }} ·
                {{ date(r.created_at) }}
              </p>
            </td>
            <td>
              已答 {{ r.attempts }} 次 · 答错 {{ r.wrong_attempts }} 次
              <p class="muted">
                {{
                  r.last_correct === null
                    ? "尚未作答"
                    : r.last_correct
                      ? "最近回答正确"
                      : "最近回答错误"
                }}
              </p>
            </td>
            <td>
              {{ r.mastered ? "已掌握" : "待练习 / 复习"
              }}<span v-if="r.favorite"> · 已收藏</span>
            </td>
            <td>
              <button
                :class="{ primary: selected === r.id }"
                @click="selected = r.id"
              >
                查看 / 重练
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <Empty v-else :title="busy ? '正在加载…' : '暂无符合条件的题目'" /><button
      v-if="more"
      :disabled="busy"
      @click="load(true)"
    >
      加载更多
    </button>
  </section>
</template>
<style scoped>
th,
td {
  min-width: 100px;
}
td:last-child {
  min-width: 120px;
}
.stem {
  min-width: 230px;
  max-width: 580px;
  white-space: normal;
  overflow-wrap: anywhere;
}
</style>
