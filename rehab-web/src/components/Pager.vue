<script setup lang="ts">
import AppSelect from "./AppSelect.vue";
import { computed } from "vue";
const page = defineModel<number>("page", { required: true });
const size = defineModel<number>("size", { required: true });
const props = defineProps<{ total: number }>();
const pages = computed(() => Math.max(1, Math.ceil(props.total / size.value)));
</script>
<template>
  <div class="pagination actions">
    <span>第 {{ page }} / {{ pages }} 页 · 共 {{ total }} 条</span
    ><AppSelect
      v-model="size"
      label="每页条数"
      :options="[
        { label: '每页 10 条', value: 10 },
        { label: '每页 20 条', value: 20 },
        { label: '每页 50 条', value: 50 },
      ]"
    /><button :disabled="page <= 1" @click="page--">上一页</button
    ><button :disabled="page >= pages" @click="page++">下一页</button>
  </div>
</template>
