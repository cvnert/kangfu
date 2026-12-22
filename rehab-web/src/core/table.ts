import { computed, ref, watch, type Ref } from "vue";

/** Filters are applied before pagination; selection always contains visible dataset IDs. */
export function useTable<T extends { id: string }>(rows: Ref<T[]>) {
  const page = ref(1),
    size = ref(10),
    selected = ref<string[]>([]);
  const pages = computed(() =>
    Math.max(1, Math.ceil(rows.value.length / size.value)),
  );
  const visible = computed(() =>
    rows.value.slice((page.value - 1) * size.value, page.value * size.value),
  );
  const all = computed({
    get: () =>
      visible.value.length > 0 &&
      visible.value.every((x) => selected.value.includes(x.id)),
    set: (value: boolean) => {
      const ids = new Set(selected.value);
      visible.value.forEach((x) => (value ? ids.add(x.id) : ids.delete(x.id)));
      selected.value = [...ids];
    },
  });
  watch(rows, () => {
    page.value = Math.min(page.value, pages.value);
    selected.value = selected.value.filter((id) =>
      rows.value.some((x) => x.id === id),
    );
  });
  watch(size, () => {
    page.value = 1;
  });
  return { page, size, pages, visible, selected, all };
}
