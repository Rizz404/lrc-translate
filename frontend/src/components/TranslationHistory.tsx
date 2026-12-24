import { useQuery } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { AlertTriangle, CheckCircle2, ChevronDown, XCircle } from "lucide-react";
import { api } from "../api/client";
import type { TranslationLog } from "../api/types";
import { formatElapsed } from "../hooks/useElapsedSeconds";
import { errorMessage } from "../utils/errorMessage";
import { reviewOutcome } from "../utils/review";

const STATUS = {
  success: { Icon: CheckCircle2, color: "text-success-300" },
  partial: { Icon: AlertTriangle, color: "text-warning-300" },
  failed: { Icon: XCircle, color: "text-danger-300" },
} as const;

function StatusLabel({ log }: { log: TranslationLog }) {
  const { t } = useTranslation();
  const { Icon, color } = STATUS[log.status];
  return (
    <span className={`inline-flex items-center gap-1.5 font-medium ${color}`}>
      <Icon className="size-4 shrink-0" />
      {t(`history.${log.status}`)}
    </span>
  );
}

/**
 * Whether recent AI translations of this track worked, and what the check for
 * doubtful lines found. TranslatePanel invalidates the query as runs change.
 */
export function TranslationHistory({ trackId }: { trackId: string }) {
  const { t, i18n } = useTranslation();
  const { data: logs, error } = useQuery({
    queryKey: ["translation-logs", trackId],
    queryFn: () => api.translationLogs(trackId),
  });

  if (error) {
    return (
      <p className="py-4 text-sm text-danger-300">
        {t("history.title")}: {errorMessage(error, t)}
      </p>
    );
  }
  if (!logs?.length) return null;

  const time = new Intl.DateTimeFormat(i18n.resolvedLanguage, { dateStyle: "medium", timeStyle: "short" });

  return (
    <details className="group text-sm">
      <summary className="flex min-h-11 cursor-pointer list-none flex-wrap items-center gap-x-3 py-4 [&::-webkit-details-marker]:hidden">
        <span className="font-semibold text-neutral-100">{t("history.title")}</span>
        <StatusLabel log={logs[0]} />
        <ChevronDown className="ml-auto size-4 text-neutral-400 transition-transform group-open:rotate-180" />
        {logs[0].review && (
          <span className="w-full text-neutral-300">{reviewOutcome(t, logs[0].review, logs[0].doubts)}</span>
        )}
      </summary>
      <ul className="divide-y divide-neutral-800 pb-4">
        {logs.map((log) => (
          <li key={log.id} className="flex flex-col gap-1 py-3 text-neutral-300">
            <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
              <StatusLabel log={log} />
              <span>
                {t("history.lines", { done: log.lines_translated, total: log.lines_total })} · {log.target_lang.toUpperCase()}
              </span>
              <span className="tabular-nums">{formatElapsed(Math.round(log.duration_ms / 1000))}</span>
              <time dateTime={log.created_at} className="text-neutral-400">
                {time.format(new Date(log.created_at))}
              </time>
            </div>
            {log.model && log.lines_translated > 0 && (
              <span className="break-words">{t("history.model", { model: log.model })}</span>
            )}
            {log.review && <span>{reviewOutcome(t, log.review, log.doubts)}</span>}
            {log.attempts?.map((a, i) => (
              <span key={i} className="break-words">
                {a.model && <span className="text-neutral-300">{t("history.attempt", { model: a.model })} </span>}
                {t(`reason.${a.reason}`)}
              </span>
            ))}
          </li>
        ))}
      </ul>
    </details>
  );
}
