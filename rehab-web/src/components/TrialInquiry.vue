<script setup lang="ts">
import { ref, nextTick } from "vue";
import { api, errorText } from "../core/api";
import Modal from "./Modal.vue";
import type { Case, Guidance } from "../core/types";
import RelationshipMeters from "./RelationshipMeters.vue";
const props = defineProps<{ item: Case }>();
defineEmits<{ close: [] }>();
const busy = ref(false),
  family = ref(false),
  text = ref(""),
  error = ref(""),
  log = ref<HTMLElement>();
const messages = ref<{ role: string; text: string }[]>([]);
const guide = ref<Guidance>();
let memory: unknown = {};
async function ask(auto = false) {
  if (busy.value) return;
  busy.value = true;
  error.value = "";
  const prompts = auto
    ? [
        "您目前最想解决的困难是什么？",
        "日常生活中哪些事需要家人帮助？",
        "您希望先改善哪项活动？",
      ]
    : [text.value.trim()];
  for (const prompt of prompts) {
    if (!prompt) break;
    const message = (family.value ? "【问家属】" : "") + prompt;
    try {
      const result = await api<{
        reply: string;
        memory: unknown;
        speaker: string;
        guidance: Guidance;
      }>("/v1/teacher/preview", "POST", {
        case: props.item,
        message,
        history: messages.value,
        memory,
      });
      messages.value.push(
        { role: "user", text: message },
        { role: result.speaker, text: result.reply },
      );
      guide.value = result.guidance;
      memory = result.memory;
      if (!auto) text.value = "";
      await nextTick();
      if (log.value) log.value.scrollTop = log.value.scrollHeight;
    } catch (e) {
      error.value = errorText(e);
      break;
    }
  }
  busy.value = false;
}
function reset() {
  memory = {};
  messages.value = [];
  guide.value = undefined;
  error.value = "";
  text.value = "";
}
</script>
<template>
  <Modal wide title="发布前试问" @close="!busy && $emit('close')">
    <form class="form-stack" @submit.prevent="ask()">
      <p class="muted">
        使用当前编辑内容。试问不产生学生记录，关闭窗口即清空。
      </p>
      <div class="actions">
        <button type="button" :disabled="busy" @click="ask(true)">
          自动试问 3 轮</button
        ><button type="button" :disabled="busy" @click="reset">重新试问</button>
        <label v-if="item.content.familyRole" class="check"
          ><input type="checkbox" v-model="family" :disabled="busy" />问家属（{{
            item.content.familyRole
          }}）</label
        >
      </div>
      <div ref="log" class="log">
        <p v-for="(m, i) in messages" :key="i" class="evidence">
          <strong
            >{{
              m.role === "family"
                ? "家属"
                : m.role === "user"
                  ? "教师"
                  : "患者"
            }}　</strong
          >{{ m.text }}
        </p>
        <p v-if="busy" role="status">正在模拟回复…</p>
      </div>
      <div v-if="guide" class="form-stack">
        <div class="actions">
          <b>{{ guide.mood }}</b><RelationshipMeters
            v-if="guide.trust && guide.cooperation"
            :trust="guide.trust"
            :cooperation="guide.cooperation"
          />
        </div>
        <p>{{ guide.feedback }}</p>
        <p
          class="notice"
          v-if="
            Array.isArray(guide.missing_case_data) &&
            guide.missing_case_data.length
          "
        >
          需补充　{{ guide.missing_case_data.join("、") }}
        </p>
      </div>
      <p v-if="error" class="error">{{ error }}</p>
      <label
        >试问问题<input maxlength="1000" v-model="text" :disabled="busy"
      /></label>
      <button class="primary" :disabled="busy || !text.trim()">发送试问</button>
    </form>
  </Modal>
</template>
<style scoped>
.log {
  overflow: auto;
  max-height: 32vh;
}
.log:empty {
  display: none;
}
</style>
