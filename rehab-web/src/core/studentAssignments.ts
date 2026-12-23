import { journeyProgress } from "./journey";
import { modules, type Assignment, type Case, type Submission } from "./types";

/** The API supplies only the current student's assigned tasks and submissions. */
export function studentAssignmentRows(
  assignments: Assignment[],
  cases: Case[],
  submissions: Submission[],
  now = Date.now(),
) {
  const byCase = new Map(cases.map((c) => [c.id, c]));
  const completed = new Map<string, Set<string>>();
  for (const record of submissions) {
    if (!record.assignment_id) continue;
    const key = JSON.stringify([record.assignment_id, record.case_id]);
    if (!completed.has(key)) completed.set(key, new Set());
    completed.get(key)!.add(record.module);
  }
  return assignments.map((assignment) => {
    const stages = assignment.exam_minutes
      ? modules.filter((stage) => stage.id === "inquiry")
      : modules;
    const done = completed.get(
      JSON.stringify([assignment.id, assignment.case_id]),
    );
    const state =
      assignment.status !== "ongoing"
        ? "closed"
        : assignment.deadline && Date.parse(assignment.deadline) <= now
          ? "expired"
          : "ongoing";
    return {
      ...assignment,
      caseTitle:
        assignment.case_title ||
        byCase.get(assignment.case_id)?.title ||
        "病例信息暂不可用",
      canOpen:
        byCase.has(assignment.case_id) || !!assignment.journey_version_id,
      state,
      completed: assignment.journey_version_id
        ? journeyProgress(assignment.journey_stage)
        : stages.filter((stage) => done?.has(stage.id)).length,
      totalModules: assignment.journey_version_id ? 3 : stages.length,
      nextModule: stages.find((stage) => !done?.has(stage.id))?.id || "inquiry",
    };
  });
}
