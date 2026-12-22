<script setup lang="ts">
import { computed, nextTick, ref, watch, onBeforeUnmount } from "vue";
import { useRoute } from "vue-router";
import { useRevisions } from "../../core/revisions";
import { errorText } from "../../core/api";
import { date } from "../../core/format";
import { useStudent } from "../../core/data";
import { modules } from "../../core/types";
import { educationPoints } from "../../core/references";
import { patientSummary } from "../../core/patient";
import PracticeCoach from "../../components/PracticeCoach.vue";
import InquiryNotes from "../../components/InquiryNotes.vue";
import Inquiry from "../../components/practice/Inquiry.vue";
import Assessment from "../../components/practice/Assessment.vue";
import Treatment from "../../components/practice/Treatment.vue";
import Education from "../../components/practice/Education.vue";
import Empty from "../../components/Empty.vue";
import AppIcon from "../../components/AppIcon.vue";
import InquiryExam from "../../components/practice/InquiryExam.vue";
const store = useStudent(),
  route = useRoute();
const c = computed(() => store.cases.find((x) => x.id === route.params.id));
const module = computed(() => String(route.params.module || "inquiry"));
const inquiry = ref<InstanceType<typeof Inquiry>>(),
  notes = ref<InstanceType<typeof InquiryNotes>>();
async function note(text: string, i: number) {
  referencesOpen.value = true;
  await nextTick();
  notes.value?.add(text, i);
}
function locate(i: number, text: string) {
  referencesOpen.value = false;
  inquiry.value?.locate(i, text);
}
const referencesOpen = ref(false);
const referenceToggle = ref<HTMLButtonElement>();
const referenceClose = ref<HTMLButtonElement>();
async function toggleReferences() {
  referencesOpen.value = !referencesOpen.value;
  await nextTick();
  (referencesOpen.value ? referenceClose : referenceToggle).value?.focus();
}
function closeReferences() {
  if (referencesOpen.value) void toggleReferences();
}
const assignment = computed(() =>
  store.assignments.find((a) => a.id === route.query.assignment),
);
const assignmentClosed = computed(
  () =>
    !!route.query.assignment &&
    (!assignment.value ||
      assignment.value.status !== "ongoing" ||
      !!(
        assignment.value.deadline &&
        new Date(assignment.value.deadline).getTime() < Date.now()
      )),
);
const revisionStore = useRevisions(),
  revisionLoading = ref(false),
  revisionError = ref("");
