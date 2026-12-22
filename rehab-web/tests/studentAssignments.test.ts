import { describe, expect, it } from "vitest";
import { studentAssignmentRows } from "../src/core/studentAssignments";
import type { Assignment, Case, Submission } from "../src/core/types";

const assignment = (
  id: string,
  patch: Partial<Assignment> = {},
): Assignment => ({
  id,
  title: `作业 ${id}`,
  case_id: "case",
  status: "ongoing",
  deadline: null,
  ...patch,
});
const cases = [{ id: "case", title: "脑卒中康复实训" }] as Case[];
const submission = (
  assignment_id: string | null,
  module: Submission["module"],
  patch: Partial<Submission> = {},
): Submission => ({
  id: `${assignment_id}-${module}`,
  assignment_id,
  case_id: "case",
  module,
  student_id: "student",
  ai_score: 0,
  teacher_score: null,
  score: 0,
  payload: {},
  dimensions: [],
  suggestions: [],
  elapsed_seconds: 10,
  submitted_at: "2026-11-30T10:00:00Z",
  ...patch,
});

describe("student assignment list", () => {
  it("retains every assigned task, including ended, expired and unavailable cases", () => {
    const rows = studentAssignmentRows(
      [
        assignment("open"),
        assignment("ended", { status: "closed" }),
        assignment("expired", { deadline: "2026-11-01T00:00:00Z" }),
        assignment("unavailable", {
          case_id: "hidden",
          case_title: "已下架病例",
        }),
      ],
      cases,
      [],
      Date.parse("2026-11-30T00:00:00Z"),
    );
    expect(rows.map((r) => r.id)).toEqual([
      "open",
      "ended",
      "expired",
      "unavailable",
    ]);
    expect(rows.map((r) => r.state)).toEqual([
      "ongoing",
      "closed",
      "expired",
      "ongoing",
    ]);
    expect(rows[3]?.caseTitle).toBe("已下架病例");
    expect(rows[3]?.canOpen).toBe(false);
  });
  it("counts distinct submitted modules for this assignment and case, including zero scores", () => {
    const rows = studentAssignmentRows(
      [assignment("a"), assignment("b")],
      cases,
      [
        submission("a", "inquiry"),
        submission("a", "inquiry", { id: "repeat" }),
        submission("a", "assessment"),
        submission("a", "education", { case_id: "other" }),
        submission("b", "treatment"),
        submission(null, "education"),
      ],
    );
    expect(rows.map((r) => r.completed)).toEqual([2, 1]);
    expect(rows[0]?.nextModule).toBe("treatment");
  });
  it("handles no tasks and a fully completed task without fabricating progress", () => {
    expect(studentAssignmentRows([], [], [])).toEqual([]);
    const pending = studentAssignmentRows([assignment("a")], cases, [])[0];
    expect(pending?.completed).toBe(0);
    expect(pending?.nextModule).toBe("inquiry");
    const finished = studentAssignmentRows(
      [assignment("a")],
      cases,
      (["inquiry", "assessment", "treatment", "education"] as const).map((m) =>
        submission("a", m),
      ),
    )[0];
    expect(finished?.completed).toBe(4);
    expect(finished?.nextModule).toBe("inquiry");
  });
  it("uses one question-and-answer stage for an exam and keeps zero as a submitted score", () => {
    const [row] = studentAssignmentRows(
      [assignment("exam", { exam_minutes: 10 })],
      cases,
      [submission("exam", "inquiry"), submission("exam", "assessment")],
    );
    expect(row).toMatchObject({
      completed: 1,
      totalModules: 1,
      nextModule: "inquiry",
    });
  });
});
