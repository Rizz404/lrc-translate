import type { TFunction } from "i18next";
import type { Line, ReviewState } from "../api/types";

/** What the check for doubtful lines came to, in the reader's language. */
export function reviewOutcome(t: TFunction, review: ReviewState, doubts = 0) {
  if (review === "running") return t("translate.reviewRunning");
  if (review === "failed") return t("translate.reviewFailed");
  if (review === "limited") return t("translate.reviewLimited");
  return doubts > 0 ? t("translate.reviewFound", { count: doubts }) : t("translate.reviewNone");
}

/** Whether the AI reviewer doubts the text the line has now. */
export const isDoubtful = (line: Line) => line.needs_review && line.review?.translation === line.translation;
