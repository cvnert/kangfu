import { beforeEach, expect, it, vi } from "vitest";
import { ref } from "vue";
import { api } from "../src/core/api";
import { useInquiryTurn } from "../src/core/inquiryTurn";
import type { Message } from "../src/core/types";

vi.mock("../src/core/api", () => ({
  api: vi.fn(),
  errorText: (e: Error) => e.message,
}));
const request = vi.mocked(api);
const reply = {
  message: { role: "patient", id: "answer", text: "两周了。" },
  guidance: null,
};
beforeEach(() => {
  request.mockReset();
});

it("shows a question before the session opens and commits one pair on reply", async () => {
  const history = ref<Message[]>([]);
  const turn = useInquiryTurn(() => history.value);
  const start = vi.fn();
  request.mockResolvedValueOnce({ id: "session" }).mockResolvedValueOnce(reply);
  turn.input.value = " 多久了？ ";
  const sent = turn.sendTurn("case", "", start);
  expect(turn.input.value).toBe("");
  expect(turn.sending.value).toBe(true);
  expect(turn.visibleMessages.value.map((m) => m.text)).toEqual(["多久了？"]);
  expect(history.value).toHaveLength(0);
  await sent;
  expect(start).toHaveBeenCalledWith("session");
  expect(turn.sending.value).toBe(false);
  expect(turn.visibleMessages.value.map((m) => m.text)).toEqual([
    "多久了？",
    "两周了。",
  ]);
});

it.each([true, false])(
  "restores failed text and retries once, recovered history = %s",
  async (restore) => {
    const history = ref<Message[]>([]);
    const turn = useInquiryTurn(() => history.value);
    request
      .mockRejectedValueOnce(new Error("超时"))
      .mockResolvedValueOnce({ ...reply, question_id: "q" });
    turn.input.value = "多久了？";
    await turn.sendTurn("case", "exam");
    expect(turn.error.value).toBe("超时");
    expect(turn.sending.value).toBe(false);
    expect(turn.input.value).toBe("多久了？");
    expect(turn.visibleMessages.value).toHaveLength(0);
    if (restore)
      history.value.push({ role: "user", text: "多久了？", id: "q" });
    const retry = turn.sendTurn("case", "exam");
    expect(turn.visibleMessages.value).toHaveLength(1);
    expect(turn.sending.value).toBe(true);
    expect(request.mock.calls[0]?.[2]).toEqual(request.mock.calls[1]?.[2]);
    await retry;
    expect(turn.visibleMessages.value.map((m) => m.id)).toEqual([
      "q",
      "answer",
    ]);
  },
);
