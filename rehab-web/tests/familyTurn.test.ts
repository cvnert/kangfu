import { expect, it, vi } from "vitest";
import { ref } from "vue";
import { api } from "../src/core/api";
import { useInquiryTurn } from "../src/core/inquiryTurn";
import type { Message } from "../src/core/types";
vi.mock("../src/core/api", () => ({
  api: vi.fn(),
  errorText: () => "服务暂不可用",
}));
it("keeps the family addressee through retry and restores plain input", async () => {
  const messages = ref<Message[]>([]);
  const turn = useInquiryTurn(() => messages.value);
  const mock = vi.mocked(api);
  mock
    .mockRejectedValueOnce(new Error())
    .mockResolvedValueOnce({
      message: { id: "r", role: "family", text: "我会陪他。" },
    });
  turn.family.value = true;
  turn.input.value = "平时由谁陪同？";
  await turn.sendTurn("c", "s");
  expect(turn.input.value).toBe("平时由谁陪同？");
  await turn.sendTurn("c", "s");
  expect(mock.mock.calls[0]?.[2]).toEqual(mock.mock.calls[1]?.[2]);
  expect(messages.value[0]?.text).toBe("【问家属】平时由谁陪同？");
  expect(messages.value[1]?.role).toBe("family");
});
