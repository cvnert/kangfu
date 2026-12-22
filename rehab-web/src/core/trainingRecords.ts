import type { Module } from "./types";
export interface TrainingRecord {
  id: string;
  module: Module;
  topic: string;
  stem: string;
  options: string[];
  favorite: boolean;
  mastered: boolean;
  attempts: number;
  wrong_attempts: number;
  last_correct: boolean | null;
  created_at: string;
}
export interface TrainingAttempt {
  id: string;
  choice: number;
  correct: boolean;
  created_at: string;
}
export interface SavedQuestion extends TrainingRecord {
  history: TrainingAttempt[];
  answer_index?: number;
  explanation?: string;
}
export interface TrainingAnswer {
  choice: number;
  correct: boolean;
  answer_index: number;
  explanation: string;
}
