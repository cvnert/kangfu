import { it, expect, vi } from "vitest";
import { createPinia, setActivePinia } from "pinia";
const { request } = vi.hoisted(() => ({ request: vi.fn() }));
vi.mock("../src/core/api", () => ({ api: request }));
import { useStudent } from "../src/core/data";
it("ignores an old account response arriving after logout/reset", async () => {
  setActivePinia(createPinia());
  let resolveCases: (v: unknown) => void = () => {};
  request.mockImplementation((path: string) =>
    path.includes("/cases")
      ? new Promise((resolve) => (resolveCases = resolve))
      : Promise.resolve([]),
  );
  const store = useStudent();
  const pending = store.load();
  store.reset();
  resolveCases([{ id: "private-old-account-case" }]);
  await pending;
  expect(store.cases).toEqual([]);
  expect(store.loaded).toBe(false);
  request.mockResolvedValue([]);
  await store.load();
  expect(store.loaded).toBe(true);
});
