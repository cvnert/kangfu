import { defineStore } from "pinia";
import { ref, watch } from "vue";
import { api } from "./api";
import { useAuth } from "./auth";
import type { Module } from "./types";

export interface Revision {
  id: string;
  original_id: string;
  student_id: string;
  teacher_id: string;
  reason: string;
  deadline: string;
  created_at: string;
  completed_id: string | null;
  case_id: string;
  module: Module;
  assignment_id: string | null;
}
export function revisionState(row: Revision, now = Date.now()) {
  return row.completed_id
    ? "已重交"
    : new Date(row.deadline).getTime() <= now
      ? "已逾期"
      : "待修改";
}
export function revisionTarget(row: Revision) {
  return {
    path: `/student/practice/${row.case_id}/${row.module}`,
    query: {
      revision: row.id,
      ...(row.assignment_id ? { assignment: row.assignment_id } : {}),
    },
  };
}
export const useRevisions = defineStore("revisions", () => {
  const auth = useAuth(),
    rows = ref<Revision[]>([]);
  let epoch = 0,
    pending: Promise<void> | null = null;
  watch(
    () => auth.user?.username,
    () => {
      epoch++;
      rows.value = [];
      pending = null;
    },
    { flush: "sync" },
  );
  function load() {
    if (pending) return pending;
    const version = epoch;
    pending = api<Revision[]>("/v1/revisions")
      .then((result) => {
        if (version === epoch) rows.value = result;
      })
      .finally(() => {
        if (version === epoch) pending = null;
      });
    return pending;
  }
  return { rows, load };
});
