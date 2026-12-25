import type { TFunction } from "i18next";
import { ApiError } from "../api/client";
import { formatResetTime } from "./resetTime";

/**
 * Turns a failed request into text the user can act on, in their language.
 * 4xx messages from the backend are already specific (e.g. a URL blocked by
 * robots.txt), so they pass through; network failures, 404 and 5xx get a
 * translated message with the next step.
 */
export function errorMessage(err: unknown, t: TFunction): string {
  if (err instanceof ApiError) {
    if (err.limit) {
      return `${t(`reason.${err.limit.reason}`)} ${t("errors.retryAt", { time: formatResetTime(err.limit.retryAt) })}`;
    }
    if (err.reason === "invalid_timestamp") return t("errors.invalidTimestamp");
    if (err.reason === "no_page_found") return t("errors.noPageFound");
    if (err.status === 404) return t("errors.notFound");
    if (err.status >= 500) return t("errors.server", { detail: err.message });
    return err.message;
  }
  // fetch() rejects with a TypeError when the server cannot be reached.
  if (err instanceof TypeError) return t("errors.network");
  return err instanceof Error ? err.message : String(err);
}
