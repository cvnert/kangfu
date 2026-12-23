<script setup lang="ts">
import AppSelect from "../../components/AppSelect.vue";
import { computed, ref, watch } from "vue";
import { useRoute } from "vue-router";
import { useTeacher } from "../../core/data";
import { api, errorText } from "../../core/api";
import type { JourneyDraft, JourneyVersion } from "../../core/journey";
import type { Assignment } from "../../core/types";
import { date } from "../../core/format";
import Metric from "../../components/Metric.vue";
import PageHead from "../../components/PageHead.vue";
import Empty from "../../components/Empty.vue";
import Modal from "../../components/Modal.vue";
import AppIcon from "../../components/AppIcon.vue";
import AssignmentDeadline from "../../components/AssignmentDeadline.vue";
const store = useTeacher(),
  route = useRoute(),
  edit = ref<{
    id: string;
    title: string;
    case_id: string;
    class_ids: string[];
    deadline: string;
    kind: "practice" | "exam" | "journey";
    journey_version_id: string;
    exam_minutes: number;
  } | null>(null),
  error = ref(""),
  busy = ref(false);
const search = ref(""),
  status = ref(""),
  classID = ref("");
const deadlineOpen = ref(false);
const rows = computed(() =>
  store.data.assignments.filter(
    (a) =>
      a.semester_id === store.semester &&
      (!search.value || a.title.includes(search.value)) &&
      (!status.value || a.status === status.value) &&
      (!classID.value || a.class_ids?.includes(classID.value)),
  ),
);
const classrooms = computed(() => store.classes.filter((c) => !c.is_archived));
const classSizes = computed(() => {
  const counts: Record<string, number> = {};
  for (const s of store.students)
    counts[s.class_id] = (counts[s.class_id] || 0) + 1;
  return counts;
});
function open(a?: Assignment) {
  deadlineOpen.value = false;
  edit.value = {
    id: a?.id || "",
    title: a?.title || "",
    case_id: a?.case_id || String(route.query.case || ""),
    class_ids: [...(a?.class_ids || [])],
    kind:
      a?.journey_version_id || route.query.journey
        ? "journey"
        : a?.exam_minutes
          ? "exam"
          : "practice",
    journey_version_id:
      a?.journey_version_id || String(route.query.journey || ""),
    exam_minutes: a?.exam_minutes || 10,
    deadline: a?.deadline
      ? new Date(
          new Date(a.deadline).getTime() -
            new Date(a.deadline).getTimezoneOffset() * 60000,
        )
          .toISOString()
          .slice(0, 16)
      : "",
  };
  error.value = "";
}
async function save() {
  if (!edit.value) return;
  busy.value = true;
  error.value = "";
  try {
    const a = edit.value;
    if (!a.class_ids.length) throw new Error("请至少选择一个班级");
    if (a.kind === "journey" && !a.journey_version_id)
      throw new Error("请先审核发布阶段资料并选择版本");
    const deadline = a.deadline ? new Date(a.deadline).toISOString() : null;
    if (a.id && a.kind === "exam") {
      await api(`/v1/teacher/assignments/${a.id}`, "PATCH", { title: a.title });
      await store.load(true);
    } else if (a.id) {
      const old = store.data.assignments.find((x) => x.id === a.id)!;
      await store.sync({
        assignments: [
          { ...old, title: a.title, class_ids: a.class_ids, deadline },
        ],
      });
    } else {
      await api("/v1/teacher/assignments", "POST", {
        title: a.title,
        semester_id: store.semester,
        case_id: a.case_id,
        class_ids: a.class_ids,
        deadline,
        exam_minutes: a.kind === "exam" ? a.exam_minutes : 0,
        journey_version_id: a.kind === "journey" ? a.journey_version_id : null,
      });
      await store.load(true);
    }
    edit.value = null;
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
async function close(a: Assignment) {
  if (!confirm(`${a.status === "ongoing" ? "结束" : "重新开启"}“${a.title}”？`))
    return;
  busy.value = true;
  error.value = "";
  try {
    await api(`/v1/teacher/assignments/${a.id}`, "PATCH", {
      status: a.status === "ongoing" ? "closed" : "ongoing",
    });
    await store.load(true);
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
const versions = ref<JourneyVersion[]>([]),
  loadingVersions = ref(false);
watch(
  () => [edit.value?.case_id, edit.value?.kind],
  async ([caseID, kind], _, cleanup) => {
    let cancelled = false;
    cleanup(() => {
      cancelled = true;
    });
    versions.value = [];
    loadingVersions.value = false;
    if (!caseID || kind !== "journey") return;
    loadingVersions.value = true;
    try {
      const d = await api<JourneyDraft>(`/v1/teacher/cases/${caseID}/journey`);
      if (cancelled) return;
      versions.value = d.versions;
      if (
        edit.value &&
        !d.versions.some((v) => v.id === edit.value!.journey_version_id)
      )
        edit.value.journey_version_id = d.versions[0]?.id || "";
    } catch (e) {
      if (!cancelled) error.value = errorText(e);
    } finally {
      if (!cancelled) loadingVersions.value = false;
    }
  },
);
if (route.query.case) open();
</script>
<template>
  <PageHead
    title="作业管理"
    description="将已发布病例下发给班级，关联学生实训提交与完成进度。"
    ><button
      class="primary"
      :disabled="!!store.current?.is_archived"
      @click="open()"
    >
      ＋ 布置作业
    </button></PageHead
  >
  <p v-if="error && !edit" class="error">{{ error }}</p>
  <div class="metrics">
    <Metric
      label="本学期作业"
      :value="
        store.data.assignments.filter((a) => a.semester_id === store.semester)
          .length
      "
    /><Metric
      label="进行中"
      :value="
        store.data.assignments.filter(
          (a) => a.semester_id === store.semester && a.status === 'ongoing',
        ).length
      "
      tone="green"
    /><Metric
      label="已结束"
      :value="
        store.data.assignments.filter(
          (a) => a.semester_id === store.semester && a.status !== 'ongoing',
        ).length
      "
    />
  </div>
  <div class="toolbar">
    <input
      v-model="search"
      placeholder="搜索作业名称"
      aria-label="搜索作业"
    /><AppSelect
      v-model="status"
      label="作业状态"
      :options="[
        { label: '全部状态', value: '' },
        { label: '进行中', value: 'ongoing' },
        { label: '已结束', value: 'closed' },
      ]"
    /><AppSelect
      v-model="classID"
      label="下发班级"
      :options="[
        { label: '全部班级', value: '' },
        ...store.classes.map((c) => ({ label: String(c.name), value: c.id })),
      ]"
    /><button
      @click="
        search = '';
        status = '';
        classID = '';
      "
    >
      重置条件
    </button>
  </div>
  <section class="panel table-panel">
    <div v-if="rows.length" class="table-scroll">
      <table>
        <thead>
          <tr>
            <th>作业</th>
            <th>病例</th>
            <th>下发班级</th>
            <th>截止时间</th>
            <th>状态</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="a in rows" :key="a.id">
            <td>
              <RouterLink :to="`/teacher/assignments/${a.id}`"
                ><strong>{{ a.title }}</strong></RouterLink
              >
              <p v-if="a.journey_version_id" class="muted">康复全周期实训</p>
              <p v-if="a.exam_minutes" class="muted">
                问诊考站 · {{ a.exam_minutes }} 分钟
              </p>
            </td>
            <td>
              {{
                store.data.cases.find((c) => c.id === a.case_id)?.title ||
                a.case_id
              }}
            </td>
            <td>
              {{
                (a.class_ids || [])
                  .map(
                    (id) =>
                      store.data.classes.find((c) => c.id === id)?.name || id,
                  )
                  .join("、")
              }}
            </td>
            <td>{{ a.deadline ? date(a.deadline) : "不限时" }}</td>
            <td>
              <span
                class="badge"
                :class="a.status === 'ongoing' ? 'good' : 'warn'"
                >{{ a.status === "ongoing" ? "进行中" : "已结束" }}</span
              >
            </td>
            <td>
              <div class="actions">
                <RouterLink :to="`/teacher/assignments/${a.id}`"
                  >查看进度</RouterLink
                ><template v-if="!store.current?.is_archived"
                  ><button
                    class="text-button"
                    :disabled="busy"
                    @click="open(a)"
                  >
                    编辑</button
                  ><button
                    v-if="!a.exam_minutes || a.status === 'ongoing'"
                    class="text-button"
                    :disabled="busy"
                    @click="close(a)"
                  >
                    {{ a.status === "ongoing" ? "结束" : "重开" }}
                  </button></template
                >
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <Empty
      v-else
      title="当前学期还没有作业"
      description="病例发布后，可选择班级布置实训作业。"
    />
  </section>
  <Modal
    v-if="edit"
    :title="edit.id ? '编辑作业' : '布置作业'"
    panel-class="assignment-modal"
    portal-id="assignment-date-layer"
    :close-on-escape="!deadlineOpen"
    @close="!busy && (edit = null)"
  >
    <div class="assignment-intro">
      <p>选择实训病例和接收班级，安排本次学习任务。</p>
      <span v-if="store.current" class="assignment-semester">
        <AppIcon name="calendar" :size="14" />{{ store.current.name }}
      </span>
    </div>
    <form
      id="assignment-editor"
      class="assignment-form"
      :aria-busy="busy"
      @submit.prevent="save"
    >
      <label>
        <span
          >作业名称
          <span class="assignment-required" aria-hidden="true">*</span></span
        >
        <input
          v-model="edit.title"
          required
          maxlength="150"
          :disabled="busy"
          placeholder="例如：脑卒中康复综合实训"
        /> </label
      ><label
        ><span
          >实训病例
          <span class="assignment-required" aria-hidden="true">*</span></span
        ><AppSelect
          v-model="edit.case_id"
          label="实训病例"
          required
          :disabled="busy || !!edit.id"
          :options="[
            { label: '请选择已发布病例', value: '' },
            ...store.data.cases
              .filter((x) => x.status === 'published')
              .map((c) => ({ label: String(c.title), value: c.id })),
          ]"
      /></label>
      <AppSelect
        v-if="!edit.id"
        v-model="edit.kind"
        label="作业类型"
        :disabled="busy"
        :options="[
          { label: '普通实训作业', value: 'practice' },
          { label: '康复全周期实训', value: 'journey' },
          { label: '模拟考站（问诊）', value: 'exam' },
        ]"
      />
      <label v-if="!edit.id && edit.kind === 'journey'"
        >阶段资料版本<select
          v-model="edit.journey_version_id"
          required
          :disabled="busy || loadingVersions"
        >
          <option value="">请选择已审核发布的版本</option>
          <option v-for="v in versions" :key="v.id" :value="v.id">
            版本 {{ v.revision }}
          </option></select
        ><RouterLink
          v-if="edit.case_id"
          :to="`/teacher/journeys/cases/${edit.case_id}`"
          >配置或发布阶段资料</RouterLink
        ></label
      >
      <label v-if="!edit.id && edit.kind === 'exam'">
        <span>问诊考站时长（分钟）</span>
        <input
          v-model.number="edit.exam_minutes"
          type="number"
          min="1"
          max="120"
          step="1"
          required
          :disabled="busy"
        />
        <small class="assignment-help"
          >每位学生可进站一次，交卷后查看评分和解析。</small
        >
      </label>
      <p v-else-if="edit.id && edit.kind === 'exam'" class="muted">
        问诊考站 · 限时 {{ edit.exam_minutes }} 分钟。下发后可修改名称。
      </p>
      <fieldset
        class="assignment-classes"
        :disabled="busy || (!!edit.id && edit.kind === 'exam')"
      >
        <legend>
          下发班级 <span class="assignment-required" aria-hidden="true">*</span
          ><span class="assignment-optional">可多选</span>
        </legend>
        <div v-if="classrooms.length" class="assignment-class-grid">
          <label
            v-for="c in classrooms"
            :key="c.id"
            class="assignment-class"
            :class="{ selected: edit.class_ids.includes(c.id) }"
          >
            <input
              v-model="edit.class_ids"
              type="checkbox"
              :value="c.id"
              :aria-label="c.name"
            />
            <span class="assignment-class-info">
              <strong>{{ c.name }}</strong>
              <small
                ><AppIcon name="students" :size="13" />{{
                  classSizes[c.id] || 0
                }}
                名学生</small
              >
            </span>
          </label>
        </div>
        <p v-else class="assignment-empty">
          当前学期暂无可下发的班级，请先在班级管理中添加。
        </p>
      </fieldset>
      <div class="assignment-deadline-field">
        <label for="assignment-deadline"
          >截止时间 <span class="assignment-optional">选填</span></label
        >
        <AssignmentDeadline
          v-model="edit.deadline"
          :disabled="busy || (!!edit.id && edit.kind === 'exam')"
          @visible-change="deadlineOpen = $event"
        />
        <small id="assignment-deadline-hint" class="assignment-help"
          >留空则不设置截止时间。</small
        >
      </div>
      <p v-if="error" class="error" role="alert">{{ error }}</p>
    </form>
    <template #footer>
      <span class="assignment-selection" aria-live="polite"
        >已选 <strong>{{ edit.class_ids.length }}</strong> 个班级</span
      >
      <div class="assignment-actions">
        <button :disabled="busy" @click="edit = null">取消</button>
        <button
          class="primary"
          type="submit"
          form="assignment-editor"
          :disabled="busy"
        >
          {{ busy ? "保存中…" : "保存并下发" }}
        </button>
      </div>
    </template>
  </Modal>
</template>
