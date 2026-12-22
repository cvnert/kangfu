import type { Submission, Student, Module } from "./types";
import { modules } from "./types";
import { aggregate, ordered, finalScore } from "./analytics";
import { number } from "./format";
export function latestByContext(list: Submission[]) {
  const map = new Map<string, Submission>();
  for (const s of ordered(list))
    map.set(
      JSON.stringify([s.student_id, s.case_id, s.assignment_id, s.module]),
      s,
    );
  return [...map.values()];
}
export function studentResults(
  students: Student[],
  records: Submission[],
  grading: Record<string, unknown>,
) {
  const rule = String(grading.pickRule || "best").replace("last", "latest");
  const weights = (grading.weights as Record<string, number>) || {
    inquiry: 30,
    assessment: 25,
    treatment: 25,
    education: 20,
  };
  return students.map((student) => {
    const own = records.filter((r) => r.student_id === student.id);
    const scores = Object.fromEntries(
      modules.map((m) => [
        m.id,
        aggregate(
          own.filter((r) => r.module === m.id),
          rule,
        ),
      ]),
    ) as Record<Module, number | null>;
    const completed = modules.filter((m) => scores[m.id] !== null).length;
    const sum = modules.reduce(
      (n, m) => n + Math.max(0, number(weights[m.id]) ?? 0),
      0,
    );
    const total =
      completed === 4 && sum > 0
        ? modules.reduce(
            (n, m) =>
              n + (scores[m.id] ?? 0) * Math.max(0, number(weights[m.id]) ?? 0),
            0,
          ) / sum
        : null;
    return { student, scores, completed, total, records: own };
  });
}
export function scoreBands(
  values: (number | null)[],
  pass = 60,
  excellent = 85,
) {
  const valid = values.filter((x): x is number => x !== null);
  const good = Math.min(excellent, Math.max(pass, 75));
  return [
    {
      name: `优秀 ≥${excellent}`,
      count: valid.filter((x) => x >= excellent).length,
      color: "#10a34a",
    },
    {
      name:
        good < excellent
          ? `良好 ${good}–${excellent - 1}`
          : "良好（无独立区间）",
      count: valid.filter((x) => x >= good && x < excellent).length,
      color: "#4bb77a",
    },
    {
      name: pass < good ? `及格 ${pass}–${good - 1}` : "及格（无独立区间）",
      count: valid.filter((x) => x >= pass && x < good).length,
      color: "#2563eb",
    },
    {
      name: `待提升 <${pass}`,
      count: valid.filter((x) => x < pass).length,
      color: "#ef4444",
    },
  ];
}
export function growthSummary(list: Submission[]) {
  return modules.map((m) => {
    const records = ordered(
      list.filter((s) => s.module === m.id && finalScore(s) !== null),
    );
    const first = records[0],
      last = records.at(-1);
    const initial = first ? finalScore(first) : null,
      latest = last ? finalScore(last) : null;
    return {
      ...m,
      initial,
      latest,
      count: records.length,
      change: initial !== null && latest !== null ? latest - initial : null,
      records,
    };
  });
}

export function pointProgress(list: Submission[]) {
  const contexts = new Map<string, Submission[]>();
  for (const r of ordered(list)) {
    const key = JSON.stringify([
      r.student_id,
      r.case_id,
      r.assignment_id,
      r.module,
    ]);
    contexts.set(key, [...(contexts.get(key) || []), r]);
  }
  const gained = new Set<string>(),
    missing = new Set<string>(),
    lost = new Set<string>();
  let recorded = 0;
  for (const rows of contexts.values()) {
    const first = rows[0]!.payload.infoPoints || [],
      last = rows.at(-1)!.payload.infoPoints || [];
    for (const point of last) {
      if (typeof point.hit !== "boolean") continue;
      recorded++;
      const initial = first.find((p) => p.id === point.id);
      if (!point.hit) missing.add(point.name);
      if (initial?.hit === false && point.hit) gained.add(point.name);
      if (initial?.hit === true && !point.hit) lost.add(point.name);
    }
  }
  return {
    gained: [...gained],
    missing: [...missing],
    lost: [...lost],
    recorded,
  };
}
