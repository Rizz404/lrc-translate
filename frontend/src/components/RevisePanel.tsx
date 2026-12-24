import { useEffect, useState } from "react";
import type { FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { ChevronDown, Loader2 } from "lucide-react";
import { api, ApiError } from "../api/client";
import type { Proposal } from "../api/types";
import { useEditorStore } from "../store/editorStore";
import { errorMessage } from "../utils/errorMessage";
import { MAX_INSTRUCTIONS } from "../utils/languages";
import { formatResetTime } from "../utils/resetTime";
import { BTN_QUIET, BTN_TEXT, FIELD } from "../utils/ui";

const POLL_MS = 2000;

/**
 * The revision assistant: the user describes a change, the AI proposes new
 * lines, and each one is saved only when accepted. It runs on the server, so
 * proposals survive closing the page for a while.
 */
export function RevisePanel({ trackId }: { trackId: string }) {
  const { t } = useTranslation();
  const queryClient = useQueryClient();
  const [instruction, setInstruction] = useState("");
  const healthQuery = useQuery({ queryKey: ["health"], queryFn: api.health, staleTime: Infinity, retry: false });
  const notConfigured = healthQuery.data?.translate_model === "";

  const runKey = ["revision", trackId];
  const runQuery = useQuery({
    queryKey: runKey,
    queryFn: () => api.revision(trackId),
    refetchInterval: (query) => (query.state.data?.status === "running" ? POLL_MS : false),
  });
  const run = runQuery.data;
  // A run sends AI requests until it ends; the limits shown elsewhere follow.
  useEffect(() => {
    queryClient.invalidateQueries({ queryKey: ["limits"] });
  }, [queryClient, run?.id, run?.status]);

  const startMutation = useMutation({
    mutationFn: () => api.startRevision(trackId, instruction.trim()),
    onMutate: () => queryClient.cancelQueries({ queryKey: runKey }),
    onSuccess: (started) => queryClient.setQueryData(runKey, started),
    onError: (err) => {
      if (err instanceof ApiError && err.status === 409) queryClient.invalidateQueries({ queryKey: runKey });
    },
  });
  const isRunning = startMutation.isPending || run?.status === "running";
  const startError = startMutation.error;
  const startFailed = !!startError && !(startError instanceof ApiError && startError.status === 409);

  let status = "";
  let tone = "text-neutral-300";
  if (notConfigured) {
    status = t("reason.not_configured");
    tone = "text-warning-300";
  } else if (isRunning) {
    status = run?.status === "running" && run.model ? t("revise.runningModel", { model: run.model }) : t("revise.running");
  } else if (startFailed) {
    status =
      startError instanceof ApiError && startError.status === 429 && !startError.limit
        ? t("translate.busy")
        : errorMessage(startError, t);
    tone = "text-danger-300";
  } else if (run?.error) {
    status = `${t("revise.failed")} ${t(`reason.${run.error}`)}`;
    if (run.retry_at) status += ` ${t("errors.retryAt", { time: formatResetTime(run.retry_at) })}`;
    tone = "text-warning-300";
  } else if (run) {
    status = run.proposals.length > 0 ? t("revise.proposals", { count: run.proposals.length }) : t("revise.none");
    if (run.retry_at) {
      status += ` ${t("revise.cutDaily", { time: formatResetTime(run.retry_at) })}`;
      tone = "text-warning-300";
    } else if (run.cut) status += ` ${t("revise.cut")}`;
  }

  function submit(e: FormEvent) {
    e.preventDefault();
    if (instruction.trim() && !isRunning) startMutation.mutate();
  }

  return (
    <details className="group">
      <summary className="flex min-h-11 cursor-pointer list-none items-center justify-between gap-2 py-4 text-sm font-semibold text-neutral-100 [&::-webkit-details-marker]:hidden">
        {t("revise.title")}
        <ChevronDown className="size-4 text-neutral-400 transition-transform group-open:rotate-180" />
      </summary>
      <div className="flex flex-col gap-3 pb-5">
        <form onSubmit={submit} className="flex flex-col gap-2 sm:flex-row sm:items-end">
          <label className="flex flex-1 flex-col gap-1.5 text-sm text-neutral-300">
            {t("revise.label")}
            <input
              value={instruction}
              onChange={(e) => setInstruction(e.target.value)}
              maxLength={MAX_INSTRUCTIONS}
              placeholder={t("revise.placeholder")}
              className={FIELD}
            />
          </label>
          <button type="submit" disabled={!instruction.trim() || isRunning || notConfigured} className={BTN_QUIET}>
            {isRunning && <Loader2 className="size-4 animate-spin" aria-hidden />}
            {t("revise.button")}
          </button>
        </form>
        <p role="status" className={`text-sm break-words empty:-mt-3 ${tone}`}>
          {status}
        </p>
        {run && !isRunning && run.proposals.length > 0 && (
          <ul className="divide-y divide-neutral-800">
            {run.proposals.map((p) => (
              <ProposalRow key={`${run.id}-${p.line_id}`} trackId={trackId} runId={run.id} proposal={p} />
            ))}
          </ul>
        )}
      </div>
    </details>
  );
}

function ProposalRow({ trackId, runId, proposal }: { trackId: string; runId: string; proposal: Proposal }) {
  const { t } = useTranslation();
  const queryClient = useQueryClient();
  const patchLine = useEditorStore((s) => s.patchLine);
  const line = useEditorStore((s) => s.track?.lines.find((l) => l.id === proposal.line_id));
  const typing = useEditorStore((s) => s.drafts[proposal.line_id] !== undefined);
  const refresh = () => queryClient.invalidateQueries({ queryKey: ["revision", trackId] });

  const accept = useMutation({
    mutationFn: () => api.acceptProposal(trackId, runId, proposal.line_id),
    onSuccess: (saved) => {
      // The server sends no review mark with a saved line.
      patchLine(saved.id, { ...saved, review: undefined });
      refresh();
    },
  });
  const reject = useMutation({
    mutationFn: () => api.rejectProposal(trackId, runId, proposal.line_id),
    onSuccess: refresh,
  });

  const conflict = accept.error instanceof ApiError && accept.error.status === 409;
  // An edit made meanwhile wins, also one that is not saved yet.
  const changed = conflict || typing || (!!line && line.translation !== proposal.current);
  const busy = accept.isPending || reject.isPending;
  const failure = conflict ? null : (accept.error ?? reject.error);

  return (
    <li className="flex flex-col gap-1.5 py-4 text-sm">
      <span className="font-mono text-neutral-400">{proposal.timestamp}</span>
      <span className="break-words text-neutral-100">{proposal.original}</span>
      <span className="break-words text-neutral-400">
        <span className="sr-only">{t("revise.now")} </span>
        <del>{proposal.current}</del>
      </span>
      <span className="text-base break-words text-secondary-300">
        <span className="sr-only">{t("revise.proposed")} </span>
        {proposal.translation}
      </span>
      {proposal.reason && <span className="break-words text-neutral-300">{proposal.reason}</span>}
      {changed && <span className="text-warning-300">{t("revise.changed")}</span>}
      {failure && (
        <span role="alert" className="text-danger-300">
          {errorMessage(failure, t)}
        </span>
      )}
      <div className="flex flex-wrap justify-end gap-2">
        <button onClick={() => reject.mutate()} disabled={busy} className={BTN_TEXT}>
          {t("revise.reject")}
        </button>
        {!changed && (
          <button onClick={() => accept.mutate()} disabled={busy} className={BTN_QUIET}>
            {accept.isPending && <Loader2 className="size-4 animate-spin" aria-hidden />}
            {t("revise.accept")}
          </button>
        )}
      </div>
    </li>
  );
}
