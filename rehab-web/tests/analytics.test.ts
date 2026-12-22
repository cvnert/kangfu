import { it, expect } from "vitest";
import { attempts, ability, aggregate } from "../src/core/analytics";
import { parseRoster } from "../src/core/roster";
import type { Submission } from "../src/core/types";
const sub = (
  id: string,
  student: string,
  score: number | null,
  module = "inquiry",
  at = "2026-01-01",
): Submission => ({
  id,
  student_id: student,
  score,
  ai_score: score,
  teacher_score: null,
  module: module as Submission["module"],
  submitted_at: at,
  case_id: "c",
  assignment_id: null,
  payload: {},
  dimensions: [],
  suggestions: [],
  elapsed_seconds: 2,
});
it("numbers attempts before filters and keeps assignment histories separate", () => {
  const records = [
    sub("b", "s", 90, "inquiry", "2026-01-02"),
    sub("a", "s", 0),
    { ...sub("c", "s", 80), assignment_id: "a" },
  ];
  expect(attempts(records)).toEqual({ a: 1, b: 2, c: 1 });
});
it("ability uses latest grade including zero; missing modules remain missing", () => {
  const records = [
    sub("a", "s", 90),
    sub("b", "s", 0, "inquiry", "2026-01-02"),
    sub("c", "s", null, "assessment"),
  ];
  expect(ability(records, "s").map((x) => x.value)).toEqual([
    0,
    null,
    null,
    null,
  ]);
  expect(aggregate(records, "highest")).toBe(90);
  expect(aggregate(records, "latest")).toBe(0);
});
it("parses TXT/CSV names and leading-zero student ids; detects duplicates", () => {
  expect(
    parseRoster(
      "学号\t姓名\t性别\t班级\n00123\t王小明\t男\t一班\n00123\t李同学\t女\t一班",
    ).map((x) => [x.sid, x.name, x.error]),
  ).toEqual([
    ["00123", "王小明", ""],
    ["00123", "李同学", "文件内学号重复"],
  ]);
  expect(parseRoster('学号,姓名\n00124,"王,小明"')[0]?.name).toBe("王,小明");
});
