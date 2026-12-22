<script setup lang="ts">
import AppIcon, { type IconName } from "./AppIcon.vue";
defineProps<{
  label: string;
  value: string | number;
  tone?: string;
  icon?: IconName;
  unit?: string;
}>();
</script>
<template>
  <div class="metric">
    <span class="metric-icon" :class="tone || 'blue'"
      ><AppIcon :name="icon || 'analysis'" :size="23"
    /></span>
    <div>
      <strong
        >{{ value }}<small v-if="unit">{{ unit }}</small></strong
      ><span>{{ label }}</span>
    </div>
  </div>
</template>
