export const personalityOptions = [
  "配合型",
  "焦虑型",
  "抵触型",
  "沉默型",
  "健谈型",
  "情绪低落型",
  "认知障碍模拟",
  "家属主导型",
].map((value) => ({ label: value, value }));

export const teachingFields = [
  ["focus", "教学重点"],
  ["inquiryPoints", "问诊信息点"],
  ["referenceAnswer", "教学参考答案"],
  ["scoringPoints", "评分要点"],
] as const;

export function patientSummary(patient: Record<string, string | number>) {
  const name = String(patient.name || "").trim();
  const sex = String(patient.sex || "").trim();
  const rawAge = patient.age;
  const hasAge =
    rawAge !== undefined &&
    String(rawAge).trim() !== "" &&
    Number.isFinite(Number(rawAge));
  if (!name && !sex && !hasAge)
    return String(patient.description || "患者信息未填写");
  return [name || "姓名未填写", sex, hasAge ? `${rawAge}岁` : ""]
    .filter(Boolean)
    .join(" · ");
}
