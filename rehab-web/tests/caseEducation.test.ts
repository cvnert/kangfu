import { expect, it } from "vitest";
import {
  draftEducation,
  restoreDraft,
  goalSummary,
  lastState,
  type EducationTurn,
  type EducationSession,
} from "../src/core/education";
const patient: EducationTurn = {
  request_id: "turn-patient",
  topic: 0,
  role: "patient",
  question: "我的问题",
  answer: "学生回答",
  reply: "患者回应",
  teachBack: true,
  state: {
    emotion: { mood: "平静", level: 0 },
    cooperation: 3,
    trust: 4,
    understanding: 3,
    statuses: ["confirmed", "explained", "misunderstood", "untouched"],
  },
};
const family: EducationTurn = {
  ...patient,
  request_id: "turn-family",
  topic: 1,
  role: "family",
  state: undefined,
};
const session: EducationSession = {
  id: "a",
  questions: [
    { role: "patient", text: "患者问题" },
    { role: "family", text: "家属问题" },
  ],
  transcript: [patient, family],
};
it("summarizes only the active recipient's latest feedback", () => {
  expect(goalSummary(lastState(session.transcript, "patient"))).toEqual({
    explained: 2,
    confirmed: 1,
    confused: 1,
  });
  expect(lastState(session.transcript, "family")).toBeUndefined();
});
it("reconciles an interrupted request without erasing a different topic's draft", () => {
  const draft = draftEducation();
  draft.messages = { 0: "学生回答 ", 1: "家属的新话题" };
  draft.pending = {
    request_id: "turn-patient",
    message: "学生回答",
    version: 0,
    topic: 0,
  };
  restoreDraft(draft, session);
  expect(draft.pending).toBeNull();
  expect(draft.messages).toEqual({ 1: "家属的新话题" });
});
it("keeps a failed request until the server acknowledges it and preserves edits", () => {
  const draft = draftEducation();
  draft.messages[0] = "学生修改";
  draft.pending = {
    request_id: "turn-patient",
    message: "学生回答",
    version: 0,
    topic: 0,
  };
  restoreDraft(draft, { ...session, transcript: [] });
  expect(draft.pending?.message).toBe("学生回答");
  restoreDraft(draft, session);
  expect(draft.messages[0]).toBe("学生修改");
  expect(draft.pending).toBeNull();
});
