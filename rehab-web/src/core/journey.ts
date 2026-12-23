import type { PatientReaction, Guidance, Module } from "./types";
export type JourneyStage =
  "inquiry" | "assessment" | "reassessment" | "complete";
export const journeyStages: Record<string, string> = {
  not_started: "未开始",
  inquiry: "接诊问诊",
  assessment: "初次评定",
  reassessment: "阶段复评",
  complete: "已完成",
};
export interface JourneyPatient {
  name: string;
  age: number;
  sex: "男" | "女";
  personality: string;
}
export interface Performance {
  alone: string;
  assisted: string;
}
export interface JourneyTask {
  id: string;
  label: string;
  condition: string;
  initial: Performance;
  reassessment: Performance;
}
export interface JourneyTemplate {
  patient: JourneyPatient;
  opening: string;
  background: string;
  facts: string[];
  reassessment_day: number;
  tasks: JourneyTask[];
}
export interface JourneyVersion {
  id: string;
  revision: number;
  published_at: string;
}
export interface JourneyDraft {
  revision: number;
  template: JourneyTemplate | null;
  versions: JourneyVersion[];
}
export interface JourneyTurn {
  id: string;
  message: string;
  reply: string;
  stage: JourneyStage;
  at: string;
  reaction: PatientReaction;
  guidance: Guidance;
  replaces?: string;
}
export interface JourneyObservation {
  id: string;
  task: string;
  label: string;
  condition: string;
  alone: string;
  assisted: string;
  stage: JourneyStage;
  reason: string;
  baseline_id: string | null;
  at: string;
}
export interface JourneyDecision {
  id: string;
  stage: JourneyStage;
  module: Module;
  label: string;
  content: Record<string, string | string[]>;
  evidence_ids: string[];
  at: string;
}
export interface JourneyCapability {
  module: Module;
  label: string;
  score: number | null;
  status: string;
  decision_ids: string[];
  count_in_formal_results: boolean;
  submission_id?: string;
}
export interface JourneyView {
  id: string;
  assignment_id: string;
  student_id: string;
  version: number;
  template_version: string;
  stage: JourneyStage;
  stage_name: string;
  day: number;
  patient: JourneyPatient;
  opening: string;
  can_write: boolean;
  turns: JourneyTurn[];
  observations: JourneyObservation[];
  decisions: JourneyDecision[];
  notes: Record<string, Record<string, string>>;
  branches: { id: string; replaced_by: string; turns: JourneyTurn[] }[];
  pending_rewrite: JourneyTurn | null;
  relationship: { trust: number; cooperation: number; pending: string };
  emotion: { mood: string; level: number };
  tasks: { id: string; label: string }[];
  capabilities: JourneyCapability[];
  reviews: { module: Module; score: number | null; reason: string }[];
}
export interface JourneyOperation {
  request_id: string;
  version: number;
  command: Record<string, unknown>;
}
export function journeyProgress(stage?: string) {
  return (
    (
      { inquiry: 0, assessment: 1, reassessment: 2, complete: 3 } as Record<
        string,
        number
      >
    )[stage || ""] || 0
  );
}
export function downloadJourney(view: JourneyView) {
  const url = URL.createObjectURL(
    new Blob(
      [
        JSON.stringify(
          {
            ...view,
            export_schema: "rehab-journey-evidence/v1",
            exported_at: new Date().toISOString(),
          },
          null,
          2,
        ),
      ],
      { type: "application/json" },
    ),
  );
  const a = document.createElement("a");
  a.href = url;
  a.download = `连续实训-${view.id}.json`;
  a.click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}
