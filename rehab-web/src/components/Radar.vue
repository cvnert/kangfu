<script setup lang="ts">
import { computed } from "vue";
const props = defineProps<{
  values: (number | null)[];
  labels: string[];
  comparison?: (number | null)[];
}>();
function xy(index: number, radius: number) {
  const angle = -Math.PI / 2 + (index * 2 * Math.PI) / props.labels.length;
  return [210 + Math.cos(angle) * radius, 180 + Math.sin(angle) * radius].map(
    (v) => Math.round(v * 1000) / 1000,
  );
}
function polygon(radius: number) {
  return props.labels.map((_, i) => xy(i, radius).join(",")).join(" ");
}
function series(values: (number | null)[] = []) {
  const scores = props.labels.map((_, i) => {
    const value = values[i];
    return typeof value === "number" && Number.isFinite(value)
      ? Math.min(100, Math.max(0, value))
      : null;
  });
  const points = scores.map((v, i) =>
    v === null ? null : xy(i, (135 * v) / 100),
  );
  const complete = points.length >= 3 && points.every((p) => p !== null);
  const path = complete
    ? "M" + points.map((p) => p!.join(",")).join(" L") + " Z"
    : points
        .flatMap((point, i) => {
          const next = points[(i + 1) % points.length];
          // Keep missing axes empty, including the edge across the first/last axis.
          return point && next && points.length > 1
            ? [`M${point.join(",")} L${next.join(",")}`]
            : [];
        })
        .join(" ");
  return { scores, points, complete, path };
}
const current = computed(() => series(props.values));
const plots = computed(() => [
  ...(props.comparison
    ? [
        {
          id: "comparison",
          color: "#22a76c",
          fill: "#16a05a0c",
          ...series(props.comparison),
        },
      ]
    : []),
  { id: "current", color: "#2563eb", fill: "#2563eb20", ...current.value },
]);
const hint = computed(() => {
  const count = current.value.scores.filter((s) => s !== null).length;
  if (!count) return "暂无有效成绩，完成实训后显示能力图谱。";
  if (count === 1)
    return "目前仅一个环节有成绩，先显示数据点；未完成环节不按 0 分绘制。";
  return "相邻且已有成绩的环节以实线连接；未完成环节留空，不按 0 分绘制。";
});
</script>
<template>
  <svg
    class="radar"
    viewBox="0 0 420 370"
    role="img"
    :aria-label="
      labels
        .map(
          (l, i) =>
            `${l}：${current.scores[i] === null ? '尚未完成' : current.scores[i] + '分'}`,
        )
        .join('；')
    "
  >
    <polygon
      v-for="r in [27, 54, 81, 108, 135]"
      :key="r"
      :points="polygon(r)"
      fill="none"
      stroke="#d6dfec"
    />
    <line
      v-for="(_, i) in labels"
      :key="i"
      x1="210"
      y1="180"
      :x2="xy(i, 135)[0]"
      :y2="xy(i, 135)[1]"
      stroke="#d6dfec"
    />
    <g v-for="plot in plots" :key="plot.id" :data-series="plot.id">
      <path
        v-if="plot.path"
        :d="plot.path"
        :fill="plot.complete ? plot.fill : 'none'"
        :stroke="plot.color"
        :stroke-width="plot.id === 'current' ? 2.5 : 2"
        :stroke-dasharray="plot.id === 'comparison' ? '5 4' : undefined"
        stroke-linecap="round"
        stroke-linejoin="round"
      />
      <template v-for="(point, i) in plot.points" :key="i">
        <circle
          v-if="point"
          :cx="point[0]"
          :cy="point[1]"
          :r="plot.id === 'current' ? 4.5 : 3.5"
          :fill="plot.id === 'current' ? plot.color : '#fff'"
          :stroke="plot.id === 'current' ? '#fff' : plot.color"
          stroke-width="1.5"
        >
          <title>
            {{ labels[i] }}：{{ plot.scores[i] }}分{{
              plot.id === "comparison" ? "（对比数据）" : ""
            }}
          </title>
        </circle>
      </template>
    </g>
    <template v-for="(l, i) in labels" :key="l">
      <text
        :x="xy(i, 164)[0]"
        :y="xy(i, 164)[1]"
        text-anchor="middle"
        dominant-baseline="middle"
      >
        {{ l }}
      </text>
    </template>
  </svg>
  <p v-if="!current.complete" class="muted" style="text-align: center">
    {{ hint }}
  </p>
</template>
