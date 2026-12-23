import { describe, it, expect } from "vitest";
import { studentAssignmentRows } from "./studentAssignments";
import { ability } from "./analytics";
import { studentResults } from "./learning";
import type { Assignment, Student, Submission } from "./types";
describe("continuous training progress and reviewed capabilities", () => {
  it("uses persisted stages, independent of grades and current case publication", () => {
    const a = {
      id: "a",
      title: "journey",
      case_id: "c",
      status: "ongoing",
      deadline: null,
      journey_version_id: "v1",
      journey_stage: "reassessment",
    } as Assignment;
    const row = studentAssignmentRows([a], [], [])[0]!;
    expect(row.canOpen).toBe(true);
    expect(row.completed).toBe(2);
    expect(row.totalModules).toBe(3);
    expect(
      studentAssignmentRows([{ ...a, journey_stage: "complete" }], [], [])[0]!
        .completed,
    ).toBe(3);
  });
  it("counts reviewed zero and leaves education and overall result missing", () => {
    const records = ["inquiry", "assessment", "treatment"].map((module, i) => ({
      id: String(i),
      student_id: "s",
      case_id: "c",
      assignment_id: "a",
      module,
      ai_score: null,
      teacher_score: i === 0 ? 0 : 80,
      score: i === 0 ? 0 : 80,
      submitted_at: "2026-12-24T00:00:00Z",
      payload: { journey_id: "j" },
      dimensions: [],
      suggestions: [],
      elapsed_seconds: 0,
    })) as Submission[];
    const student = {
      id: "s",
      sid: "s",
      name: "s",
      class_id: "cl",
      semester_id: "sem",
      sex: "",
      status: "active",
      created_at: "",
    } as Student;
    const result = studentResults([student], records, {})[0]!;
    expect(result.completed).toBe(3);
    expect(result.total).toBeNull();
    expect(ability(records, "s").map((c) => c.value)).toEqual([
      0,
      80,
      80,
      null,
    ]);
    records[0]!.teacher_score = 76;
    expect(ability(records, "s")[0]!.value).toBe(76);
  });
});
