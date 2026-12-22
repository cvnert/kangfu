import { it, expect, vi } from "vitest";
const { send, push, load } = vi.hoisted(() => ({
  send: vi.fn(),
  push: vi.fn(),
  load: vi.fn(),
}));
vi.mock("../src/core/api", () => ({
  api: send,
  errorText: (e: Error) => e.message,
}));
vi.mock("../src/core/data", () => ({ useStudent: () => ({ load }) }));
vi.mock("vue-router", () => ({
  useRoute: () => ({ query: { assignment: "a" } }),
  useRouter: () => ({ push }),
}));
import { useSubmission } from "../src/core/practice";
it("releases the busy navigation guard before opening the saved report", async () => {
  send.mockResolvedValue({ id: "saved" });
  load.mockResolvedValue(undefined);
  const flow = useSubmission("case", "inquiry");
  push.mockImplementation(() => {
    expect(flow.busy.value).toBe(false);
    return Promise.resolve();
  });
  await flow.submit({ session_id: "session" }, undefined, 99);
  expect(flow.error.value).toBe("");
  expect(push).toHaveBeenCalledWith("/student/records/saved");
  expect(send.mock.calls[0]?.[2]).toMatchObject({
    assignment_id: "a",
    elapsed_seconds: 99,
    payload: { session_id: "session" },
  });
});
