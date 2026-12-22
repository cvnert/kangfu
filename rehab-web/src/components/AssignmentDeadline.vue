<script setup lang="ts">
import { onMounted, ref } from "vue";
import ElDatePicker from "element-plus/es/components/date-picker/index";
import ElConfigProvider from "element-plus/es/components/config-provider/index";
import zhCn from "element-plus/es/locale/lang/zh-cn";
import "element-plus/es/components/date-picker/style/css";
import "../styles/deadline.css";

defineProps<{ modelValue: string; disabled?: boolean }>();
// The modal's popup layer must be in the DOM before Element Plus teleports.
const mounted = ref(false);
onMounted(() => {
  mounted.value = true;
});
const emit = defineEmits<{
  "update:modelValue": [value: string];
  "visible-change": [visible: boolean];
}>();
</script>
<template>
  <ElConfigProvider :locale="zhCn">
    <ElDatePicker
      v-if="mounted"
      id="assignment-deadline"
      class="assignment-deadline-picker"
      :model-value="modelValue || undefined"
      :disabled="disabled"
      type="datetime"
      format="YYYY-MM-DD HH:mm"
      value-format="YYYY-MM-DD[T]HH:mm"
      date-format="YYYY-MM-DD"
      time-format="HH:mm"
      placeholder="选择截止日期和时间"
      aria-label="截止时间"
      aria-describedby="assignment-deadline-hint"
      clearable
      :save-on-blur="false"
      :show-now="false"
      placement="bottom-start"
      :fallback-placements="['top-start', 'bottom-end', 'top-end']"
      append-to="#assignment-date-layer"
      popper-class="assignment-date-popper"
      @update:model-value="
        emit('update:modelValue', typeof $event === 'string' ? $event : '')
      "
      @visible-change="emit('visible-change', $event)"
    />
  </ElConfigProvider>
</template>
