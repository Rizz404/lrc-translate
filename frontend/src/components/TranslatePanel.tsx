import { useEffect, useRef, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { motion } from "motion/react";
import { useTranslation } from "react-i18next";
import { Languages, Loader2, MessageSquareText, RefreshCw, Trash2 } from "lucide-react";
import { api, ApiError } from "../api/client";
import { useEditorStore } from "../store/editorStore";
import { errorMessage } from "../utils/errorMessage";
import { MAX_INSTRUCTIONS, TARGET_LANGUAGES } from "../utils/languages";
import { formatElapsed, useElapsedSeconds } from "../hooks/useElapsedSeconds";
import type { Line, TranslateRequest, TranslateSource } from "../api/types";

interface Props {
  trackId: string;
}

const POLL_MS = 2000;

/**
 * Most common translation_lang among scrape-sourced lines — a track is
 * normally aligned from one scrape source, so this is almost always
 * unanimous; the vote just keeps it sane if lines came from more than one.
 */
function dominantScrapeLang(lines: Line[]): string {
  const counts = new Map<string, number>();
  for (const l of lines) {
    if (l.method !== "scrape" || !l.translation_lang) continue;
    counts.set(l.translation_lang, (counts.get(l.translation_lang) ?? 0) + 1);
  }
  let best = "";
  let bestCount = 0;
  for (const [lang, count] of counts) {
    if (count > bestCount) {
      best = lang;
      bestCount = count;
    }
  }
  return best;
}

/**
 * Translates the whole track with AI. The source is the original lyric unless
 * the user picks an imported (scraped) translation. A target language equal
 * to the source language makes no sense, so the panel offers to clear the
 * translation instead (`blockedReason`).
 *
 * The translation runs on the server and this panel follows it, so it also
 * picks up one that was started before the page was opened or reloaded.
 */
export function TranslatePanel({ trackId }: Props) {
  const { t } = useTranslation();
  const queryClient = useQueryClient();
  const track = useEditorStore((s) => s.track);
  const patchLine = useEditorStore((s) => s.patchLine);
  const requestTranslate = useEditorStore((s) => s.requestTranslate);
  const lines = track?.lines ?? [];

  // Set when the user chose "create & translate" (see LrcImportPanel).
  const [requested] = useState(() => {
    const pending = useEditorStore.getState().translateRequest;
    return pending?.trackId === trackId ? pending : null;
  });
  const [targetLang, setTargetLang] = useState(requested?.targetLang ?? "id");
  const [instructions, setInstructions] = useState(requested?.instructions ?? "");
  const [showInstructions, setShowInstructions] = useState(!!requested?.instructions);
  const [source, setSource] = useState<TranslateSource>("original");

  const hasScrapeData = lines.some((l) => l.method === "scrape");
  const effectiveSource = hasScrapeData ? source : "original";
  const scrapeLang = dominantScrapeLang(lines);
  const originalLang = track?.language ?? "";

  const blockedReason =
    !!originalLang && targetLang === originalLang
      ? ("translate.blockedOriginal" as const)
      : effectiveSource === "scrape" && !!scrapeLang && targetLang === scrapeLang
        ? ("translate.blockedScrape" as const)
        : null;

  // Cached indefinitely and never retried: the models are a startup-time
  // config choice, and this is only used for messages.
  const healthQuery = useQuery({
    queryKey: ["health"],
    queryFn: api.health,
    staleTime: Infinity,
    retry: false,
  });
  const notConfigured = healthQuery.data?.translate_model === "";

  // gcTime 0: a result left in the cache would put old text back over edits
  // made since when the user returns to this track.
  const runKey = ["translate-run", trackId];
  const runQuery = useQuery({
    queryKey: runKey,
    queryFn: () => api.translateRun(trackId),
    gcTime: 0,
    refetchInterval: (query) => (query.state.data?.status === "running" ? POLL_MS : false),
  });
  const run = runQuery.data;

  const startMutation = useMutation({
    mutationFn: (request: TranslateRequest) => api.startTranslation(trackId, request),
    onMutate: () => queryClient.cancelQueries({ queryKey: runKey }),
    onSuccess: (started) => queryClient.setQueryData(runKey, started),
    // Already running, started from another tab: follow that one instead.
    onError: (err) => {
      if (err instanceof ApiError && err.status === 409) queryClient.invalidateQueries({ queryKey: runKey });
    },
  });
  const isRunning = startMutation.isPending || run?.status === "running";
  const elapsed = useElapsedSeconds(isRunning, run?.status === "running" ? run.elapsed_ms : 0);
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
    } else if (run === null && wasRunning.current) {
      setInterrupted(true);
      queryClient.invalidateQueries({ queryKey: ["track", trackId] }); // part of it may be saved
    }
    if (wasRunning.current) queryClient.invalidateQueries({ queryKey: ["translation-logs", trackId] });
    wasRunning.current = false;
    // Only when the run changes state, not on every poll.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [run?.id, run?.status, run === null]);

  function translate() {
    startMutation.mutate({
      target_lang: targetLang,
      source: effectiveSource,
      instructions: instructions.trim() || undefined,
    });
  }

  const clearMutation = useMutation({
    mutationFn: () => api.clearTranslation(trackId),
    onSuccess: (resp) => {
      for (const line of resp.lines) patchLine(line.id, line);
    },
  });

  // Deferred so StrictMode's mount/unmount/mount cycle starts it only once.
  // The request is consumed, so coming back to this page does not repeat it.
  useEffect(() => {
    if (!requested) return;
    const id = setTimeout(() => {
      requestTranslate(null);
      if (!blockedReason) translate();
    }, 0);
    return () => clearTimeout(id);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const result = run?.status === "finished" && !isRunning ? run : null;
  const failed = result?.failed?.filter((f) => f.error !== "same_language") ?? [];

  return (
    <div className="flex flex-wrap items-center gap-2">
      {hasScrapeData && (
        <div
          role="group"
          aria-label={t("translate.sourceLabel")}
          className="flex items-center gap-1 rounded-lg border border-neutral-800 bg-neutral-900/60 p-1 text-xs"
        >
          {(["original", "scrape"] as const).map((option) => (
            <button
              key={option}
              onClick={() => setSource(option)}
              aria-pressed={source === option}
              title={t(option === "original" ? "translate.sourceOriginalTitle" : "translate.sourceScrapeTitle")}
              className={`tap rounded-md px-2 py-1 font-medium transition-colors ${
                source === option ? "bg-primary-600 text-white" : "text-neutral-400 hover:text-neutral-200"
              }`}
            >
              {t(option === "original" ? "translate.sourceOriginal" : "translate.sourceScrape")}
            </button>
          ))}
        </div>
      )}

      <select
        value={targetLang}
        onChange={(e) => setTargetLang(e.target.value)}
        aria-label={t("translate.targetLabel")}
        className="tap rounded-lg border border-neutral-800 bg-neutral-900/60 px-3 py-2 text-sm text-neutral-300 transition-colors hover:border-neutral-700 focus:border-primary-500/50"
      >
        {TARGET_LANGUAGES.map((l) => {
          const disabled =
            (!!originalLang && l.code === originalLang) ||
            (effectiveSource === "scrape" && !!scrapeLang && l.code === scrapeLang);
          return (
            <option key={l.code} value={l.code} disabled={disabled}>
              {l.label}
              {disabled ? t("translate.alreadyInLang") : ""}
            </option>
          );
        })}
      </select>

      <button
        onClick={() => setShowInstructions((v) => !v)}
        aria-expanded={showInstructions}
        aria-label={t("translate.instructionsLabel")}
        title={t("translate.instructionsLabel")}
        className={`tap inline-flex items-center justify-center rounded-lg border px-2.5 py-2 transition-colors ${
          showInstructions || instructions
            ? "border-primary-500/50 bg-primary-500/10 text-primary-300"
            : "border-neutral-800 bg-neutral-900/60 text-neutral-300 hover:border-neutral-700 hover:text-white"
        }`}
      >
        <MessageSquareText className="size-4" />
      </button>

      {blockedReason ? (
        <>
          <motion.button
            key="clear"
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            whileTap={{ scale: 0.95 }}
            onClick={() => clearMutation.mutate()}
            disabled={clearMutation.isPending}
            className="inline-flex items-center gap-2 rounded-lg bg-danger-600/90 px-3.5 py-2 text-sm font-medium text-white shadow-md shadow-danger-600/20 transition-colors hover:bg-danger-500 disabled:cursor-not-allowed disabled:bg-neutral-700 disabled:shadow-none"
          >
            {clearMutation.isPending ? (
              <Loader2 className="size-4 animate-spin" />
            ) : (
              <Trash2 className="size-4" />
            )}
            {t("translate.clear")}
          </motion.button>
          {/* Visible, not a title tooltip: touch screens never show tooltips. */}
          <span className="text-xs text-neutral-400">
            {t("translate.clearTitle", { reason: t(blockedReason) })}
          </span>
        </>
      ) : (
        <motion.button
          key="translate"
          initial={{ opacity: 0 }}
          animate={{ opacity: 1 }}
          whileTap={{ scale: 0.95 }}
          onClick={translate}
          disabled={isRunning || notConfigured}
          className="tap inline-flex items-center gap-2 rounded-lg bg-primary-600 px-3.5 py-2 text-sm font-medium text-white shadow-md shadow-primary-600/20 transition-colors hover:bg-primary-500 disabled:cursor-not-allowed disabled:bg-neutral-700 disabled:shadow-none"
        >
          {isRunning ? (
            <>
              <Loader2 className="size-4 animate-spin" />
              {t("translate.inProgress", { elapsed: formatElapsed(elapsed) })}
            </>
          ) : (
            <>
              <Languages className="size-4" />
              {t("translate.button")}
            </>
          )}
        </motion.button>
      )}

      {result && failed.length > 0 && !blockedReason && (
        <button
          // Same settings as the failed run, even if the controls changed since.
          onClick={() =>
            startMutation.mutate({
              target_lang: result.target_lang,
              source: result.source,
              instructions: result.instructions,
              line_ids: failed.map((f) => f.line_id),
            })
          }
          className="tap inline-flex items-center gap-2 rounded-lg border border-warning-500/40 bg-warning-500/10 px-3 py-2 text-sm font-medium text-warning-300 transition-colors hover:bg-warning-500/20"
        >
          <RefreshCw className="size-4" />
          {t("translate.retryFailed", { count: failed.length })}
        </button>
      )}

      {showInstructions && (
        <input
          value={instructions}
          onChange={(e) => setInstructions(e.target.value)}
          maxLength={MAX_INSTRUCTIONS}
          aria-label={t("translate.instructionsLabel")}
          placeholder={t("translate.instructionsPlaceholder")}
          className="tap w-full basis-full rounded-lg border border-neutral-800 bg-neutral-900/70 px-3 py-2 text-sm text-neutral-200 outline-none transition-colors placeholder:text-neutral-500 focus:border-primary-500/50 focus:ring-2 focus:ring-primary-500/40"
        />
      )}

      <div role="status" className="contents text-xs">
        {notConfigured && <span className="text-xs text-warning-300">{t("reason.not_configured")}</span>}
        {isRunning && (
          <span className="text-xs text-neutral-400">
            {run?.status === "running" && run.model
              ? t("translate.captionModel", { model: run.model })
              : t("translate.captionDefault")}
          </span>
        )}
        {result && (
          <span className={`text-xs ${failed.length > 0 ? "text-warning-300" : "text-neutral-400"}`}>
            {failed.length > 0
              ? t("translate.resultWithFailed", {
                  count: result.lines.length,
                  failed: failed.length,
                  elapsed: formatElapsed(Math.round(result.elapsed_ms / 1000)),
                })
              : t("translate.result", {
                  count: result.lines.length,
                  elapsed: formatElapsed(Math.round(result.elapsed_ms / 1000)),
                })}
            {failed.length > 0 && ` ${t(`reason.${failed[0].error}`)}`}
            {!!result.skipped_manual && ` ${t("translate.skippedManual", { count: result.skipped_manual })}`}
            {!!result.skipped_changed && ` ${t("translate.skippedChanged", { count: result.skipped_changed })}`}
          </span>
        )}
        {interrupted && !isRunning && (
          <span className="text-xs text-warning-300">{t("translate.interrupted")}</span>
        )}
        {startFailed && (
          <span className="text-xs text-danger-400">
            {startError instanceof ApiError && startError.status === 429
              ? t("translate.busy")
              : errorMessage(startError, t)}
          </span>
        )}
        {isRunning && runQuery.isError && (
          <span className="text-xs text-warning-300">{errorMessage(runQuery.error, t)}</span>
        )}
        {clearMutation.isSuccess && (
          <span className="text-xs text-neutral-500">
            {t("translate.cleared", { count: clearMutation.data.lines.length })}
          </span>
        )}
        {clearMutation.isError && (
          <span className="text-xs text-danger-400">{errorMessage(clearMutation.error, t)}</span>
        )}
      </div>
    </div>
  );
}