const clock = ref(Date.now());
const revisionTimer = setInterval(() => (clock.value = Date.now()), 1000);
onBeforeUnmount(() => clearInterval(revisionTimer));
const revision = computed(() =>
  revisionStore.rows.find((r) => r.id === route.query.revision),
);
const revisionOriginal = computed(() =>
  store.submissions.find((s) => s.id === revision.value?.original_id),
);
const validRevision = computed(
  () =>
    !!revision.value &&
    !revision.value.completed_id &&
    new Date(revision.value.deadline).getTime() > clock.value &&
    revision.value.case_id === c.value?.id &&
    revision.value.module === module.value &&
    (revision.value.assignment_id || "") === (route.query.assignment || ""),
);
const closed = computed(() =>
  route.query.revision ? !validRevision.value : assignmentClosed.value,
);
watch(
  () => route.query.revision,
  async (key) => {
    revisionError.value = "";
    if (!key) return;
    revisionLoading.value = true;
    try {
      await revisionStore.load();
    } catch (e) {
      revisionError.value = errorText(e);
    } finally {
      revisionLoading.value = false;
    }
  },
  { immediate: true },
);
</script>
<template>
  <InquiryExam
    v-if="assignment?.exam_minutes"
    :assignment="assignment"
    :case-data="store.cases.find((item) => item.id === assignment?.case_id)"
  />
  <div
    v-else
    class="practice-page"
    :class="{ 'conversation-page': ['inquiry', 'education'].includes(module) }"
  >
    <div class="practice-toolbar">
      <div class="practice-context">
        <RouterLink
          class="button-link"
          :to="
            route.query.assignment
              ? { path: '/student/cases', query: { tab: 'assignments' } }
              : '/student/cases'
          "
          >{{
            route.query.assignment ? "‹ 返回作业列表" : "‹ 返回病例列表"
          }}</RouterLink><span
          class="practice-context-label"
          :title="assignment?.title || '自主实训'"
          >{{ assignment?.title || "自主实训" }}</span
        >
      </div>
      <nav
        v-if="c && !route.query.revision"
        class="practice-header"
        aria-label="实训环节"
      >
        <RouterLink
          v-for="m in modules"
          :key="m.id"
          :to="{
            path: `/student/practice/${c.id}/${m.id}`,
            query: route.query,
          }"
          :class="{ active: module === m.id }"
          :aria-current="module === m.id ? 'step' : undefined"
          >{{ m.name }}</RouterLink
        >
      </nav>
      <button
        v-if="c"
        ref="referenceToggle"
        class="reference-toggle"
        aria-label="病例资料与提示"
        aria-controls="practice-references"
        :aria-expanded="referencesOpen"
        @click="toggleReferences"
      >
        <AppIcon name="cases" :size="16" />病例资料与提示
      </button>
    </div>
    <Empty
      v-if="!c"
      title="病例暂不可用"
      description="该病例可能已下架，请联系教师确认。"
    /><template v-else>
      <section v-if="route.query.revision" class="panel form-stack">
        <h2>
          按教师要求修改 ·
          {{
            revisionLoading
              ? "加载中…"
              : validRevision
                ? "进行中"
                : "暂不可提交"
          }}
        </h2>
        <p v-if="revision" class="text-pre">{{ revision.reason }}</p>
        <p v-if="revision">重交截止 {{ date(revision.deadline) }}</p>
        <p v-if="revisionError" class="error">{{ revisionError }}</p>
        <RouterLink to="/student/revisions">查看修改任务与原作答</RouterLink>
      </section>
      <p
        v-if="closed && !route.query.revision"
        class="notice"
        style="margin-bottom: 16px"
      >
        该作业已结束或不在有效期内，可以查看病例和填写草稿，暂不能提交作业。
      </p>
      <div
        class="practice-layout"
        :class="{ 'references-open': referencesOpen }"
      >
        <aside
          :inert="!referencesOpen"
          :aria-hidden="!referencesOpen"
          id="practice-references"
          class="practice-aside"
          role="region"
          aria-label="病例资料与提示"
          @keydown.esc.stop="closeReferences"
        >
          <div class="reference-heading">
            <h2>病例资料与提示</h2>
            <button
              ref="referenceClose"
              class="icon-button"
              aria-label="收起病例资料"
              @click="closeReferences"
            >
              <AppIcon name="close" :size="16" />
            </button>
          </div>
          <div class="reference-content">
            <PracticeCoach
              v-if="c.content.coachMode !== 'independent'"
              :key="
                c.id +
                module +
                String(route.query.rehearse || route.query.assignment || 'self')
              "
              :case-id="c.id"
              :module="module"
              :scope="
                c.id +
                '.' +
                String(route.query.rehearse || route.query.assignment || 'self')
              "
              :session="inquiry?.session"
            /><InquiryNotes
              :key="
                c.id +
                String(route.query.rehearse || route.query.assignment || 'self')
              "
              ref="notes"
              :case-id="c.id"
              :independent="c.content.coachMode === 'independent'"
              :module="module"
              :scope="
                c.id +
                '.' +
                String(route.query.rehearse || route.query.assignment || 'self')
              "
              @locate="locate"
            />
            <details open>
              <summary>患者病例</summary>
              <p>
                <strong>{{ patientSummary(c.patient) }}</strong><br />{{
                  c.content.chief
                }}
              </p>
              <p>{{ c.content.diagnosis }}</p>
            </details>
            <details>
              <summary>
                {{ module === "inquiry" ? "问诊目标" : "临床资料与康复要点" }}
              </summary>
              <template v-if="module === 'inquiry'"
                ><p>
                  了解起病经过、功能困难、生活自理能力、家庭支持和患者目标。围绕真实生活情境追问，确认理解后总结。
                </p></template
              ><template v-else
                ><p
                  v-for="key in ['present', 'past', 'exam', 'assessment']"
                  :key="key"
                >
                  {{ c.content[key] }}
                </p></template
              >
            </details>
            <details v-if="module === 'inquiry'">
              <summary>问诊内容提纲</summary>
              <ol>
                <li>一般情况与主诉</li>
                <li>现病史、起病与诊治经过</li>
                <li>症状、手功能与日常生活能力</li>
                <li>既往疾病史和用药</li>
                <li>个人习惯、情绪、睡眠</li>
                <li>家庭支持、居家环境与跌倒风险</li>
                <li>患者期望与康复目标</li>
              </ol>
            </details>
            <details
              v-if="
                module === 'education' && c.content.coachMode !== 'independent'
              "
            >
              <summary>宣教要点</summary>
              <p v-if="c.content.education">{{ c.content.education }}</p>
              <ul>
                <li v-for="point in educationPoints" :key="point">
                  {{ point }}
                </li>
              </ul>
              <p class="muted">
                回答患者与家属的问题时应以当前病例资料为依据，不确定的信息需说明并核对。
              </p>
            </details>
            <details>
              <summary>学习提示</summary>
              <p v-if="module === 'assessment'">
                按身体结构与功能、活动、参与、环境与个人因素四个维度选择评定项目，并写明理由。若有模拟任务，请依据教师提供的表现和标准选分。
              </p>
              <p v-else-if="module === 'treatment'">
                目标应具体、可测量并注明时限。每项技术说明针对的问题、选择依据、实施方法与安全措施。
              </p>
              <p v-else-if="module === 'education'">
                分别与患者和家属对话，切换话题后可以回来继续。讲解后请对方用自己的话复述，发现误解时再换种说法。
              </p>
              <p v-else>
                一次聚焦一个问题；患者回答不清时，用喝水、穿衣或转移等具体活动帮助描述。
              </p>
            </details>
          </div>
        </aside>
        <div
          v-if="!route.query.revision || (!revisionLoading && validRevision)"
          :key="
            String(route.query.revision || route.query.assignment || 'self')
          "
          class="practice-operation"
        >
          <Inquiry
            ref="inquiry"
            @note="note"
            v-if="module === 'inquiry'"
            :key="
              c.id +
              String(route.query.rehearse || route.query.assignment || '')
            "
            :case-data="c"
            :closed="closed"
          /><Assessment
            v-else-if="module === 'assessment'"
            :initial="
              route.query.revision ? revisionOriginal?.payload : undefined
            "
            :case-data="c"
            :closed="closed"
          /><Treatment
            v-else-if="module === 'treatment'"
            :initial="
              route.query.revision ? revisionOriginal?.payload : undefined
            "
            :case-data="c"
            :closed="closed"
          /><Education
            v-else-if="module === 'education'"
            :key="c.id + String(route.query.assignment || 'self')"
            :case-data="c"
            :closed="closed"
          /><Empty v-else title="请选择实训环节" />
        </div></div
    ></template>
  </div>
</template>
