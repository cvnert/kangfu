<script setup lang="ts">
import { onMounted, onBeforeUnmount, ref } from "vue";
import { api } from "../core/api";
defineProps<{ teacher: boolean }>();
const unread = ref(0);
let alive = true,
  loading = false;
async function refresh() {
  if (!alive || loading || document.hidden) return;
  loading = true;
  try {
    const r = await api<{ unread: number }>("/v1/notifications?summary=1");
    if (alive) unread.value = r.unread;
  } catch {
    /* The message page provides retry and error details. */
  } finally {
    loading = false;
  }
}
const timer = setInterval(refresh, 60000);
onMounted(() => {
  void refresh();
  window.addEventListener("focus", refresh);
  window.addEventListener("notifications-updated", refresh);
});
onBeforeUnmount(() => {
  alive = false;
  clearInterval(timer);
  window.removeEventListener("focus", refresh);
  window.removeEventListener("notifications-updated", refresh);
});
</script>
<template>
  <RouterLink
    class="message-link"
    :to="teacher ? '/teacher/notifications' : '/student/notifications'"
    :aria-label="`消息，${unread}条未读`"
    >消息<span v-if="unread">{{
      unread > 99 ? "99+" : unread
    }}</span></RouterLink
  >
</template>
<style scoped>
.message-link {
  display: flex;
  align-items: center;
  gap: 5px;
  white-space: nowrap;
  font-size: 13px;
}
.message-link span {
  background: #b9343c;
  color: white;
  padding: 1px 5px;
  border-radius: 10px;
  font-size: 11px;
}
</style>
