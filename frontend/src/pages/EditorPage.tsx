import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { useMutation, useQuery } from "@tanstack/react-query";
import { useNavigate, useParams } from "react-router-dom";
import { useReducedMotion } from "motion/react";
import { useTranslation } from "react-i18next";
import { ArrowLeft, Loader2, RotateCcw } from "lucide-react";
import { api, ApiError } from "../api/client";
import type { Line } from "../api/types";
import { useEditorStore } from "../store/editorStore";
import { AiLimits } from "../components/AiLimits";
import { ExportActions } from "../components/ExportActions";
import { LanguageSwitcher } from "../components/LanguageSwitcher";
import { LineRow } from "../components/LineRow";
import { AiRomanize, RomajiToggle, RomanizeAgain } from "../components/Romanize";
import { RevisePanel } from "../components/RevisePanel";
import { ScrapePanel } from "../components/ScrapePanel";
import { TranslatePanel } from "../components/TranslatePanel";
import { TranslationHistory } from "../components/TranslationHistory";
import { errorMessage } from "../utils/errorMessage";
import { isDoubtful } from "../utils/review";
import { addRecentTrack, removeRecentTrack } from "../utils/recentTracks";
import { BTN_QUIET, BTN_TEXT } from "../utils/ui";

const PAGE = "mx-auto min-h-svh max-w-2xl px-6 lg:max-w-5xl";

/** Splits the song into verses at its empty lines, which stay in as the start of the next one. */
function toVerses(lines: Line[]): Line[][] {
  const verses: Line[][] = [];
  let afterLyric = true;
  for (const line of lines) {
    const empty = !line.original.trim();
    if (verses.length === 0 || (empty && afterLyric)) verses.push([]);
    verses[verses.length - 1].push(line);
    afterLyric = !empty;
  }
  return verses;
}

