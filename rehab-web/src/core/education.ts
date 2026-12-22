export const people = { patient: "患者", family: "家属" } as const;
export type Role = keyof typeof people;
export const labels = {
  untouched: "未涉及",
  explained: "已讲解",
  misunderstood: "存在误解",
  confirmed: "已确认理解",
} as const;
export type GoalStatus = keyof typeof labels;
export interface EducationState {
  emotion: { mood: string; level: number };
  trust: number;
  cooperation: number;
  understanding: number;
  statuses: GoalStatus[];
}
export interface EducationTurn {
  role: Role;
  topic: number;
  request_id: string;
  question: string;
  answer: string;
  reply: string;
  teachBack: boolean;
  state?: EducationState;
}
export interface EducationSession {
  id: string;
  goals?: string[];
  questions: { role: Role; text: string }[];
  transcript: EducationTurn[];
  submission?: string;
}
export function lastState(turns: EducationTurn[], role: Role) {
  for (let i = turns.length - 1; i >= 0; i--)
    if (turns[i].role === role) return turns[i].state;
}
export function goalSummary(state?: EducationState) {
  const statuses = state?.statuses ?? [];
  return {
    explained: statuses.filter((x) => x === "explained" || x === "confirmed")
      .length,
    confirmed: statuses.filter((x) => x === "confirmed").length,
    confused: statuses.filter((x) => x === "misunderstood").length,
  };
}
export function draftEducation() {
  return {
    session: "",
    topic: 0,
    started: Date.now(),
    messages: {} as Record<number, string>,
    pending: null as null | {
      request_id: string;
      topic: number;
      version: number;
      message: string;
    },
  };
}
export function restoreDraft(
  draft: ReturnType<typeof draftEducation>,
  session: EducationSession,
) {
  const pending = draft.pending;
  if (
    pending &&
    session.transcript.some((t) => t.request_id === pending.request_id)
  ) {
    if (draft.messages[pending.topic]?.trim() === pending.message)
      delete draft.messages[pending.topic];
    draft.pending = null;
  }
  if (!session.questions[draft.topic]) draft.topic = 0;
  draft.session = session.id;
}
