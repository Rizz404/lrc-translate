import { useQuery } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { AlertTriangle, CheckCircle2, ChevronDown, XCircle } from "lucide-react";
import { api } from "../api/client";
import type { TranslationLog } from "../api/types";
import { formatElapsed } from "../hooks/useElapsedSeconds";
import { errorMessage } from "../utils/errorMessage";

const STATUS = {
  success: { Icon: CheckCircle2, color: "text-success-400" },
  partial: { Icon: AlertTriangle, color: "text-warning-400" },
  failed: { Icon: XCircle, color: "text-danger-400" },
} as const;

function StatusLabel({ log }: { log: TranslationLog }) {
  const { t } = useTranslation();
  const { Icon, color } = STATUS[log.status];
  return (
    <span className={`inline-flex items-center gap-1.5 font-medium ${color}`}>
      <Icon className="size-3.5 shrink-0" />
      {t(`history.${log.status}`)}
    </span>
  );
}

/** Whether recent AI translations of this track worked. TranslatePanel invalidates the query after each run. */
export function TranslationHistory({ trackId }: { trackId: string }) {
  const { t, i18n } = useTranslation();
  const { data: logs, error } = useQuery({
    queryKey: ["translation-logs", trackId],
    queryFn: () => api.translationLogs(trackId),
  });

  if (error) {
    return (
      <p className="mt-3 text-xs text-danger-400">
        {t("history.title")}: {errorMessage(error, t)}
      </p>
    );
  }
  if (!logs?.length) return null;

  const time = new Intl.DateTimeFormat(i18n.resolvedLanguage, { dateStyle: "medium", timeStyle: "short" });

  return (
    <details className="group mt-3 rounded-xl border border-neutral-800/70 bg-neutral-900/40 text-xs">
      <summary className="flex cursor-pointer list-none items-center gap-3 px-4 py-3 [&::-webkit-details-marker]:hidden">
        <span className="text-sm font-medium text-neutral-300">{t("history.title")}</span>
        <StatusLabel log={logs[0]} />
        <ChevronDown className="ml-auto size-4 text-neutral-400 transition-transform group-open:rotate-180" />
      </summary>
      <ul className="divide-y divide-neutral-800/70 border-t border-neutral-800/70">
        {logs.map((log) => (
          <li key={log.id} className="flex flex-col gap-1 px-4 py-2.5 text-neutral-400">
            <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
              <StatusLabel log={log} />
              <span>
                {t("history.lines", { done: log.lines_translated, total: log.lines_total })} · {log.target_lang.toUpperCase()}
              </span>
              <span className="tabular-nums">{formatElapsed(Math.round(log.duration_ms / 1000))}</span>
              <time dateTime={log.created_at} className="text-neutral-500">
                {time.format(new Date(log.created_at))}
              </time>
            </div>
            {log.model && log.lines_translated > 0 && (
              <span className="break-words">{t("history.model", { model: log.model })}</span>
            )}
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
