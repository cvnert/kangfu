import { defineStore } from "pinia";
import { computed, ref } from "vue";
import { api } from "./api";
import type { Bootstrap, Case, Assignment, Submission } from "./types";
const empty = (): Bootstrap => ({
  semesters: [],
  classes: [],
  students: [],
  rehab_types: [],
  diseases: [],
  cases: [],
  assignments: [],
  submissions: [],
  dimensions: [],
  grading: {},
});
export const useTeacher = defineStore("teacher", () => {
  const data = ref<Bootstrap>(empty());
  const semester = ref("");
  const loaded = ref(false);
  const current = computed(() =>
    data.value.semesters.find((x) => x.id === semester.value),
  );
  const classes = computed(() =>
    data.value.classes.filter((x) => x.semester_id === semester.value),
  );
  const students = computed(() =>
    data.value.students.filter((x) => x.semester_id === semester.value),
  );
  let pending: Promise<void> | null = null,
    epoch = 0;
  async function load(force = false) {
    if (loaded.value && !force) return;
    if (pending) return pending;
    const version = epoch;
    pending = (async () => {
      const result = await api<Bootstrap>("/v1/teacher/bootstrap");
      if (version !== epoch) return;
      data.value = { ...empty(), ...result };
      if (!result.semesters.some((x) => x.id === semester.value))
        semester.value =
          (result.semesters.find((x) => x.is_active) || result.semesters[0])
            ?.id || "";
      loaded.value = true;
    })().finally(() => {
      if (version === epoch) pending = null;
    });
    return pending;
  }
  async function sync(patch: Partial<Bootstrap>) {
    await api("/v1/teacher/state", "PUT", patch);
    await load(true);
  }
  function reset() {
    epoch++;
    pending = null;
    data.value = empty();
    loaded.value = false;
    semester.value = "";
  }
  return { data, semester, current, classes, students, load, sync, reset };
});
export const useStudent = defineStore("student", () => {
  const cases = ref<Case[]>([]);
  const assignments = ref<Assignment[]>([]);
  const submissions = ref<Submission[]>([]);
  const loaded = ref(false);
  let pending: Promise<void> | null = null,
    epoch = 0;
  async function load(force = false) {
    if (loaded.value && !force) return;
    if (pending) return pending;
    const version = epoch;
    pending = (async () => {
      const [c, a, s] = await Promise.all([
        api<Case[]>("/v1/student/cases"),
        api<Assignment[]>("/v1/student/assignments?include_exams=1"),
        api<Submission[]>("/v1/student/submissions"),
      ]);
      if (version !== epoch) return;
      cases.value = c;
      assignments.value = a;
      submissions.value = s;
      loaded.value = true;
    })().finally(() => {
      if (version === epoch) pending = null;
    });
    return pending;
  }
  function reset() {
    epoch++;
    pending = null;
    cases.value = [];
    assignments.value = [];
    submissions.value = [];
    loaded.value = false;
  }
  return { cases, assignments, submissions, loaded, load, reset };
});
