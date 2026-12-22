import { describe, it, expect } from "vitest";
import { homeFor, allowed } from "../src/core/permissions";

describe("server-issued account roles", () => {
  it("routes students and teachers to their own workspace without a role selector", () => {
    expect(homeFor("student")).toBe("/student/cases");
    expect(homeFor("teacher")).toBe("/teacher/dashboard");
    expect(homeFor("admin")).toBe("/teacher/dashboard");
    expect(homeFor("unexpected")).toBe("/login");
  });
  it("blocks cross-role and unauthenticated routes while allowing shared result views", () => {
    expect(allowed("student", "/teacher/classes")).toBe(false);
    expect(allowed("teacher", "/student/cases")).toBe(false);
    expect(allowed("", "/teacher/dashboard")).toBe(false);
    expect(allowed("student", "/student/practice/case_demo")).toBe(true);
    expect(allowed("teacher", "/teacher/grades")).toBe(true);
    expect(allowed("admin", "/teacher/classes")).toBe(true);
    expect(allowed("unexpected", "/student/cases")).toBe(false);
  });
});
