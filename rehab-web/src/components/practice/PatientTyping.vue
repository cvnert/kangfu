<script setup lang="ts">
defineProps<{ family?: boolean }>();
</script>
<template>
  <div
    class="message"
    role="status"
    :aria-label="family ? '家属正在回复' : '患者正在回复'"
  >
    <span class="avatar" aria-hidden="true">{{ family ? "家" : "患" }}</span>
    <div class="bubble typing" aria-hidden="true">
      <span></span><span></span><span></span>
    </div>
  </div>
</template>
<style scoped>
.typing {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  min-height: 44px;
}
.typing span {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: #668198;
  animation: typing 1.2s ease-in-out infinite;
}
.typing span:nth-child(2) {
  animation-delay: 0.15s;
}
.typing span:nth-child(3) {
  animation-delay: 0.3s;
}
@keyframes typing {
  0%,
  60%,
  100% {
    transform: translateY(0);
    opacity: 0.45;
  }
  30% {
    transform: translateY(-4px);
    opacity: 1;
  }
}
@media (prefers-reduced-motion: reduce) {
  .typing span {
    animation: none;
  }
}
</style>
