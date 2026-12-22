import { ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useStudent } from "./data";
import { api, errorText } from "./api";
import type { Module, Payload } from "./types";
export function useSubmission(caseID: string, module: Module) {
  const route = useRoute(),
    router = useRouter(),
    store = useStudent();
  const busy = ref(false),
    error = ref("");
  let started = Date.now();
  function restart() {
    started = Date.now();
  }
  async function submit(
    payload: Payload,
    onSaved?: () => void,
    elapsedSeconds?: number,
  ) {
    if (busy.value) return;
    busy.value = true;
    error.value = "";
    try {
      const result = await api<{ id: string }>("/v1/submissions", "POST", {
        case_id: caseID,
        revision_id: route.query.revision || "",
        assignment_id: route.query.assignment || null,
        module,
        payload,
        elapsed_seconds:
          elapsedSeconds ??
          Math.max(0, Math.round((Date.now() - started) / 1000)),
      });
      onSaved?.();
      await store.load(true);
      busy.value = false;
      await router.push(`/student/records/${result.id}`);
    } catch (e) {
      error.value = errorText(e);
    } finally {
      busy.value = false;
    }
  }
  return { busy, error, submit, restart };
}
