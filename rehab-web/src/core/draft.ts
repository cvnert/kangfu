import { ref, watch } from "vue";
import { useAuth } from "./auth";
export function useDraft<T>(name: string, initial: T) {
  const key = `kangfu.draft.${useAuth().user?.username}.${name}`;
  let value = initial;
  try {
    const stored = sessionStorage.getItem(key);
    if (stored) value = JSON.parse(stored) as T;
  } catch {
    /* Invalid local draft is discarded. */
  }
  const draft = ref<T>(value);
  watch(
    draft,
    (v) => {
      try {
        sessionStorage.setItem(key, JSON.stringify(v));
      } catch {
        /* Server data remains authoritative. */
      }
    },
    { deep: true },
  );
  return { draft, clear: () => sessionStorage.removeItem(key) };
}
