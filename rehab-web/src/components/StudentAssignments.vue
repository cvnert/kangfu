<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from "vue";
import { useStudent } from "../core/data";
import { errorText } from "../core/api";
import { date } from "../core/format";
import { studentAssignmentRows } from "../core/studentAssignments";
import { useTable } from "../core/table";
import AppSelect from "./AppSelect.vue";
import Empty from "./Empty.vue";
import Pager from "./Pager.vue";

const store = useStudent();
const search = ref(""),
  state = ref(""),
  busy = ref(false),
  error = ref("");
const now = ref(Date.now());
const timer = setInterval(() => {
  now.value = Date.now();
}, 30_000);
onBeforeUnmount(() => clearInterval(timer));
const all = computed(() =>
  studentAssignmentRows(
    store.assignments,
    store.cases,
    store.submissions,
    now.value,
  ),
);
const rows = computed(() => {
  const query = search.value.trim().toLocaleLowerCase();
  return all.value.filter(
    (a) =>
      (!state.value || a.state === state.value) &&
      (!query ||
        `${a.title} ${a.caseTitle}`.toLocaleLowerCase().includes(query)),
  );
});
const { page, size, visible } = useTable(rows);
watch([search, state], () => {
  page.value = 1;
});
const states: Record<string, string> = {
  ongoing: "进行中",
  expired: "已截止",
  closed: "已结束",
};
function reset() {
  search.value = "";
  state.value = "";
}
async function refresh() {
  if (busy.value) return;
  busy.value = true;
  error.value = "";
  try {
    await store.load(true);
    now.value = Date.now();
  } catch (e) {
    error.value = `暂时无法刷新作业，已保留当前列表。${errorText(e)}`;
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <section
    class="panel student-assignments"
    aria-labelledby="student-assignments-title"
    :aria-busy="busy"
  >
    <div class="panel-title assignment-list-heading">
      <div>
        <h2 id="student-assignments-title">全部作业</h2>
        <p class="muted">
          查看教师下发给你的全部作业，包括进行中、已截止和已结束的任务。
        </p>
      </div>
      <span class="assignment-total" aria-live="polite"
        >共 {{ all.length }} 份作业</span
      >
    </div>
    <div class="toolbar assignment-list-toolbar">
      <input
        v-model="search"
        type="search"
        aria-label="搜索作业或病例"
        placeholder="搜索作业名称、病例…"
      />
      <AppSelect
        v-model="state"
        label="作业状态"
        :options="[
          { label: '全部状态', value: '' },
          { label: '进行中', value: 'ongoing' },
          { label: '已截止', value: 'expired' },
          { label: '已结束', value: 'closed' },
        ]"
      />
      <button v-if="search || state" @click="reset">重置筛选</button>
      <button class="assignment-refresh" :disabled="busy" @click="refresh">
        {{ busy ? "刷新中…" : "刷新列表" }}
      </button>
    </div>
    <p v-if="error" class="error" role="alert">{{ error }}</p>
    <div v-if="rows.length" class="table-scroll">
      <table aria-label="我的全部作业">
        <thead>
          <tr>
            <th scope="col">作业名称</th>
            <th scope="col">关联病例</th>
            <th scope="col">截止时间</th>
            <th scope="col">作业状态</th>
            <th scope="col">完成进度</th>
            <th scope="col">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="a in visible" :key="a.id">
            <td data-label="作业名称" class="assignment-name">
              <strong>{{ a.title }}</strong>
              <small v-if="a.journey_version_id" class="muted"
                >全周期实训 · 问诊、初评、复评</small
              >
              <small v-if="a.exam_minutes" class="muted"
                >问诊考站 · {{ a.exam_minutes }} 分钟</small
              >
            </td>
            <td data-label="关联病例" class="assignment-case">
              {{ a.caseTitle }}
            </td>
            <td data-label="截止时间">
              {{ a.deadline ? date(a.deadline) : "不限时" }}
            </td>
            <td data-label="作业状态">
              <span
                class="badge"
                :class="a.state === 'ongoing' ? 'good' : 'warn'"
                >{{ states[a.state] }}</span
              >
            </td>
            <td data-label="完成进度">
              <div class="assignment-progress">
                <span
                  >{{
                    a.completed === a.totalModules
                      ? "已完成"
                      : a.completed
                        ? "已提交"
                        : a.exam_started
                          ? "已进站"
                          : "未开始"
                  }}
                  · {{ a.completed }} / {{ a.totalModules }} 项</span
                >
                <progress
                  :value="a.completed"
                  :max="a.totalModules"
                  :aria-label="`${a.title}已提交 ${a.completed} / ${a.totalModules} 个环节`"
                />
              </div>
            </td>
            <td data-label="操作">
              <RouterLink
                v-if="a.canOpen || a.exam_minutes"
                class="button-link"
                :class="{
                  primary:
                    a.state === 'ongoing' && a.completed < a.totalModules,
                }"
                :to="{
                  path: a.journey_version_id
                    ? `/student/journeys/${a.id}`
                    : `/student/practice/${a.case_id}/${a.state === 'ongoing' ? a.nextModule : 'inquiry'}`,
                  query: { assignment: a.id },
                }"
              >
                {{
                  a.exam_minutes
                    ? a.completed
                      ? "查看成绩"
                      : a.exam_started
                        ? "查看考站"
                        : a.state === "ongoing"
                          ? "进入考站"
                          : "查看考站"
                    : a.state !== "ongoing" || a.completed === a.totalModules
                      ? "查看作业"
                      : a.completed
                        ? "继续作业"
                        : "进入作业"
                }}
              </RouterLink>
              <span
                v-else
                class="muted"
                title="关联病例暂不可用，请联系教师确认"
                >病例暂不可用</span
              >
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <Empty
      v-else
      :title="all.length ? '没有符合条件的作业' : '暂无布置的作业'"
      :description="
        all.length
          ? '尝试更换关键词，或重置筛选查看全部作业。'
          : '教师向你所在班级下发作业后，会在这里显示；也可以先进行自主实训。'
      "
    />
    <Pager
      v-if="rows.length"
      v-model:page="page"
      v-model:size="size"
      :total="rows.length"
    />
  </section>
