<script setup lang="ts">
import { computed } from "vue";
const props = defineProps<{
  values: { label: string; value: number | null }[];
}>();
const points = computed(() =>
  props.values.map((p, i) => ({
    ...p,
    x: 36 + (i * 528) / Math.max(1, props.values.length - 1),
    y: 168 - (p.value ?? 0) * 1.4,
  })),
);
const line = computed(() =>
  points.value
    .filter((p) => p.value !== null)
    .map((p) => `${p.x},${p.y}`)
    .join(" "),
);
</script>
<template>
  <svg viewBox="0 0 600 210" class="trend" role="img" aria-label="分数变化趋势">
    <g v-for="n in [0, 25, 50, 75, 100]" :key="n">
      <line
        x1="36"
        x2="565"
        :y1="168 - n * 1.4"
        :y2="168 - n * 1.4"
        stroke="#e2e8f0"
      />
      <text x="3" :y="172 - n * 1.4" font-size="11" fill="#64748b">
        {{ n }}
      </text>
    </g>
    <polyline :points="line" fill="none" stroke="#2563eb" stroke-width="3" />
    <g v-for="(p, i) in points" :key="i">
      <circle v-if="p.value !== null" :cx="p.x" :cy="p.y" r="4" fill="#2563eb">
        <title>{{ p.label }}：{{ p.value }}</title>
      </circle>
      <text
        v-if="points.length < 12 || i === 0 || i === points.length - 1"
        :x="p.x"
        y="194"
        text-anchor="middle"
        font-size="10"
        fill="#64748b"
      >
        {{ p.label }}
      </text>
    </g>
  </svg>
</template>
