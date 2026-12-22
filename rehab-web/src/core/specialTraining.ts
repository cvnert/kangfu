import { dimensionMeans, finalScore } from "./analytics";
import { latestByContext } from "./learning";
import { number } from "./format";
import { modules, type Module, type Submission } from "./types";

export interface TrainingRecommendation {
  module: Module;
  name: string;
  score: number | null;
  topic: string;
  attempts: number;
}

export interface TrainingQuestion {
  stem: string;
  options: string[];
  answer_index: number;
  explanation: string;
}

function missedTopic(records: Submission[]): string {
  const counts = new Map<string, number>();
  for (const record of records) {
    for (const point of record.payload?.infoPoints ?? []) {
      const topic = point.name?.trim();
      if (point.status === "missing" && point.hit === false && topic)
        counts.set(topic, (counts.get(topic) ?? 0) + 1);
    }
  }
  return [...counts].sort((left, right) => right[1] - left[1])[0]?.[0] ?? "";
}

export function specialTrainingPlan(records: Submission[]): TrainingRecommendation[] {
  const latest = latestByContext(records.filter((record) => finalScore(record) !== null));
  return modules
    .map((module) => {
      const own = latest.filter((record) => record.module === module.id);
      const score = own.length
        ? own.reduce((sum, record) => sum + (finalScore(record) ?? 0), 0) / own.length
        : null;
      const graded = own.map((record) => ({
        ...record,
        dimensions: (record.dimensions ?? []).filter((dimension) => {
          const max = number(dimension.max) ?? number(dimension.max_score);
          const value = number(dimension.score);
          return dimension.name?.trim() && max !== null && max > 0 &&
            value !== null && value >= 0 && value <= max;
        }),
      }));
      const missed = module.id === "inquiry" ? missedTopic(own) : "";
      const topic = missed || (dimensionMeans(graded)[0]?.name ?? "");
      return {
        module: module.id,
        name: module.name,
        score,
        topic: topic.trim(),
        attempts: own.length,
      };
    })
    .sort((left, right) => {
      if (left.score === null) return right.score === null ? 0 : 1;
      if (right.score === null) return -1;
      return left.score - right.score;
    });
}