</template>
<style scoped>
.assignment-list-heading {
  align-items: flex-start;
  gap: 16px;
}
.assignment-list-heading p {
  margin: 8px 0 0;
  font-size: 13px;
}
.assignment-total {
  flex-shrink: 0;
  color: var(--muted);
  font-size: 13px;
  padding-top: 3px;
}
.assignment-list-toolbar {
  margin: 22px 0 18px;
}
.assignment-list-toolbar > input {
  width: 280px;
}
.assignment-refresh {
  margin-left: auto;
}
table {
  table-layout: fixed;
}
th:nth-child(1) {
  width: 21%;
}
th:nth-child(2) {
  width: 24%;
}
th:nth-child(3) {
  width: 16%;
}
th:nth-child(4) {
  width: 10%;
}
th:nth-child(5) {
  width: 17%;
}
th:nth-child(6) {
  width: 12%;
}
td {
  overflow-wrap: anywhere;
}
.assignment-progress {
  display: grid;
  gap: 7px;
  font-size: 12px;
}
progress {
  display: block;
  width: 100%;
  max-width: 140px;
  height: 5px;
  border: 0;
  border-radius: 4px;
  overflow: hidden;
  background: #edf1f6;
}
progress::-webkit-progress-bar {
  background: #edf1f6;
}
progress::-webkit-progress-value {
  background: var(--green);
  border-radius: 4px;
}
progress::-moz-progress-bar {
  background: var(--green);
}
td .button-link {
  white-space: nowrap;
  padding: 8px 12px;
}
@media (min-width: 761px) and (max-width: 1150px) {
  table {
    min-width: 840px;
  }
}
@media (max-width: 760px) {
  .assignment-list-heading {
    flex-wrap: wrap;
    gap: 8px;
  }
  .assignment-list-toolbar > input {
    width: 100%;
    flex: 1 1 100%;
  }
  .assignment-refresh {
    margin-left: 0;
  }
  table,
  tbody {
    display: block;
  }
  thead {
    display: none;
  }
  tr {
    display: block;
    padding: 14px 0;
    border-top: 1px solid var(--line);
  }
  td {
    display: grid;
    grid-template-columns: 72px minmax(0, 1fr);
    gap: 12px;
    border: 0;
    padding: 7px 0;
    align-items: start;
  }
  td::before {
    content: attr(data-label);
    color: var(--muted);
    font-size: 12px;
  }
  td .badge,
  td .button-link {
    justify-self: start;
  }
  td .button-link {
    min-height: 44px;
  }
  .assignment-name strong {
    font-size: 14px;
  }
}
</style>
