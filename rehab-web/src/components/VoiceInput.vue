<script setup lang="ts">
import { ref, onBeforeUnmount } from "vue";
defineProps<{ disabled?: boolean }>();
const emit = defineEmits<{ text: [value: string] }>(),
  listening = ref(false),
  error = ref("");
interface Recognition {
  lang: string;
  continuous: boolean;
  interimResults: boolean;
  onresult:
    | ((e: {
        results: ArrayLike<{ isFinal: boolean; 0: { transcript: string } }>;
      }) => void)
    | null;
  onerror: ((e: { error: string }) => void) | null;
  onend: (() => void) | null;
  start: () => void;
  stop: () => void;
  abort: () => void;
}
const ctor = window as unknown as {
  SpeechRecognition?: new () => Recognition;
  webkitSpeechRecognition?: new () => Recognition;
};
const Constructor = ctor.SpeechRecognition || ctor.webkitSpeechRecognition;
let recognition: Recognition | undefined;
function toggle() {
  if (listening.value) {
    recognition?.stop();
    return;
  }
  if (!Constructor) {
    error.value = "当前浏览器不支持语音输入，请使用文字输入。";
    return;
  }
  error.value = "";
  recognition = new Constructor();
  recognition.lang = "zh-CN";
  recognition.continuous = false;
  recognition.interimResults = false;
  recognition.onresult = (e) => {
    for (let i = 0; i < e.results.length; i++)
      if (e.results[i]!.isFinal) emit("text", e.results[i]![0].transcript);
  };
  recognition.onerror = (e) => {
    listening.value = false;
    error.value =
      e.error === "not-allowed"
        ? "请允许麦克风权限后重试。"
        : "语音识别未完成，请重试或改用文字。";
  };
  recognition.onend = () => {
    listening.value = false;
  };
  try {
    recognition.start();
    listening.value = true;
  } catch {
    error.value = "无法启动麦克风，请检查浏览器权限。";
  }
}
onBeforeUnmount(() => recognition?.abort());
</script>
<template>
  <div>
    <button
      type="button"
      :disabled="disabled"
      :aria-pressed="listening"
      @click="toggle"
    >
      {{ listening ? "停止录音" : "语音输入" }}</button><small
      v-if="error"
      role="status"
      >{{ error }}</small
    >
  </div>
</template>
