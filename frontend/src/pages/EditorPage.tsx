import { useEffect, useLayoutEffect, useState } from "react";
import { useMutation, useQuery } from "@tanstack/react-query";
import { useNavigate, useParams } from "react-router-dom";
import { motion, useReducedMotion } from "motion/react";
import { useTranslation } from "react-i18next";
import { AlertTriangle, ArrowLeft, Eraser, Loader2, RotateCcw } from "lucide-react";
// Sparkles dropped from the import above — it was only used by the
// "Bandingkan dengan AI" button, commented out below (KISS 2026-08-26).
import { api, ApiError } from "../api/client";
import { useEditorStore } from "../store/editorStore";
import { LineRow } from "../components/LineRow";
import { CopyDownloadBar } from "../components/CopyDownloadBar";
import { TranslatePanel } from "../components/TranslatePanel";
import { RomanizeButton } from "../components/RomanizeButton";
import { ScrapePanel } from "../components/ScrapePanel";
import { ReviewNavigator } from "../components/ReviewNavigator";
import { TranslationHistory } from "../components/TranslationHistory";
import { errorMessage } from "../utils/errorMessage";
import { addRecentTrack, removeRecentTrack } from "../utils/recentTracks";

export function EditorPage() {
  const { t } = useTranslation();
  const { trackId } = useParams<{ trackId: string }>();
  const navigate = useNavigate();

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

  // Coming from SearchPage scrolled partway down its results list (e.g. a
  // song near the bottom), the browser keeps that same scrollY on this new
  // route — nothing about an SPA navigation resets it. Left alone, the
  // editor renders "pre-scrolled": whatever ends up at that Y offset (often
  // mid-lyrics) is what's visible on load, looking like a scroll that never
  // actually happened. Force it back to the top on every fresh mount (App.tsx
  // keys this page's wrapper on the trackId-bearing pathname, so this only
  // runs when we've genuinely landed on a new track, not on every re-render).
  useLayoutEffect(() => {
    window.scrollTo(0, 0);
  }, []);

  // Remounting ScrapePanel via a key wipes its internal useState/useMutation
  // state (search results, resolved URL, raw text, alignment status) without
  // touching any already-applied line data — same effect a browser refresh
  // has on that panel today, just without losing the rest of the editor.
  const [scrapeResetKey, setScrapeResetKey] = useState(0);
  const [reviewPos, setReviewPos] = useState(-1);
  const reduceMotion = useReducedMotion();

  const resetTrackMutation = useMutation({
    mutationFn: () => api.resetTrack(trackId!),
    onSuccess: (resp) => {
      for (const line of resp.lines) patchLine(line.id, line);
    },
  });

  // KISS 2026-08-26: disabled, not deleted — see
  // docs/decisions.md (ADR-008) for
  // why. Its backend route is also commented out (router.go). Uncomment
  // this block + the button/status JSX further down (and the route) to
  // re-enable.
  // On-demand MT reference for every needs_review line (see
  // ScrapeReference.tsx's "AI" chip) — a same-language sanity check for a
  // reviewer who can't read the original lyric's language, so a wrong
  // scrape-alignment guess that isn't an exact duplicate is still visible.
  // Deliberately a separate opt-in action rather than something align runs
  // automatically: it costs real MT calls/time, only worth spending once
  // the reviewer actually wants to double-check something.
  // lineIds lets a retry target only the ones that failed last time (see the
  // "coba lagi" button below) instead of re-requesting the whole track —
  // failures are usually Gemini's free-tier rate limit under a big batch
  // (see internal/gemini's exponentialBackoff and
  // ai_reference_handler.go's aiReferenceConcurrency), which a narrower,
  // later retry clears more reliably than hammering everything again at
  // once would.
  // const aiReferenceMutation = useMutation({
  //   mutationFn: (lineIds?: number[]) => {
  //     const needsReview = track!.lines.filter((l) => l.needs_review);
  //     const targetLang = needsReview.find((l) => l.translation_lang)?.translation_lang || "en";
  //     return api.aiReference(track!.id, {
  //       target_lang: targetLang,
  //       line_ids: lineIds ?? needsReview.map((l) => l.id),
  //     });
  //   },
  //   onSuccess: (resp) => {
  //     for (const line of resp.lines) patchLine(line.id, line);
  //   },
  // });

  // Jump to the previous/next needs-review line. Checking a line removes it
  // from the list, so the same index then points at the following one.
  function stepReview(step: 1 | -1) {
    const ids = track?.lines.filter((l) => l.needs_review).map((l) => l.id) ?? [];
    if (ids.length === 0) return;
    const current = Math.min(reviewPos, ids.length - 1);
    const next =
      reviewPos < 0 ? (step > 0 ? 0 : ids.length - 1) : (current + step + ids.length) % ids.length;
    setReviewPos(next);
    const row = document.getElementById(`line-${ids[next]}`);
    row?.scrollIntoView({ block: "center", behavior: reduceMotion ? "auto" : "smooth" });
    row?.focus({ preventScroll: true });
  }

  function handleResetAllLines() {
    if (window.confirm(t("editor.resetAllConfirm"))) {
      resetTrackMutation.mutate();
    }
  }

  if (isLoading) {
    return (
      <div className="flex min-h-svh items-center justify-center text-neutral-500">
        <Loader2 className="size-6 animate-spin" />
      </div>
    );
  }
  if (error) {
    return (
      <div className="flex min-h-svh items-center justify-center text-danger-400">
        {errorMessage(error, t)}
      </div>
    );
  }
  if (!track) return null;

  const needsReviewCount = track.lines.filter((l) => l.needs_review).length;

  return (
    <div className="mx-auto min-h-svh max-w-3xl px-4 pt-8 pb-20">
      <button
        onClick={() => navigate("/")}
        className="mb-4 inline-flex items-center gap-1.5 text-sm text-neutral-500 transition-colors hover:text-neutral-300"
      >
        <ArrowLeft className="size-4" />
        {t("editor.back")}
      </button>

      <motion.h1
        initial={{ opacity: 0, y: -6 }}
        animate={{ opacity: 1, y: 0 }}
        className="text-2xl font-bold text-neutral-100 sm:text-3xl"
      >
        {track.title}
        {track.artist && <span className="text-neutral-500"> — {track.artist}</span>}
      </motion.h1>

      {/* Sticky from sm up only: on a phone the wrapped toolbar would cover
          a third of the screen. There only the review navigator below sticks. */}
      <div className="-mx-4 mt-5 flex flex-wrap items-center gap-3 border-b sm:sticky sm:top-0 sm:z-10 border-neutral-800/70 bg-neutral-950/85 px-4 py-3 backdrop-blur-md">
        <CopyDownloadBar track={track} />
        {/* Hidden below sm: in a wrapped flex row this 1px divider ends up
            stranded alone at the row break, rendering as a stray floating
            bar — the gap gives enough visual separation on narrow screens. */}
        <div className="hidden h-6 w-px bg-neutral-800 sm:block" />
        {track.language === "ja" && <RomanizeButton trackId={track.id} />}
        <TranslatePanel trackId={track.id} />
        <ReviewNavigator
          total={needsReviewCount}
          position={reviewPos}
          onStep={stepReview}
          className="ml-auto hidden sm:flex"
        />
      </div>
      <ReviewNavigator
        total={needsReviewCount}
        position={reviewPos}
        onStep={stepReview}
        className="sticky top-0 z-10 -mx-4 flex border-b border-neutral-800/70 bg-neutral-950/90 px-4 py-1 backdrop-blur-md sm:hidden"
      />

      {/* Reset controls: intentionally separate from the sticky toolbar above
          (which stays pinned while scrolling the lines below) — these are
          occasional/destructive actions, not something that needs to follow
          you down the page. */}
      <div className="mt-3 flex flex-wrap items-center gap-2">
        <button
          onClick={handleResetAllLines}
          disabled={resetTrackMutation.isPending}
          title={t("editor.resetAllTitle")}
          className="tap inline-flex items-center gap-1.5 rounded-lg px-2 py-1 text-xs text-danger-400/80 transition-colors hover:bg-danger-950/30 hover:text-danger-300 disabled:cursor-not-allowed disabled:opacity-50"
        >
          {resetTrackMutation.isPending ? (
            <Loader2 className="size-3.5 animate-spin" />
          ) : (
            <RotateCcw className="size-3.5" />
          )}
          {t("editor.resetAll")}
        </button>
        {resetTrackMutation.isError && (
          <span className="text-xs text-danger-400">{errorMessage(resetTrackMutation.error, t)}</span>
        )}
      </div>

      <TranslationHistory trackId={track.id} />

      {/* One summary disclaimer instead of repeating "· perlu dicek" on every
          single scrape-sourced badge below (was pure noise on a page full of
          scraped lines) — rows that need review still get an amber border,
          see LineRow.tsx.
          KISS 2026-08-26: copy strengthened from a soft "perlu dicek" into
          an explicit warning, since scrape+align has genuinely produced
          silently-misaligned lines before (see
          docs/decisions.md, ADR-006 — ~30/61
          lines wrong in one real song, most not obviously wrong per-line).
          The "Bandingkan dengan AI" button that used to sit here is disabled
          (see aiReferenceMutation above) now that translation is
          AI-first, making scrape a rarer, opt-in
          last resort rather than the primary path this banner needs to
          actively help recover from. */}
      {needsReviewCount > 0 && (
        <div className="mt-3 flex flex-col gap-2 rounded-lg border border-warning-500/30 bg-warning-500/[0.06] px-3 py-2 text-xs text-warning-300">
          <div className="flex items-start gap-2">
            <AlertTriangle className="mt-0.5 size-3.5 shrink-0" />
            <div className="flex flex-col gap-1">
              <p>
                <span className="font-medium">
                  {t("editor.reviewSummary", { count: needsReviewCount })}.
                </span>{" "}
                {t("editor.reviewHint")}
              </p>
              <details className="text-warning-300/80">
                <summary className="w-fit cursor-pointer underline decoration-dotted underline-offset-2">
                  {t("editor.reviewWhy")}
                </summary>
                <p className="mt-1 max-w-prose">{t("editor.reviewExplain")}</p>
              </details>
            </div>
          </div>
          {/* KISS 2026-08-26: "Bandingkan dengan AI" disabled, not deleted —
              see aiReferenceMutation comment above and
              backend/internal/httpapi/router.go (route also commented out).
          <div className="flex flex-wrap items-center gap-2 pl-[22px]">
            <button
              onClick={() => aiReferenceMutation.mutate(undefined)}
              disabled={aiReferenceMutation.isPending}
              title="Minta terjemahan mesin per-baris sebagai pembanding — berguna kalau kamu gak bisa baca lirik aslinya, karena hasil ini selalu di posisi yang benar (bukan tebakan alignment). Diproses satu-satu biar gak kena rate limit provider AI-nya."
              className="inline-flex items-center gap-1.5 rounded-lg border border-info-500/30 bg-info-500/[0.08] px-2.5 py-1.5 font-medium text-info-300 transition-colors hover:bg-info-500/[0.16] hover:text-info-200 disabled:cursor-not-allowed disabled:opacity-50"
            >
              {aiReferenceMutation.isPending ? (
                <Loader2 className="size-3.5 animate-spin" />
              ) : (
                <Sparkles className="size-3.5" />
              )}
              {aiReferenceMutation.isPending ? "Memproses…" : "Bandingkan dengan AI"}
            </button>
            {aiReferenceMutation.isSuccess && (
              <span className="text-neutral-500">
                Referensi AI siap untuk {aiReferenceMutation.data.lines.length} baris — cek chip biru
                "AI" di bawah tiap terjemahan.
              </span>
            )}
            {aiReferenceMutation.isError && (
              <span className="text-danger-400">{(aiReferenceMutation.error as Error).message}</span>
            )}
          </div>
          {(aiReferenceMutation.data?.failed?.length ?? 0) > 0 && (
            <div className="flex flex-wrap items-center gap-2 pl-[22px] text-warning-400">
              <span>
                {aiReferenceMutation.data!.failed!.length} baris gagal diminta — provider AI-nya lagi
                membatasi permintaan (rate limit/kuota). Kalau langsung dicoba lagi masih gagal juga,
                kemungkinan kuotanya baru reset nanti/besok, bukan cuma butuh nunggu beberapa detik.
              </span>
              <button
                onClick={() => aiReferenceMutation.mutate(aiReferenceMutation.data!.failed!.map((f) => f.line_id))}
                disabled={aiReferenceMutation.isPending}
                className="underline decoration-dotted underline-offset-2 hover:text-warning-300 disabled:cursor-not-allowed disabled:opacity-50"
              >
                coba lagi baris yang gagal
              </button>
            </div>
          )}
          */}
        </div>
      )}

      <div className="mt-5 flex flex-col gap-2">
        {track.lines.map((line) => (
          <LineRow key={line.id} trackId={track.id} line={line} />
        ))}
      </div>

      {/* Below the lines on purpose: importing a published translation is the
          last resort, see docs/decisions.md (ADR-008). */}
      <div className="mt-8">
        <ScrapePanel key={scrapeResetKey} trackId={track.id} />
        <button
          onClick={() => setScrapeResetKey((k) => k + 1)}
          title={t("editor.resetScrapeTitle")}
          className="tap mt-2 inline-flex items-center gap-1.5 rounded-lg px-2 py-1 text-xs text-neutral-500 transition-colors hover:bg-neutral-900/60 hover:text-neutral-300"
        >
          <Eraser className="size-3.5" />
          {t("editor.resetScrape")}
        </button>
      </div>
    </div>
  );
}
