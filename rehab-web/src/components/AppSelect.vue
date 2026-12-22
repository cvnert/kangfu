<script setup lang="ts" generic="T extends string | number | undefined">
import { computed, onMounted, ref } from "vue";
import {
  ElSelect,
  ElOption,
  type SelectInstance,
} from "element-plus/es/components/select/index";
import "element-plus/es/components/select/style/css";
import "../styles/select.css";

const props = defineProps<{
  modelValue: T;
  options: { label: string; value: string | number; disabled?: boolean }[];
  label: string;
  id?: string;
  required?: boolean;
  disabled?: boolean;
}>();
const emit = defineEmits<{
  "update:modelValue": [value: T];
  change: [value: T];
}>();
const host = ref<HTMLElement>();
const select = ref<SelectInstance>();
const popupTarget = ref<HTMLElement>();
const open = ref(false);
const attempted = ref(false);
const valid = computed(
  () =>
    props.modelValue !== "" &&
    props.options.some(
      (option) => option.value === props.modelValue && !option.disabled,
    ),
);
const invalid = computed(
  () => props.required && !props.disabled && attempted.value && !valid.value,
);
onMounted(() => {
  // Keep teleported menus inside the modal's focus and click boundary.
  popupTarget.value =
    host.value?.closest<HTMLElement>(".modal-backdrop") || document.body;
});
function update(value: unknown) {
  if (typeof value !== "string" && typeof value !== "number") return;
  emit("update:modelValue", value as T);
  emit("change", value as T);
}
function invalidSelection() {
  attempted.value = true;
  select.value?.focus();
}
function escape(event: KeyboardEvent) {
  if (!open.value) return;
  event.preventDefault();
  event.stopPropagation();
  select.value?.handleEsc();
}
</script>
<template>
  <span
    ref="host"
    class="app-select"
    :class="{ 'is-invalid': invalid }"
    @keydown.esc.capture="escape"
  >
    <ElSelect
      :id="id"
      ref="select"
      :model-value="modelValue"
      :aria-label="label"
      :disabled="disabled"
      :filterable="options.length > 8"
      :empty-values="[null, undefined]"
      :append-to="popupTarget"
      :fit-input-width="true"
      popper-class="app-select-popper"
      placeholder="请选择"
      no-data-text="暂无选项"
      no-match-text="没有匹配的选项"
      @update:model-value="update"
      @visible-change="open = $event"
    >
      <ElOption
        v-for="option in options"
        :key="option.value"
        :label="option.label"
        :value="option.value"
        :disabled="option.disabled"
        :title="option.label"
      />
    </ElSelect>
    <!-- ElSelect is not form-associated; retain native required validation. -->
    <input
      v-if="required"
      class="select-validity"
      :value="valid ? 'selected' : ''"
      :disabled="disabled"
      required
      tabindex="-1"
      aria-hidden="true"
      @invalid.prevent="invalidSelection"
    />
    <span v-if="invalid" class="select-error" role="alert"
      >请选择{{ label }}</span
    >
  </span>
</template>
