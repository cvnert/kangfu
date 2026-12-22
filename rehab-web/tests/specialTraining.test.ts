import { describe, expect, it } from "vitest";
import { specialTrainingPlan } from "../src/core/specialTraining";
import type { Submission } from "../src/core/types";

function submission(fields: Partial<Submission> = {}): Submission {
  return {
    id: "latest",
    student_id: "student-a",
    case_id: "case-a",
    assignment_id: null,
    module: "assessment",
    payload: {},
    dimensions: [],
    suggestions: [],
    ai_score: 42,
    teacher_score: null,
    score: 42,
    elapsed_seconds: 10,
    submitted_at: "2026-12-02T10:00:00Z",
    ...fields,
  };
}

describe("specialTrainingPlan", () => {
  it("uses the weakest normalized dimension from the latest graded attempt", () => {
    const plan = specialTrainingPlan([
      submission({
        id: "older",
        submitted_at: "2026-12-01T10:00:00Z",
        dimensions: [{ name: "旧维度", score: 0, max: 10 }],
      }),
      submission({
        dimensions: [
          { name: "评定工具选择", score: 3, max_score: 15 },
          { name: "评定依据", score: 2, max: 5 },
          { name: "空维度", score: 0, max: 0 },
        ],
      }),
    ]);

    expect(plan[0]).toMatchObject({
      module: "assessment",
      score: 42,
      topic: "评定工具选择",
    });
  });

  it("picks a confirmed missed inquiry topic over a general dimension", () => {
    const plan = specialTrainingPlan([
      submission({
        module: "inquiry",
        payload: {
          infoPoints: [
            { id: "goals", name: "康复期望与目标", hit: null, status: "unknown" },
            { id: "adl", name: "生活自理", hit: false, status: "missing" },
          ],
        },
        dimensions: [{ name: "问诊完整性", score: 0, max: 10 }],
      }),
    ]);

    expect(plan[0]?.topic).toBe("生活自理");
  });

  it("offers baseline questions independent of cases and does not treat missing scores as zero", () => {
    expect(specialTrainingPlan([])).toHaveLength(4);
    expect(specialTrainingPlan([submission({ score: 0, ai_score: 0 })])[0])
      .toMatchObject({ module: "assessment", topic: "", score: 0 });
    expect(specialTrainingPlan([])[0]).toMatchObject({
      module: "inquiry",
      topic: "",
      score: null,
    });
  });
});
