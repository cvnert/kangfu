import { describe, expect, it } from "vitest";
import { semesterFields } from "../src/core/semesters";
import type { Semester } from "../src/core/types";

const existing: Semester[] = [
  {
    id: "one",
    name: "2026-2027学年第一学期",
    academic_year: "2026-2027",
    term: "第一学期",
    is_active: 1,
    is_archived: 0,
    created_at: "2026-09-01",
  },
];
describe("semester names", () => {
  it("rejects blank, overlong and duplicate names but permits an unchanged rename", () => {
    expect(() => semesterFields("  ", existing)).toThrow("学期名称不能为空");
    expect(() => semesterFields("学".repeat(41), existing)).toThrow("40");
    expect(() => semesterFields(" 2026-2027学年第一学期 ", existing)).toThrow(
      "已存在",
    );
    expect(semesterFields(existing[0]!.name, existing, "one").name).toBe(
      existing[0]!.name,
    );
    expect(semesterFields("学".repeat(40), existing).name).toHaveLength(40);
  });
  it("trims and extracts academic year and term, while allowing custom names", () => {
    expect(semesterFields(" 2026-2027学年第二学期 ", existing)).toEqual({
      name: "2026-2027学年第二学期",
      academic_year: "2026-2027",
      term: "第二学期",
    });
    expect(semesterFields("康复实训暑期班", existing)).toEqual({
      name: "康复实训暑期班",
      academic_year: "康复实训暑期班",
      term: "",
    });
  });
});
