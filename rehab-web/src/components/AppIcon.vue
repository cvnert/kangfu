<script setup lang="ts">
// Paths preserved from teacher-platform/assets/js/app.js and dashboard.html.
export type IconName =
  | "dashboard"
  | "students"
  | "classes"
  | "cases"
  | "qbank"
  | "assignment"
  | "analysis"
  | "grades"
  | "history"
  | "calendar"
  | "logout"
  | "check"
  | "warn"
  | "clock"
  | "user"
  | "chevronDown"
  | "trending"
  | "list"
  | "brand"
  | "menu"
  | "close";
withDefaults(defineProps<{ name: IconName; size?: number }>(), { size: 18 });
</script>
<template>
  <svg
    class="app-icon"
    :data-icon="name"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    stroke-width="2"
    stroke-linecap="round"
    stroke-linejoin="round"
    :width="size"
    :height="size"
    aria-hidden="true"
    focusable="false"
  >
    <g v-if="name === 'dashboard'">
      <rect x="3" y="3" width="7" height="9" rx="1.5" />
      <rect x="14" y="3" width="7" height="5" rx="1.5" />
      <rect x="14" y="12" width="7" height="9" rx="1.5" />
      <rect x="3" y="16" width="7" height="5" rx="1.5" />
    </g>
    <g v-else-if="name === 'students'">
      <path d="M17 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2" />
      <circle cx="9.5" cy="7" r="4" />
      <path d="M22 21v-2a4 4 0 0 0-3-3.87" />
      <path d="M16 3.13a4 4 0 0 1 0 7.75" />
    </g>
    <g v-else-if="name === 'classes'">
      <path
        d="M3 7a2 2 0 0 1 2-2h3.5l1.8 2H19a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"
      />
    </g>
    <g v-else-if="name === 'cases'">
      <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z" />
      <path d="M14 2v6h6" />
      <path d="M9 15h6" />
      <path d="M9 11h3" />
    </g>
    <g v-else-if="name === 'qbank'">
      <path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20" />
      <path
        d="M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2z"
      />
      <path d="M9 7h7" />
    </g>
    <g v-else-if="name === 'assignment'">
      <path d="M9 3h6a1 1 0 0 1 1 1v1H8V4a1 1 0 0 1 1-1z" />
      <path
        d="M16 5h2a2 2 0 0 1 2 2v13a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V7a2 2 0 0 1 2-2h2"
      />
      <path d="M8.5 12.5l2 2 4-4" />
    </g>
    <g v-else-if="name === 'analysis'">
      <path d="M3 3v18h18" />
      <path d="M7 15l3-4 3 3 5-7" />
    </g>
    <g v-else-if="name === 'grades'">
      <circle cx="12" cy="8" r="5" />
      <path d="M8.5 12.5L7 22l5-3 5 3-1.5-9.5" />
    </g>
    <g v-else-if="name === 'history'">
      <path d="M3 8l9-5 9 5v10a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z" />
      <path d="M3 8h18" />
      <path d="M9 12h6" />
      <path d="M9 16h6" />
    </g>
    <g v-else-if="name === 'calendar'">
      <rect x="3" y="5" width="18" height="16" rx="2" />
      <path d="M3 10h18" />
      <path d="M8 3v4" />
      <path d="M16 3v4" />
    </g>
    <g v-else-if="name === 'logout'">
      <path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4" />
      <path d="M16 17l5-5-5-5" />
      <path d="M21 12H9" />
    </g>
    <g v-else-if="name === 'check'"><path d="M20 6L9 17l-5-5" /></g>
    <g v-else-if="name === 'warn'">
      <path
        d="M10.3 3.6L1.8 18a2 2 0 0 0 1.7 3h17a2 2 0 0 0 1.7-3L13.7 3.6a2 2 0 0 0-3.4 0z"
      />
      <path d="M12 9v4" />
      <path d="M12 17h.01" />
    </g>
    <g v-else-if="name === 'clock'">
      <circle cx="12" cy="12" r="9" />
      <path d="M12 7v5l3 2" />
    </g>
    <g v-else-if="name === 'user'">
      <path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2" />
      <circle cx="12" cy="7" r="4" />
    </g>
    <g v-else-if="name === 'chevronDown'"><path d="M6 9l6 6 6-6" /></g>
    <g v-else-if="name === 'trending'">
      <path d="M3 17l6-6 4 4 8-8" />
      <path d="M21 3v6h-6" />
    </g>
    <g v-else-if="name === 'list'">
      <path d="M8 6h13" />
      <path d="M8 12h13" />
      <path d="M8 18h13" />
      <path d="M3 6h.01" />
      <path d="M3 12h.01" />
      <path d="M3 18h.01" />
    </g>
    <g v-else-if="name === 'brand'">
      <path d="M12 21s-7-4.5-7-10a7 7 0 0 1 14 0c0 5.5-7 10-7 10z" />
      <circle cx="12" cy="11" r="2.5" />
    </g>
    <g v-else-if="name === 'menu'"><path d="M4 6h16M4 12h16M4 18h16" /></g>
    <g v-else-if="name === 'close'"><path d="M18 6L6 18M6 6l12 12" /></g>
  </svg>
</template>
<style scoped>
.app-icon {
  display: block;
  flex: none;
}
</style>
