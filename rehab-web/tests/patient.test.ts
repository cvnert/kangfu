import { it, expect } from "vitest";
import { patientSummary } from "../src/core/patient";
it("shows missing fields explicitly while preserving real sex, age and age zero", () => {
  expect(patientSummary({ name: "", sex: "女", age: "78" })).toBe(
    "姓名未填写 · 女 · 78岁",
  );
  expect(patientSummary({ name: "测试", sex: "男", age: 0 })).toBe(
    "测试 · 男 · 0岁",
  );
  expect(patientSummary({})).toBe("患者信息未填写");
});
