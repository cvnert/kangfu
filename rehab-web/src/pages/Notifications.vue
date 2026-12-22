<script setup lang="ts">
import { ref, onMounted } from "vue";
import { useRouter } from "vue-router";
import { api, errorText } from "../core/api";
import { date } from "../core/format";
import PageHead from "../components/PageHead.vue";
import Empty from "../components/Empty.vue";
interface Notice {
  id: string;
  kind: string;
  title: string;
  content: string;
  link: string;
  created_at: string;
  read_at: string | null;
}
const items = ref<Notice[]>([]),
  onlyUnread = ref(false),
  unread = ref(0),
  busy = ref(false),
  error = ref(""),
  more = ref(false),
  router = useRouter();
async function load(append = false) {
  if (busy.value) return;
  busy.value = true;
  error.value = "";
  try {
    const r = await api<{ items: Notice[]; unread: number; has_more: boolean }>(
      `/v1/notifications?unread=${onlyUnread.value ? "1" : "0"}&offset=${append ? items.value.length : 0}`,
    );
    items.value = append ? [...items.value, ...r.items] : r.items;
    unread.value = r.unread;
    more.value = r.has_more;
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
async function read(item?: Notice, navigate = false) {
  if (busy.value) return;
  busy.value = true;
  error.value = "";
  try {
    await api(`/v1/notifications/${item?.id || "all"}/read`, "POST", {});
    window.dispatchEvent(new Event("notifications-updated"));
    if (item) item.read_at = new Date().toISOString();
    if (navigate && item?.kind !== "announcement")
      await router.push(item!.link);
    else {
      busy.value = false;
      await load();
    }
  } catch (e) {
    error.value = errorText(e);
  } finally {
    busy.value = false;
  }
}
onMounted(() => load());
</script>
<template>
  <PageHead title="消息中心" :description="`${unread} 条未读消息`"
    ><button :disabled="busy" @click="load()">刷新</button
    ><button :disabled="busy || !unread" @click="read()">
      全部标为已读
    </button></PageHead
  >
  <label class="toolbar"
    ><input
      type="checkbox"
      v-model="onlyUnread"
      :disabled="busy"
      @change="load()"
    />只看未读</label
  >
  <p v-if="error" class="error" role="alert">{{ error }}</p>
  <article
    v-for="item in items"
    :key="item.id"
    class="panel notice-item"
    :class="{ unread: !item.read_at }"
  >
    <div class="panel-title">
      <h2>{{ item.title }}</h2>
      <span class="badge" v-if="!item.read_at">未读</span>
    </div>
    <p class="muted">{{ date(item.created_at) }}</p>
    <p class="text-pre">{{ item.content }}</p>
    <div class="actions">
      <button
        v-if="item.kind !== 'announcement'"
        :disabled="busy"
        @click="read(item, true)"
      >
        查看相关内容</button
      ><button v-if="!item.read_at" :disabled="busy" @click="read(item)">
        标为已读
      </button>
    </div>
  </article>
  <Empty v-if="!items.length" :title="busy ? '正在加载…' : '暂无消息'" />
  <button v-if="more" :disabled="busy" @click="load(true)">加载更多</button>
</template>
<style scoped>
.notice-item.unread {
  border-left: 3px solid var(--blue);
}
.notice-item .text-pre {
  overflow-wrap: anywhere;
}
.notice-item .actions {
  margin-top: 12px;
}
</style>