export function EditorPage() {
  const { t } = useTranslation();
  const { trackId } = useParams<{ trackId: string }>();
  const navigate = useNavigate();
  const reduceMotion = useReducedMotion();

  const { data: fetchedTrack, isLoading, error } = useQuery({
    queryKey: ["track", trackId],
    queryFn: () => api.getTrack(trackId!),
    enabled: !!trackId,
  });

  const track = useEditorStore((s) => s.track);
  const setTrack = useEditorStore((s) => s.setTrack);
  const patchLine = useEditorStore((s) => s.patchLine);

  useEffect(() => {
    if (fetchedTrack) setTrack(fetchedTrack);
    return () => setTrack(null);
  }, [fetchedTrack, setTrack]);

  useEffect(() => {
    if (fetchedTrack) addRecentTrack(fetchedTrack);
    else if (trackId && error instanceof ApiError && error.status === 404) removeRecentTrack(trackId);
  }, [fetchedTrack, error, trackId]);

  // An SPA navigation keeps the scroll position of the previous page.
  useLayoutEffect(() => {
    window.scrollTo(0, 0);
  }, []);

  const [openId, setOpenId] = useState<number | null>(null);
  // What to do once the change of openId has rendered.
  const pending = useRef<{ id: number; top: number | null }>(null);

  /** Opens or closes a line without moving the text the user just tapped. */
  function toggleLine(id: number, open: boolean) {
    const top = document.getElementById(`line-${id}`)?.getBoundingClientRect().top ?? null;
    pending.current = { id, top };
    setOpenId(open ? id : null);
  }

  useLayoutEffect(() => {
    const change = pending.current;
    pending.current = null;
    const row = change && document.getElementById(`line-${change.id}`);
    if (!row) return;
    if (change.top !== null) {
      window.scrollBy(0, row.getBoundingClientRect().top - change.top);
      row.scrollIntoView({ block: "nearest" });
      row.focus({ preventScroll: true });
    } else {
      showLine(row);
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [openId]);

  function showLine(row: HTMLElement) {
    row.scrollIntoView({ block: "center", behavior: reduceMotion ? "auto" : "smooth" });
    row.focus({ preventScroll: true });
  }

  const resetTrackMutation = useMutation({
    mutationFn: () => api.resetTrack(trackId!),
    onSuccess: (resp) => {
      for (const line of resp.lines) patchLine(line.id, line);
    },
  });

  // Disabled, not deleted: an AI reference for every unchecked line, see
  // docs/decisions.md (ADR-008). Also restore the button in the tools below and
  // the route in router.go.
  // const aiReferenceMutation = useMutation({
  //   mutationFn: (lineIds?: number[]) => {
  //     const needsReview = track!.lines.filter((l) => l.needs_review);
  //     return api.aiReference(track!.id, {
  //       target_lang: needsReview.find((l) => l.translation_lang)?.translation_lang || "en",
  //       line_ids: lineIds ?? needsReview.map((l) => l.id),
  //     });
  //   },
  //   onSuccess: (resp) => {
  //     for (const line of resp.lines) patchLine(line.id, line);
  //   },
  // });

  const back = (
    <button onClick={() => navigate("/")} className={`${BTN_TEXT} -ml-3 px-3!`}>
      <ArrowLeft className="size-5" aria-hidden />
      <span className="max-sm:sr-only">{t("editor.back")}</span>
    </button>
  );

  if (isLoading) {
    return (
      <div>
        <div className={PAGE} aria-busy="true">
          <div className="py-3">{back}</div>
          <div className="animate-pulse pt-4 motion-reduce:animate-none">
            <div className="h-9 w-3/5 rounded-lg bg-neutral-800" />
            <div className="mt-3 mb-10 h-4 w-2/5 rounded bg-neutral-800" />
            {[70, 85, 60, 78, 66].map((width) => (
              <div key={width} className="mb-6">
                <div className="h-6 rounded bg-neutral-800" style={{ width: `${width}%` }} />
                <div className="mt-2 h-4 rounded bg-neutral-800/70" style={{ width: `${width - 12}%` }} />
              </div>
            ))}
          </div>
        </div>
      </div>
    );
  }
  if (error) {
    return (
      <div>
        <div className={PAGE}>
          <div className="py-3">{back}</div>
          <p role="alert" className="pt-10 text-lg text-neutral-100">
            {errorMessage(error, t)}
          </p>
        </div>
      </div>
    );
  }
  if (!track) return null;

  const { lines } = track;
  const unchecked = lines.filter((l) => l.needs_review);
  const doubtful = unchecked.filter(isDoubtful);
  // The order of review: what the AI doubts, then the rest.
  const queue = [...doubtful, ...unchecked.filter((l) => !isDoubtful(l))];
  const hasTranslation = lines.some((l) => l.translation);

  function reviewLine(id: number) {
    if (id === openId) {
      showLine(document.getElementById(`line-${id}`)!); // the only one left
    } else {
      pending.current = { id, top: null };
      setOpenId(id);
    }
  }

  /**
   * Opens the next or previous unchecked line. With doubtful lines it follows
   * the queue; without, it counts from the open line.
   */
  function stepReview(step: 1 | -1) {
    if (doubtful.length > 0) {
      const at = queue.findIndex((l) => l.id === openId);
      const from = at < 0 && step < 0 ? 0 : at;
      reviewLine(queue[(from + step + queue.length) % queue.length].id);
      return;
    }
    const from = lines.findIndex((l) => l.id === openId);
    const start = from < 0 && step < 0 ? 0 : from;
    for (let i = 1; i <= lines.length; i++) {
      const line = lines[(start + step * i + lines.length * 2) % lines.length];
      if (!line.needs_review) continue;
      reviewLine(line.id);
      return;
    }
  }

  return (
    <div>
      <div className={PAGE}>
        {/* Pinned: getting the file out is what people come for. */}
        <header className="sticky top-0 z-20 -mx-6 flex items-center justify-between gap-2 bg-neutral-900 px-6 py-3">
          {back}
          <ExportActions track={track} emphasized={hasTranslation} />
        </header>

        <h1
          lang={track.language || undefined}
          className="pt-4 text-[2.125rem] leading-[1.15] font-bold tracking-tight text-balance break-words text-neutral-100 lg:pt-10 lg:text-5xl">
          {track.title}
        </h1>
        <div className="between-bars mt-1 mb-6 flex flex-wrap items-center gap-x-4 lg:mb-12">
          <p className="py-2 text-[0.9375rem] text-neutral-300">
            {[track.artist, t("editor.lineCount", { count: lines.length })].filter(Boolean).join(", ")}
          </p>
          {track.language === "ja" && <RomajiToggle trackId={track.id} />}
        </div>

        <div className="between-bars flex flex-col gap-8 [overflow-anchor:none]">
          {toVerses(lines).map((verse) => (
            <div key={verse[0].id} className="flex flex-col gap-1">
              {verse.map((line) => (
                <LineRow
                  key={line.id}
                  trackId={track.id}
                  line={line}
                  language={track.language}
                  open={openId === line.id}
                  showMissing={hasTranslation}
                  onOpen={() => toggleLine(line.id, true)}
                  onClose={() => toggleLine(line.id, false)}
                />
              ))}
            </div>
          ))}
        </div>

        <section aria-labelledby="tools-title" className="between-bars mt-20 border-t border-neutral-700 pt-8 pb-10">
          <h2 id="tools-title" className="text-lg font-semibold text-neutral-100">
            {t("editor.tools")}
          </h2>
          {unchecked.length > 0 && (
            <p className="mt-2 max-w-prose text-sm text-neutral-300">{t("editor.reviewExplain")}</p>
          )}
          <div className="mt-2 divide-y divide-neutral-800">
            {hasTranslation && <RevisePanel trackId={track.id} />}
            <TranslationHistory trackId={track.id} />
            <AiLimits />
            {track.language === "ja" && <RomanizeAgain trackId={track.id} />}
            {track.language === "ja" && <AiRomanize trackId={track.id} />}
            {/* Disabled, see aiReferenceMutation above.
            <div className="flex flex-wrap items-center gap-x-4 gap-y-2 py-4">
              <button
                onClick={() => aiReferenceMutation.mutate(undefined)}
                disabled={aiReferenceMutation.isPending || unchecked.length === 0}
                className={BTN_QUIET}
              >
                Bandingkan dengan AI
              </button>
              {aiReferenceMutation.isError && (
                <p role="alert" className="text-sm text-danger-300">{errorMessage(aiReferenceMutation.error, t)}</p>
              )}
              {!!aiReferenceMutation.data?.failed?.length && (
                <button
                  onClick={() => aiReferenceMutation.mutate(aiReferenceMutation.data!.failed!.map((f) => f.line_id))}
                  className={BTN_TEXT}
                >
                  Coba lagi {aiReferenceMutation.data.failed.length} baris yang gagal
                </button>
              )}
            </div>
            */}
            {/* The last resort, see docs/decisions.md (ADR-008). */}
            <ScrapePanel trackId={track.id} />
            <div className="flex flex-wrap items-center gap-x-4 gap-y-2 py-4">
              <button
                onClick={() => {
                  if (window.confirm(t("editor.resetAllConfirm"))) resetTrackMutation.mutate();
                }}
                disabled={resetTrackMutation.isPending}
                className={`${BTN_QUIET} text-danger-300!`}
              >
                {resetTrackMutation.isPending ? (
                  <Loader2 className="size-4 animate-spin" aria-hidden />
                ) : (
                  <RotateCcw className="size-4" aria-hidden />
                )}
                {t("editor.resetAll")}
              </button>
              <p className="text-sm text-neutral-300">
                {resetTrackMutation.isError ? (
                  <span role="alert" className="text-danger-300">
                    {errorMessage(resetTrackMutation.error, t)}
                  </span>
                ) : (
                  t("editor.resetAllTitle")
                )}
              </p>
            </div>
            <div className="py-4">
              <LanguageSwitcher />
            </div>
          </div>
        </section>
      </div>

      <TranslatePanel
        trackId={track.id}
        hasTranslation={hasTranslation}
        review={{
          total: unchecked.length,
          position: queue.findIndex((l) => l.id === openId) + 1,
          doubtful: doubtful.length,
          onStep: stepReview,
        }}
      />
    </div>
  );
}
