import { useEffect, useRef, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { Loader2 } from "lucide-react";
import { api, ApiError } from "../api/client";
import { useEditorStore } from "../store/editorStore";
import { errorMessage } from "../utils/errorMessage";
import { MAX_INSTRUCTIONS, TARGET_LANGUAGES } from "../utils/languages";
import { formatElapsed, useElapsedSeconds } from "../hooks/useElapsedSeconds";
import { BTN_PRIMARY, BTN_QUIET, BTN_TEXT, FIELD } from "../utils/ui";
import { ReviewNavigator, type Review } from "./ReviewNavigator";
import type { Line, TranslateRequest, TranslateSource } from "../api/types";

interface Props {
  trackId: string;
  hasTranslation: boolean;
  review: Review;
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
 * The bar at the bottom of the editor. It leads with what comes next: translate
 * a new song, then step through unchecked lines.
 *
 * Translates the whole track with AI. The source is the original lyric unless
 * the user picks an imported (scraped) translation. A target language equal
 * to the source language makes no sense, so the panel offers to clear the
 * translation instead (`blockedReason`).
 *
 * The translation runs on the server and this panel follows it, so it also
 * picks up one that was started before the page was opened or reloaded.
 */
export function TranslatePanel({ trackId, hasTranslation, review }: Props) {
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
  // Null until the user decides: a song without a translation starts open.
  const [settingsOpen, setSettingsOpen] = useState<boolean | null>(null);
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

  // Success is only news to someone who saw the run; the server reports it for an hour.
  const [followed, setFollowed] = useState(false);
  // A run that disappears was lost to a server restart.
  const [interrupted, setInterrupted] = useState(false);
  const wasRunning = useRef(false);
  useEffect(() => {
    if (run?.status === "running") {
      wasRunning.current = true;
      setFollowed(true);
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
    setSettingsOpen(false);
    startMutation.mutate({
      target_lang: targetLang,
      source: effectiveSource,
      instructions: instructions.trim() || undefined,
    });
  }

  const clearMutation = useMutation({
    mutationFn: () => api.clearTranslation(trackId),
    onSuccess: (resp) => {
      setSettingsOpen(false);
      for (const line of resp.lines) patchLine(line.id, line);
    },
  });

  // Deferred so StrictMode's mount/unmount/mount cycle starts it only once.
  // The request is consumed, so coming back to this page does not repeat it.
  useEffect(() => {
    if (!requested) return;
    const id = setTimeout(() => {
      requestTranslate(null);
      if (blockedReason) setSettingsOpen(true); // explains why
      else translate();
    }, 0);
    return () => clearTimeout(id);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // Tells .between-bars (index.css) how much of the page this bar covers.
  const barRef = useRef<HTMLElement>(null);
  useEffect(() => {
    const bar = barRef.current;
    if (!bar) return;
    const root = document.documentElement;
    const observer = new ResizeObserver(() => {
      root.style.setProperty("--bottom-bar", `${bar.offsetHeight}px`);
    });
    observer.observe(bar);
    return () => {
      observer.disconnect();
      root.style.removeProperty("--bottom-bar");
    };
  }, []);

  const result = run?.status === "finished" && !isRunning ? run : null;
  const failed = result?.failed?.filter((f) => f.error !== "same_language") ?? [];
  const showSettings = !isRunning && (settingsOpen ?? (!hasTranslation && !requested));
  const allChecked = hasTranslation && review.total === 0;

  return (
    <section
      ref={barRef}
      aria-label={t("translate.barLabel")}
      className="sticky bottom-0 z-20 border-t border-neutral-700 bg-neutral-900"
    >
      <div className="mx-auto flex max-w-2xl flex-col gap-3 px-6 pt-3 pb-4 lg:max-w-5xl">
        {showSettings && (
          <div className="flex flex-col gap-3 pt-1 sm:flex-row sm:items-end">
            {hasScrapeData && (
              <label className="flex flex-col gap-1.5 text-sm text-neutral-300">
                {t("translate.sourceLabel")}
                <select value={source} onChange={(e) => setSource(e.target.value as TranslateSource)} className={FIELD}>
                  <option value="original">{t("translate.sourceOriginal")}</option>
                  <option value="scrape">{t("translate.sourceScrape")}</option>
                </select>
              </label>
            )}
            <label className="flex flex-col gap-1.5 text-sm text-neutral-300">
              {t("translate.targetLabel")}
              <select value={targetLang} onChange={(e) => setTargetLang(e.target.value)} className={FIELD}>
                {TARGET_LANGUAGES.map((l) => {
                  const same =
                    (!!originalLang && l.code === originalLang) ||
                    (effectiveSource === "scrape" && !!scrapeLang && l.code === scrapeLang);
                  return (
                    <option key={l.code} value={l.code} disabled={same}>
                      {l.label}
                      {same ? t("translate.alreadyInLang") : ""}
                    </option>
                  );
                })}
              </select>
            </label>
            <label className="flex flex-1 flex-col gap-1.5 text-sm text-neutral-300">
              {t("translate.instructionsLabel")}
              <input
                value={instructions}
                onChange={(e) => setInstructions(e.target.value)}
                maxLength={MAX_INSTRUCTIONS}
                placeholder={t("translate.instructionsPlaceholder")}
                className={FIELD}
              />
            </label>
          </div>
        )}

        <div role="status" className="flex flex-col gap-1 text-sm text-neutral-300 empty:-mt-3">
          {notConfigured && <p className="text-warning-300">{t("reason.not_configured")}</p>}
          {isRunning && (
            <p className="break-words">
              {run?.status === "running" && run.model
                ? t("translate.captionModel", { model: run.model })
                : t("translate.captionDefault")}
            </p>
          )}
          {result && failed.length > 0 && (
            <p className="text-warning-300">
              {t("translate.resultWithFailed", {
                count: result.lines.length,
                failed: failed.length,
                elapsed: formatElapsed(Math.round(result.elapsed_ms / 1000)),
              })}{" "}
              {t(`reason.${failed[0].error}`)}
              {!!result.skipped_manual && ` ${t("translate.skippedManual", { count: result.skipped_manual })}`}
              {!!result.skipped_changed && ` ${t("translate.skippedChanged", { count: result.skipped_changed })}`}
            </p>
          )}
          {result && failed.length === 0 && followed && (
            <p>
              {t("translate.result", {
                count: result.lines.length,
                elapsed: formatElapsed(Math.round(result.elapsed_ms / 1000)),
              })}
              {!!result.skipped_manual && ` ${t("translate.skippedManual", { count: result.skipped_manual })}`}
              {!!result.skipped_changed && ` ${t("translate.skippedChanged", { count: result.skipped_changed })}`}
            </p>
          )}
          {interrupted && !isRunning && <p className="text-warning-300">{t("translate.interrupted")}</p>}
          {startFailed && (
            <p className="text-danger-300">
              {startError instanceof ApiError && startError.status === 429
                ? t("translate.busy")
                : errorMessage(startError, t)}
            </p>
          )}
          {isRunning && runQuery.isError && <p className="text-warning-300">{errorMessage(runQuery.error, t)}</p>}
          {clearMutation.isError && <p className="text-danger-300">{errorMessage(clearMutation.error, t)}</p>}
          {showSettings && blockedReason && <p>{t("translate.clearTitle", { reason: t(blockedReason) })}</p>}
        </div>

        {result && failed.length > 0 && !showSettings && (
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
            className={BTN_QUIET}
          >
            {t("translate.retryFailed", { count: failed.length })}
          </button>
        )}

        <div className="flex items-center justify-end gap-2">
          {showSettings ? (
            <>
              <button onClick={() => setSettingsOpen(false)} className={BTN_TEXT}>
                {t("translate.cancel")}
              </button>
              {blockedReason ? (
                <button
                  onClick={() => clearMutation.mutate()}
                  disabled={clearMutation.isPending || !hasTranslation}
                  className={`${BTN_QUIET} text-danger-300!`}
                >
                  {clearMutation.isPending && <Loader2 className="size-4 animate-spin" aria-hidden />}
                  {t("translate.clear")}
                </button>
              ) : (
                <button
                  onClick={translate}
                  disabled={notConfigured}
                  className={`${hasTranslation ? BTN_QUIET : BTN_PRIMARY} flex-1 sm:flex-none`}
                >
                  {t("translate.start")}
                </button>
              )}
            </>
          ) : (
            <>
              {review.total > 0 ? (
                <ReviewNavigator {...review} />
              ) : (
                allChecked && <p className="flex-1 text-sm text-neutral-200">{t("editor.reviewDone")}</p>
              )}
              <button
                onClick={() => setSettingsOpen(true)}
                disabled={isRunning}
                className={hasTranslation ? BTN_QUIET : BTN_PRIMARY}
              >
                {isRunning ? (
                  <>
                    <Loader2 className="size-4 animate-spin" aria-hidden />
                    <span className="tabular-nums">{formatElapsed(elapsed)}</span>
                    <span className="sr-only">{t("translate.captionDefault")}</span>
                  </>
                ) : (
                  t("translate.button")
                )}
              </button>
            </>
          )}
        </div>
      </div>
    </section>
  );
}
