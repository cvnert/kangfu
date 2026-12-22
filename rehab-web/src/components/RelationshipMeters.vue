<script setup lang="ts">
defineProps<{ trust: number; cooperation: number }>();
const levels = ["很低", "偏低", "一般", "较高", "很高"];
</script>
<template>
  <div class="meters" aria-label="模拟患者沟通状态">
    <div
      v-for="(value, label) in { 信任度: trust, 配合度: cooperation }"
      :key="label"
      class="meter"
      :aria-label="label + ' ' + value + ' / 5'"
      :title="label + ' ' + value + ' / 5'"
    >
      {{ label }}
      <span class="segments" aria-hidden="true"
        ><i v-for="i in 5" :key="i" :class="{ filled: i <= value }"></i
      ></span>
      <strong>{{ levels[value - 1] }}</strong>
    </div>
  </div>
</template>
<style scoped>
.meters,
.meter,
.segments {
  display: flex;
  align-items: center;
}
.meters {
  gap: 6px 18px;
  flex-wrap: wrap;
  flex-shrink: 0;
}
.meter {
  gap: 6px;
  color: #556680;
  font-size: 12px;
  --tone: #215fd0;
}
.meter:last-child {
  --tone: #118367;
}
.segments {
  gap: 2px;
}
.segments i {
  width: 10px;
  height: 6px;
  background: #e4eaf2;
  border-radius: 2px;
  transition: background 0.25s;
}
.segments i.filled {
  background: var(--tone);
}
.meter strong {
  color: var(--tone);
  font-size: 12px;
  line-height: 1.5;
  margin: 0 !important;
}
@media (max-width: 480px) {
  .meters {
    column-gap: 12px;
  }
  .segments i {
    width: 7px;
  }
  .meter {
    gap: 4px;
  }
}
</style>
