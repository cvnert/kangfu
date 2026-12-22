import { it, expect } from "vitest";
import { parseTable, detectColumns, caseFields } from "./importTable";
it("保留带引号的逗号、换行和前导零学号", () =>
  expect(
    parseTable('学号,姓名,现病史\r\n001,"王,明","第一天\n第二天"'),
  ).toEqual([
    ["学号", "姓名", "现病史"],
    ["001", "王,明", "第一天\n第二天"],
  ]));
it("拒绝损坏的引号，识别旧版病例表头", () => {
  expect(() => parseTable('名字,描述\n张三,"缺少闭合')).toThrow();
  expect(
    detectColumns(["病例名", "患者姓名", "短期目标"], caseFields),
  ).toMatchObject({ title: 0, patientName: 1, goalShort: 2 });
});
