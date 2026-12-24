import { useEffect, useRef, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { Loader2 } from "lucide-react";
import { api, ApiError } from "../api/client";
import { useEditorStore } from "../store/editorStore";
import { errorMessage } from "../utils/errorMessage";
import { formatResetTime } from "../utils/resetTime";
import { BTN_QUIET, toggleOption } from "../utils/ui";

/**
 * Romanizes the track on the server and shows the result. Lines with a scraped
 * or manually edited romanization are protected there and never overwritten.
 */
function useRomanize(trackId: string) {
  const patchLine = useEditorStore((s) => s.patchLine);
  const setShowRomanized = useEditorStore((s) => s.setShowRomanized);
  return useMutation({
    mutationFn: () => api.romanizeTrack(trackId),
    onSuccess: (resp) => {
      for (const line of resp.lines) patchLine(line.id, line);
      setShowRomanized(true);
    },
  });
}

/** Original/Romaji switch. The first switch to romaji also creates it. */
export function RomajiToggle({ trackId }: { trackId: string }) {
  const { t } = useTranslation();
  const hasRomanized = useEditorStore((s) => s.track?.lines.some((l) => l.romanized) ?? false);
  const showRomanized = useEditorStore((s) => s.showRomanized);
  const setShowRomanized = useEditorStore((s) => s.setShowRomanized);
  const romanize = useRomanize(trackId);

  return (
    <div className="relative -mr-2.5 ml-auto">
      <div role="group" aria-label={t("romanize.modeLabel")} className="flex">
        <button onClick={() => setShowRomanized(false)} aria-pressed={!showRomanized} className={toggleOption(!showRomanized)}>
          {t("romanize.original")}
        </button>
        <button
          onClick={() => (hasRomanized ? setShowRomanized(true) : romanize.mutate())}
          aria-pressed={showRomanized}
          disabled={romanize.isPending}
          className={toggleOption(showRomanized)}
        >
          {romanize.isPending && <Loader2 className="size-4 animate-spin" aria-hidden />}
          {t("romanize.romaji")}
        </button>
      </div>
      {romanize.isError && (
        <p role="alert" className="absolute top-full right-0 z-10 w-60 rounded-xl bg-neutral-800 p-3 text-sm text-danger-300">
          {errorMessage(romanize.error, t)}
        </p>
      )}
    </div>
  );
}

/** Runs the romanization again, for example after correcting the original lyric. */
export function RomanizeAgain({ trackId }: { trackId: string }) {
  const { t } = useTranslation();
  const protectedCount = useEditorStore(
    (s) => s.track?.lines.filter((l) => l.romanized_source === "scrape" || l.romanized_source === "manual").length ?? 0,
  );
  const romanize = useRomanize(trackId);

  return (
    <div className="flex flex-wrap items-center gap-x-4 gap-y-2 py-4">
      <button onClick={() => romanize.mutate()} disabled={romanize.isPending} className={BTN_QUIET}>
        {romanize.isPending && <Loader2 className="size-4 animate-spin" aria-hidden />}
        {t("romanize.button")}
      </button>
      <p role="status" className="text-sm text-neutral-300">
        {romanize.isError ? (
          <span className="text-danger-300">{errorMessage(romanize.error, t)}</span>
        ) : romanize.isSuccess ? (
          t("romanize.done", { count: romanize.data.lines.length })
        ) : (
          protectedCount > 0 && t("romanize.protectedNote", { count: protectedCount })
        )}
      </p>
    </div>
  );
}

const POLL_MS = 2000;

/**
 * Romanizes the whole song with AI, which can choose readings from context.
 * It runs on the server like a translation, so this also picks up a run that
 * was started before the page was opened.
 */
export function AiRomanize({ trackId }: { trackId: string }) {
  const { t } = useTranslation();
  const queryClient = useQueryClient();
  const patchLine = useEditorStore((s) => s.patchLine);
  const setShowRomanized = useEditorStore((s) => s.setShowRomanized);
  const healthQuery = useQuery({ queryKey: ["health"], queryFn: api.health, staleTime: Infinity, retry: false });
  const notConfigured = healthQuery.data?.translate_model === "";

  const runKey = ["romanize-run", trackId];
  const runQuery = useQuery({
    queryKey: runKey,
    queryFn: () => api.aiRomanizeRun(trackId),
    gcTime: 0,
    refetchInterval: (query) => (query.state.data?.status === "running" ? POLL_MS : false),
  });
  const run = runQuery.data;

  const startMutation = useMutation({
    mutationFn: () => api.startAiRomanization(trackId),
    onMutate: () => queryClient.cancelQueries({ queryKey: runKey }),
    onSuccess: (started) => queryClient.setQueryData(runKey, started),
    onError: (err) => {
      if (err instanceof ApiError && err.status === 409) queryClient.invalidateQueries({ queryKey: runKey });
    },
  });
  const isRunning = startMutation.isPending || run?.status === "running";
  const startError = startMutation.error;
  const startFailed = !!startError && !(startError instanceof ApiError && startError.status === 409);

  // A run that disappears was lost to a server restart.
  const [interrupted, setInterrupted] = useState(false);
  const wasRunning = useRef(false);
  useEffect(() => {
    if (run?.status === "running") {
      wasRunning.current = true;
      setInterrupted(false);
      return;
    }
    if (run?.status === "finished") {
      for (const line of run.lines) patchLine(line.id, line);
      // Switch over only for someone who was waiting for it.
      if (wasRunning.current && run.lines.length > 0) setShowRomanized(true);
    } else if (run === null && wasRunning.current) {
      setInterrupted(true);
    }
    wasRunning.current = false;
    // Only when the run changes state, not on every poll.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [run?.id, run?.status, run === null]);

  const failure = run?.status === "finished" ? run.failed?.[0] : undefined;
  let status = t("romanize.aiHint");
  let tone = "text-neutral-300";
  if (notConfigured) {
    status = t("reason.not_configured");
    tone = "text-warning-300";
  } else if (isRunning) {
    status =
      run?.status === "running" && run.model
        ? t("romanize.aiRunningModel", { model: run.model })
        : t("romanize.aiRunning");
  } else if (startFailed) {
    status =
      startError instanceof ApiError && startError.status === 429 && !startError.limit
        ? t("translate.busy")
        : errorMessage(startError, t);
    tone = "text-danger-300";
  } else if (interrupted) {
    status = t("romanize.aiInterrupted");
    tone = "text-warning-300";
  } else if (failure) {
    status = `${t("romanize.aiFailed")} ${t(`reason.${failure.error}`)}`;
    if (run?.retry_at) status += ` ${t("errors.retryAt", { time: formatResetTime(run.retry_at) })}`;
    tone = "text-warning-300";
  } else if (run?.status === "finished") {
    status = t("romanize.aiDone", { count: run.lines.length });
  }

  return (
    <div className="flex flex-wrap items-center gap-x-4 gap-y-2 py-4">
      <button
        onClick={() => startMutation.mutate()}
        disabled={isRunning || notConfigured}
        className={BTN_QUIET}
      >
        {isRunning && <Loader2 className="size-4 animate-spin" aria-hidden />}
        {t("romanize.aiButton")}
      </button>
      <p role="status" className={`min-w-0 flex-1 basis-60 text-sm break-words ${tone}`}>
        {status}
      </p>
    </div>
  );
}
