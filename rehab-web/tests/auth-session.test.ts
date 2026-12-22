import { it, expect, vi } from "vitest";
import { createPinia, setActivePinia } from "pinia";
const { request } = vi.hoisted(() => ({ request: vi.fn() }));
vi.mock("../src/core/api", () => ({
  api: request,
  setToken: vi.fn(),
  ApiError: class extends Error {
    status = 401;
  },
}));
import { useAuth } from "../src/core/auth";
it("cannot restore a previous identity after logout while me was pending", async () => {
  const saved = new Map([
    [
      "kangfu.vue.session.v1",
      JSON.stringify({
        token: "old",
        user: { username: "old", role: "student" },
      }),
    ],
  ]);
  vi.stubGlobal("sessionStorage", {
    getItem: (k: string) => saved.get(k) || null,
    setItem: (k: string, v: string) => saved.set(k, v),
    removeItem: (k: string) => saved.delete(k),
  });
  setActivePinia(createPinia());
  let resolve: (v: unknown) => void = () => {};
  request.mockImplementation(() => new Promise((r) => (resolve = r)));
  const auth = useAuth();
  const pending = auth.restore();
  auth.clear();
  resolve({ username: "old", role: "student" });
  await pending;
  expect(auth.user).toBe(null);
  expect(auth.verified).toBe(false);
  expect(saved.has("kangfu.vue.session.v1")).toBe(false);
  vi.unstubAllGlobals();
});
