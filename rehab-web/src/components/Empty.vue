<script setup lang="ts">
defineProps<{ title: string; description?: string }>();
</script>
<template>
  <div class="empty">
    <div class="empty-icon">◇</div>
    <h3>{{ title }}</h3>
    <p class="muted">{{ description }}</p>
    <slot />
  </div>
</template>
