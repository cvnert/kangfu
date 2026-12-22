import type { Semester } from "./types";

export function semesterFields(
  value: string,
  existing: Semester[],
  id?: string,
) {
  const name = value.trim();
  if (!name) throw new Error("学期名称不能为空");
  if (name.length > 40) throw new Error("学期名称请控制在 40 个字以内");
  if (existing.some((s) => s.id !== id && s.name.trim() === name))
    throw new Error("已存在同名学期，请使用其他名称");
  const match = name.match(/^(.+?)学年(.+)$/);
  return {
    name,
    academic_year: match?.[1]?.trim() || name,
    term: match?.[2]?.trim() || "",
  };
}
