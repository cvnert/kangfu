<script setup lang="ts">
import { ref, onMounted, onBeforeUnmount, nextTick } from "vue";
import { openModal, closeModal, isTopModal } from "../core/modalStack";
const props = withDefaults(
  defineProps<{
    title: string;
    wide?: boolean;
    panelClass?: string;
    portalId?: string;
    closeOnEscape?: boolean;
  }>(),
  { closeOnEscape: true },
);
const emit = defineEmits<{ close: [] }>();
const panel = ref<HTMLElement>();
const scope = ref<HTMLElement>();
const modalID = Symbol("modal");
let previous: HTMLElement | null = null;
function key(e: KeyboardEvent) {
  if (!isTopModal(modalID)) return;
  if (e.key === "Escape" && props.closeOnEscape && !e.defaultPrevented)
    emit("close");
  if (e.key !== "Tab") return;
  const els = Array.from(
    scope.value?.querySelectorAll<HTMLElement>(
      "button:not([disabled]),input:not([disabled]),select:not([disabled]),textarea:not([disabled]),a[href],[tabindex]",
    ) || [],
  ).filter((el) => el.tabIndex >= 0 && el.getClientRects().length > 0);
  if (!els?.length) return;
  const first = els[0]!,
    last = els[els.length - 1]!;
  if (e.shiftKey && document.activeElement === first) {
    e.preventDefault();
    last.focus();
  } else if (!e.shiftKey && document.activeElement === last) {
    e.preventDefault();
    first.focus();
  }
}
onMounted(async () => {
  previous = document.activeElement as HTMLElement;
  document.addEventListener("keydown", key);
  openModal(modalID);
  await nextTick();
  panel.value?.focus();
});
onBeforeUnmount(() => {
  document.removeEventListener("keydown", key);
  closeModal(modalID);
  previous?.focus();
});
</script>
<template>
  <Teleport to="body"
    ><div ref="scope" class="modal-backdrop" @click.self="emit('close')">
      <section
        ref="panel"
        class="modal"
        :class="[{ wide }, panelClass]"
        role="dialog"
        aria-modal="true"
        :aria-label="title"
        tabindex="-1"
      >
        <header>
          <h2>{{ title }}</h2>
          <button class="icon-button" aria-label="关闭" @click="emit('close')">
            ×
          </button>
        </header>
        <div class="modal-body"><slot /></div>
        <footer v-if="$slots.footer"><slot name="footer" /></footer>
      </section>
      <div v-if="portalId" :id="portalId" class="modal-portal" /></div
  ></Teleport>
</template>
<style scoped>
.modal-portal {
  position: fixed;
  inset: 0;
  pointer-events: none;
}
.modal-portal :deep(> *) {
  pointer-events: auto;
}
</style>
