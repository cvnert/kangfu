import type { AssessmentGroup, Payload } from "./types";
export function validateAssessment(groups: AssessmentGroup[]) {
  for (const g of groups) {
    const rows = g.rows.filter((r) => r.name.trim() || r.reason.trim());
    if (!rows.length) return `${g.name}：至少填写一项评定名称和选择理由`;
    for (const r of rows) {
      if (!r.name.trim() || r.reason.trim().length < 10)
        return `${g.name}：请补全评定名称，选择理由至少 10 字`;
      if (
        [
          "评定",
          "评估",
          "检查",
          "测试",
          "项目",
          "一般",
          "其他",
          "综合",
        ].includes(r.name.trim())
      )
        return `${g.name}：项目名称过于笼统，请填写具体方法或量表`;
    }
  }
  return "";
}
export function validateTreatment(payload: Payload) {
  const rows = (payload.plan || []).filter(
    (r) => r.issue.trim() || r.basis.trim() || r.op.trim(),
  );
  if (!rows.length) return "请至少填写一项治疗方案";
  for (const r of rows) {
    if (
      !r.issue.trim() ||
      r.basis.trim().length < 10 ||
      r.op.trim().length < 10
    )
      return "请补全每项方案的问题、选择依据和具体操作（依据、操作各至少 10 字）";
  }
  if (
    [payload.shortTerm, payload.longTerm, payload.notes].some(
      (t) => (t || "").trim().length < 10,
    )
  )
    return "短期目标、长期目标和安全注意事项各至少填写 10 字";
  return "";
}
