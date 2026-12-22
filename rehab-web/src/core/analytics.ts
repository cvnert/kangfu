import type { Submission, Module } from "./types";
import { modules } from "./types";
import { number, mean } from "./format";
export const finalScore = (s: Submission) =>
  number(s.teacher_score) ?? number(s.ai_score) ?? number(s.score);
export const ordered = (list: Submission[]) =>
  [...list].sort(
    (a, b) =>
      a.submitted_at.localeCompare(b.submitted_at) || a.id.localeCompare(b.id),
  );
export function attempts(list: Submission[]): Record<string, number> {
  const counts: Record<string, number> = {},
    result: Record<string, number> = {};
  for (const s of ordered(list)) {
    const key = JSON.stringify([
      s.student_id,
      s.case_id,
      s.module,
      s.assignment_id,
    ]);
    counts[key] = (counts[key] || 0) + 1;
    result[s.id] = counts[key]!;
  }
  return result;
}
export function aggregate(
  list: Submission[],
  method = "highest",
): number | null {
  const valid = ordered(list).filter((s) => finalScore(s) !== null);
  if (!valid.length) return null;
  if (method === "average" || method === "avg")
    return mean(valid.map(finalScore));
  if (method === "first") return finalScore(valid[0]!);
  if (method === "latest") return finalScore(valid[valid.length - 1]!);
  return Math.max(...valid.map((s) => finalScore(s)!));
}
export function ability(
  list: Submission[],
  student: string,
  caseID = "",
): {
  module: Module;
  name: string;
  value: number | null;
  record?: Submission;
}[] {
  return modules.map((m) => {
    const records = ordered(
      list.filter(
        (s) =>
          s.student_id === student &&
          s.module === m.id &&
          (!caseID || s.case_id === caseID) &&
          finalScore(s) !== null,
      ),
    );
    const record = records.at(-1);
    return {
      module: m.id,
      name: m.name,
      value: record ? finalScore(record) : null,
      record,
    };
  });
}
export function dimensionMeans(list: Submission[]) {
  const dimensions = new Map<string, { values: number[]; max: number }>();
  for (const record of list)
    for (const d of record.dimensions || []) {
      const max = number(d.max) ?? number(d.max_score);
      const value = number(d.score);
      if (!max || value === null) continue;
      const item = dimensions.get(d.name) || { values: [], max };
      item.values.push((value / max) * 100);
      dimensions.set(d.name, item);
    }
  return [...dimensions]
    .map(([name, x]) => ({ name, value: mean(x.values)! }))
    .sort((a, b) => a.value - b.value);
}
