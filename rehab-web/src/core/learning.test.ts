import { describe, it, expect } from "vitest";
import {
  studentResults,
  latestByContext,
  scoreBands,
  pointProgress,
} from "./learning";
import type { Submission, Student } from "./types";
const record = (
  id: string,
  module = "inquiry",
  value: number | null = 80,
  assignment = "a",
) =>
  ({
    id,
    module,
    student_id: "s",
    case_id: "c",
    assignment_id: assignment,
    ai_score: value,
    teacher_score: null,
    score: null,
    elapsed_seconds: 300,
    submitted_at: `2026-01-0${id}T00:00:00Z`,
    dimensions: [],
    payload: {},
    suggestions: [],
  }) as Submission;
describe("真实成绩聚合", () => {
  it("保留作业上下文，未交不作为零分", () => {
    expect(
      latestByContext([record("1"), record("2", "inquiry", 90, "b")]),
    ).toHaveLength(2);
    const rows = studentResults([{ id: "s" } as Student], [record("1")], {});
    expect(rows[0]?.completed).toBe(1);
    expect(rows[0]?.total).toBeNull();
  });
  it("遵循首次/最新/平均规则和教师调分，权重为零时不产生 NaN", () => {
    const list = [
      record("1", "inquiry", 30),
      { ...record("2", "inquiry", 90), teacher_score: 70 },
      record("3", "assessment"),
      record("4", "treatment"),
      record("5", "education"),
    ];
    const students = [{ id: "s" } as Student];
    expect(
      studentResults(students, list, { pickRule: "first" })[0]?.scores.inquiry,
    ).toBe(30);
    expect(
      studentResults(students, list, { pickRule: "last" })[0]?.scores.inquiry,
    ).toBe(70);
    expect(
      studentResults(students, list, { pickRule: "average" })[0]?.scores
        .inquiry,
    ).toBe(50);
    expect(
      studentResults(students, list, {
        weights: { inquiry: 0, assessment: 0, treatment: 0, education: 0 },
      })[0]?.total,
    ).toBeNull();
  });
  it("分层仅计已评分学生，包括真实零分", () =>
    expect(scoreBands([null, 0, 65, 80, 90]).map((b) => b.count)).toEqual([
      1, 1, 1, 1,
    ]));
  it("自定义优秀线低于75时分层不重复计算", () => {
    const bands = scoreBands([0, 60, 69, 70, 74, 80], 60, 70);
    expect(bands.map((b) => b.count)).toEqual([3, 0, 2, 1]);
    expect(bands.reduce((n, b) => n + b.count, 0)).toBe(6);
  });
  it("要点成长不跨病例或作业推断，未知覆盖不当作遗漏", () => {
    const point = (hit: boolean) => ({
      id: "p",
      name: "饮水困难",
      status: hit ? "hit" : "missed",
      hit,
    });
    const first = { ...record("1"), payload: { infoPoints: [point(false)] } };
    const last = { ...record("2"), payload: { infoPoints: [point(true)] } };
    expect(pointProgress([first, last]).gained).toEqual(["饮水困难"]);
    expect(
      pointProgress([first, { ...last, case_id: "different" }]).gained,
    ).toEqual([]);
    expect(pointProgress([record("1")]).recorded).toBe(0);
  });
});
