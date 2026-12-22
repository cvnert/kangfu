import { it, expect } from "vitest";
import { validateAssessment, validateTreatment } from "./practiceValidation";
it("评定不得静默丢弃只填了一半的行", () => {
  expect(
    validateAssessment([
      {
        name: "活动",
        rows: [
          { name: "Barthel", reason: "日常生活自理依赖他人，需要确定协助程度" },
          { name: "Berg", reason: "" },
        ],
      },
    ]),
  ).toContain("理由");
});
it("治疗不得静默丢弃缺少操作的方案，空白占位行可忽略", () => {
  expect(
    validateTreatment({
      shortTerm: "两周内在保护下完成从床边起立",
      longTerm: "三个月内改善家庭活动的独立性",
      notes: "由治疗师评估后确定负荷，出现不适停止",
      plan: [
        {
          issue: "肌力不足",
          basis: "实际检查有肌力下降，限制手部活动",
          op: "",
        },
      ],
    }),
  ).toContain("操作");
});
