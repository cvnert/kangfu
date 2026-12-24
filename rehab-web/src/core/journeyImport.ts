import { personalityOptions } from "./patient";
import type { JourneyTemplate, JourneyTask, Performance } from "./journey";

// The agent rejects unknown keys and duplicate task IDs. Reject malformed
// imports before they can replace the teacher's current edits.
export function parseJourneyTemplate(text: string): JourneyTemplate {
  let data;
  try {
    data = JSON.parse(text);
  } catch {
    throw new Error("JSON 格式错误，请检查文件内容");
  }
  const shape = (value: unknown, keys: string[]) =>
    value &&
    typeof value === "object" &&
    !Array.isArray(value) &&
    Object.keys(value).every((key) => keys.includes(key));
  const performance = (value: Performance) =>
    shape(value, ["alone", "assisted"]) &&
    typeof value.alone === "string" &&
    typeof value.assisted === "string";
  if (
    !shape(data, [
      "patient",
      "opening",
      "background",
      "reassessment_day",
      "tasks",
      "facts",
    ]) ||
    !shape(data.patient, ["name", "age", "sex", "personality"]) ||
    typeof data.patient.name !== "string" ||
    !Number.isInteger(data.patient.age) ||
    typeof data.opening !== "string" ||
    typeof data.background !== "string" ||
    !Number.isInteger(data.reassessment_day) ||
    !Array.isArray(data.facts) ||
    !data.facts.length ||
    data.facts.length > 30 ||
    !data.facts.every((f: unknown) => typeof f === "string") ||
    !Array.isArray(data.tasks) ||
    !data.tasks.length ||
    data.tasks.length > 10 ||
    !data.tasks.every(
      (t: JourneyTask) =>
        shape(t, ["id", "label", "condition", "initial", "reassessment"]) &&
        typeof t.id === "string" &&
        typeof t.label === "string" &&
        typeof t.condition === "string" &&
        performance(t.initial) &&
        performance(t.reassessment),
    )
  )
    throw new Error("JSON结构不完整，请按阶段模板格式导入");
  const template: JourneyTemplate = data;
  const patient = template.patient;
  if (patient.sex === undefined) patient.sex = "男";
  if (patient.personality === undefined) patient.personality = "焦虑型";
  if (
    !["男", "女"].includes(patient.sex) ||
    !personalityOptions.some(({ value }) => value === patient.personality)
  )
    throw new Error("请检查 JSON 中的患者性别和性格");
  const ids = new Set<string>();
  for (const task of template.tasks) {
    task.id = task.id.trim();
    if (!/^[a-z][a-z0-9_]{0,39}$/.test(task.id) || ids.has(task.id))
      throw new Error("请检查 JSON 中的观察活动编号，编号格式错误或重复");
    ids.add(task.id);
  }
  return template;
}
