import { describe, expect, it } from "vitest";
import { createSSRApp, h } from "vue";
import { renderToString } from "vue/server-renderer";
import Radar from "../src/components/Radar.vue";

const labels = ["康复问诊", "康复评定", "康复治疗", "康复宣教"];
const render = (values: (number | null)[], comparison?: (number | null)[]) =>
  renderToString(
    createSSRApp({ render: () => h(Radar, { labels, values, comparison }) }),
  );
const plot = (html: string, id = "current") =>
  html.match(new RegExp(`<g data-series="${id}">(.*?)</g>`))?.[1] || "";

describe("ability radar", () => {
  it("connects two adjacent scored modules without inventing missing scores", async () => {
    const html = await render([58, 38, null, null]);
    expect(html).toMatch(
      /<path[^>]*d="M210,101\.7 L261\.3,180"[^>]*fill="none"[^>]*stroke="#2563eb"/,
    );
    expect(html).toContain("康复治疗：尚未完成");
    expect(html).toContain("康复宣教：尚未完成");
  });

  it("does not bridge missing axes or fill a partial series", async () => {
    const html = await render([58, null, 38, null]);
    expect(plot(html)).not.toContain("<path");
    expect(plot(html).match(/<circle/g)).toHaveLength(2);
  });

  it("connects neighboring scores across the last and first axes", async () => {
    const html = await render([60, null, null, 40]);
    expect(plot(html)).toContain('d="M156,180 L210,99" fill="none"');
  });

  it("closes and fills the radar only when all four modules have scores", async () => {
    const html = await render([100, 80, 60, 40]);
    expect(plot(html)).toContain(
      'd="M210,45 L318,180 L210,261 L156,180 Z" fill="#2563eb20"',
    );
    expect(plot(html).match(/<circle/g)).toHaveLength(4);
  });

  it("keeps a real zero as a scored point instead of treating it as missing", async () => {
    const html = await render([0, 40, null, null]);
    expect(plot(html)).toContain('d="M210,180 L264,180"');
    expect(html).toContain("康复问诊：0分");
  });

  it("shows one score as a point with an explanation", async () => {
    const html = await render([null, 40, null, null]);
    expect(plot(html)).not.toContain("<path");
    expect(plot(html).match(/<circle/g)).toHaveLength(1);
    expect(html).toContain("目前仅一个环节有成绩");
  });

  it("does not render invented points for absent or non-finite values", async () => {
    const html = await render([null, Number.NaN, Number.POSITIVE_INFINITY]);
    expect(plot(html)).not.toMatch(/<path|<circle/);
    expect(html).toContain("暂无有效成绩");
    expect(html).not.toMatch(/undefined|NaN|Infinity/);
  });

  it("uses the same gaps and connections for comparison data with a dashed line", async () => {
    const html = await render([60, 40, null, null], [80, 50, null, null]);
    expect(plot(html, "comparison")).toContain(
      'd="M210,72 L277.5,180" fill="none"',
    );
    expect(plot(html, "comparison")).toContain('stroke-dasharray="5 4"');
    expect(plot(html, "comparison").match(/<circle/g)).toHaveLength(2);
  });
});
