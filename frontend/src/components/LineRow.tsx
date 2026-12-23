import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { motion } from "motion/react";
import { useTranslation } from "react-i18next";
import { AlertTriangle, Check, RotateCcw, Loader2 } from "lucide-react";
import type { Line } from "../api/types";
import { api } from "../api/client";
import { useEditorStore } from "../store/editorStore";
import { MethodBadge } from "./MethodBadge";
import { errorMessage } from "../utils/errorMessage";
// KISS 2026-08-26: ScrapeReference (prev/matched/next + AI chips) disabled,
// not deleted — see docs/decisions.md (ADR-008) for
// why. Translation is AI-first, so the amber needs_review border + the
// disclaimer banner in EditorPage.tsx are the review aid going forward.
// Uncomment this import + the two usages below to re-enable.
// import { ScrapeReference } from "./ScrapeReference";

interface Props {
  trackId: string;
  line: Line;
}

const AUTOSAVE_DEBOUNCE_MS = 800;

// True on browsers that support the `field-sizing: content` CSS property
// (Chrome/Edge 123+, so effectively all current Android/desktop Chrome —
// covers this app's actual users). When supported, the textarea's own
// autosizeClass below tells the browser to size the box to its content
// natively — no JS measurement, so no risk of a stale/short height from a
// measurement that ran before layout (webfont swap, animation, etc.)
// settled. Below, that's exactly the failure mode `resize()` was chasing:
// scrollHeight read at the wrong moment leaves the box a half-line short,
// clipped by `overflow-hidden` with no scrollbar to reveal it's cut off.
const SUPPORTS_FIELD_SIZING =
  typeof CSS !== "undefined" && CSS.supports?.("field-sizing", "content");

/**
 * Grows a textarea to fit its content instead of clipping it at a fixed
 * `rows={1}` height — see user report: "jangan sampai ada scroll di
 * input/textarea". On browsers without `field-sizing` support, falls back
 * to measuring `scrollHeight` on value change, window resize (rotation, or
 * the sm: breakpoint changing the row layout), and once the Inter webfont
 * swaps in.
 */
function useAutosizeTextarea(value: string) {
  const ref = useRef<HTMLTextAreaElement>(null);

  const resize = () => {
    if (SUPPORTS_FIELD_SIZING) return; // browser handles it natively
    const el = ref.current;
    if (!el) return;
    el.style.height = "auto";
    el.style.height = `${el.scrollHeight}px`;
  };

  useLayoutEffect(resize, [value]);

  useEffect(() => {
    if (SUPPORTS_FIELD_SIZING) return;
    window.addEventListener("resize", resize);
    document.fonts?.ready.then(resize);
    return () => window.removeEventListener("resize", resize);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  return ref;
}

// Applied to both autosizing textareas via Tailwind's arbitrary-property
// syntax (works regardless of whether a named `field-sizing-*` utility
// exists in this Tailwind version). This is the primary sizing mechanism on
// supporting browsers — native, no JS/timing involved; unsupported browsers
// just ignore the unknown property and fall back to the JS-measured inline
// height from useAutosizeTextarea above.
const AUTOSIZE_CLASS = "[field-sizing:content]";

/**
 * There are only 3 pieces of content per line: timestamp, lyric, translation.
 * "Lyric" is either the original Japanese text or its romanization — never
 * both at once — switched globally via the editor's showRomanized flag (see
 * store/editorStore.ts, flipped on by RomanizeButton). Editing while in
 * romanized mode writes to `romanized`, not `original`, so the source text
 * is never lost.
 */
export function LineRow({ trackId, line }: Props) {
  const { t } = useTranslation();
  const patchLine = useEditorStore((s) => s.patchLine);
  const showRomanized = useEditorStore((s) => s.showRomanized);
  const usingRomanized = showRomanized && !!line.romanized;

  const [lyric, setLyric] = useState(usingRomanized ? line.romanized : line.original);
  const [timestamp, setTimestamp] = useState(line.timestamp);
  const [translation, setTranslation] = useState(line.translation);
  const [error, setError] = useState<string | null>(null);
  const [justSaved, setJustSaved] = useState(false);
  useEffect(() => {
    if (!justSaved) return;
    const id = setTimeout(() => setJustSaved(false), 1500);
    return () => clearTimeout(id);
  }, [justSaved]);

  // Keep local text in sync when switching Asli/Romaji mode, or when the
  // store's line changes from elsewhere (e.g. after a batch Translate All,
  // Romanize, or scrape-align call).
  useEffect(() => {
    setLyric(usingRomanized ? line.romanized : line.original);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [usingRomanized, line.romanized, line.original]);
  // Pending autosave of the translation; null when nothing is being typed.
  const debounceRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  // Text still waiting to be saved wins over a translation arriving meanwhile.
  useEffect(() => {
    if (debounceRef.current === null) setTranslation(line.translation);
  }, [line.translation]);

  const updateMutation = useMutation({
    mutationFn: (body: {
      original?: string;
      romanized?: string;
      timestamp?: string;
      translation?: string;
      needs_review?: boolean;
    }) => api.updateLine(trackId, line.id, body),
    onSuccess: (updated) => {
      patchLine(line.id, updated);
      setError(null);
      setJustSaved(true);
    },
    onError: (err: Error) => setError(errorMessage(err, t)),
  });

  const revertMutation = useMutation({
    mutationFn: () => api.revertLine(trackId, line.id),
    onSuccess: (updated) => {
      patchLine(line.id, updated);
      setError(null);
    },
    onError: (err: Error) => setError(errorMessage(err, t)),
  });

  // KISS 2026-08-26: pickLyric/pickTranslation only existed as ScrapeReference's
  // onPick handlers (see import comment above) — commented out alongside it.
  // Click-to-apply handlers for ScrapeReference's chips — same "pick
  // scrape's suggestion or type your own" the textareas already support via
  // free typing, just applied immediately instead of waiting for blur/debounce
  // since a click is already an explicit, deliberate choice.
  // function pickLyric(text: string) {
  //   setLyric(text);
  //   const baseline = usingRomanized ? line.romanized : line.original;
  //   if (text !== baseline) {
  //     updateMutation.mutate(usingRomanized ? { romanized: text } : { original: text });
  //   }
  // }
  // function pickTranslation(text: string) {
  //   setTranslation(text);
  //   if (text !== line.translation) updateMutation.mutate({ translation: text });
  // }

  function saveLyricIfChanged() {
    const patch: { original?: string; romanized?: string; timestamp?: string } = {};
    const baseline = usingRomanized ? line.romanized : line.original;
    if (lyric !== baseline) {
      if (usingRomanized) patch.romanized = lyric;
      else patch.original = lyric;
    }
    if (timestamp !== line.timestamp) patch.timestamp = timestamp;
    if (Object.keys(patch).length > 0) updateMutation.mutate(patch);
  }

  // Debounced autosave for translation edits, so typing doesn't fire a
  // request per keystroke.
  function handleTranslationChange(value: string) {
    setTranslation(value);
    if (debounceRef.current) clearTimeout(debounceRef.current);
    debounceRef.current = setTimeout(() => {
      debounceRef.current = null;
      if (value !== line.translation) updateMutation.mutate({ translation: value });
    }, AUTOSAVE_DEBOUNCE_MS);
  }
  useEffect(() => () => { if (debounceRef.current) clearTimeout(debounceRef.current); }, []);

  const isSaving = updateMutation.isPending || revertMutation.isPending;

  const lyricRef = useAutosizeTextarea(lyric);
  const translationRef = useAutosizeTextarea(translation);

  return (
    <motion.div
      id={`line-${line.id}`}
      tabIndex={-1} // focus target for EditorPage's review navigator
      layout
      initial={{ opacity: 0, y: 6 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ duration: 0.2 }}
      className={`group relative flex flex-col gap-2 rounded-xl border p-3 backdrop-blur transition-colors outline-none focus:ring-2 focus:ring-warning-400/60 sm:flex-row sm:gap-3 ${
        line.needs_review
          ? "border-warning-500/40 bg-warning-500/[0.04]"
          : "border-neutral-800/70 bg-neutral-900/40 hover:border-neutral-700"
      }`}
    >
      <input
        value={timestamp}
        onChange={(e) => setTimestamp(e.target.value)}
        onBlur={saveLyricIfChanged}
        aria-label={t("line.timestampLabel")}
        className="tap h-fit w-[92px] shrink-0 pointer-coarse:w-30 self-start rounded-lg border border-transparent bg-neutral-800/60 px-2 py-2.5 text-center font-mono text-xs text-neutral-400 outline-none transition-colors hover:border-neutral-700 focus:border-primary-500/50 focus:text-neutral-200 focus:ring-2 focus:ring-primary-500/40"
      />

      <div className="flex min-w-0 flex-1 flex-col gap-1.5">
        <textarea
          ref={lyricRef}
          value={lyric}
          onChange={(e) => setLyric(e.target.value)}
          onBlur={saveLyricIfChanged}
          aria-label={t("line.lyricLabel")}
          rows={1}
          className={`tap w-full resize-none overflow-hidden rounded-lg bg-neutral-800/30 px-3 py-2.5 leading-snug text-neutral-100 outline-none transition-colors placeholder:text-neutral-500 hover:bg-neutral-800/50 focus:bg-neutral-800/70 focus:ring-2 focus:ring-primary-500/40 ${AUTOSIZE_CLASS}`}
        />

        {/* KISS 2026-08-26: disabled, see import comment above.
        {usingRomanized && line.scrape_context?.romanized && (
          <ScrapeReference context={line.scrape_context.romanized} current={lyric} onPick={pickLyric} />
        )}
        */}

        <div className="flex flex-col gap-1.5 sm:flex-row sm:items-center sm:gap-2">
          <textarea
            ref={translationRef}
            aria-label={t("line.translationLabel")}
            placeholder={t("line.translationPlaceholder")}
            value={translation}
            onChange={(e) => handleTranslationChange(e.target.value)}
            rows={1}
            className={`tap min-w-0 flex-1 resize-none overflow-hidden rounded-lg bg-neutral-800/40 px-3 py-2 leading-snug text-sm text-neutral-300 outline-none transition-colors placeholder:text-neutral-500 hover:bg-neutral-800/60 focus:bg-neutral-800/80 focus:ring-2 focus:ring-primary-500/40 ${AUTOSIZE_CLASS}`}
          />
          <div className="flex shrink-0 items-center gap-2 self-start sm:self-auto">
            {/* "scrape" badge dropped entirely — redundant with the amber
                row border (needs_review) plus EditorPage's one summary
                disclaimer; every other method still gets its badge. */}
            {line.method !== "scrape" && <MethodBadge method={line.method} />}
            {line.method === "manual" && (
              <button
                onClick={() => revertMutation.mutate()}
                disabled={revertMutation.isPending}
                title={t("line.revertTitle")}
                aria-label={t("line.revertTitle")}
                className="tap inline-flex shrink-0 items-center justify-center rounded-full p-1.5 text-neutral-500 transition-colors hover:bg-neutral-800 hover:text-primary-400"
              >
                <RotateCcw className="size-3.5" />
              </button>
            )}
          </div>
        </div>

        {/* KISS 2026-08-26: disabled, see import comment above.
        {(line.scrape_context?.translation || line.scrape_context?.ai) && (
          <ScrapeReference
            context={line.scrape_context.translation ?? {}}
            aiText={line.scrape_context.ai}
            current={translation}
            onPick={pickTranslation}
          />
        )}
        */}

        {line.needs_review && (
          <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs">
            <span className="inline-flex items-center gap-1.5 font-medium text-warning-300">
              <AlertTriangle className="size-3.5" />
              {t("line.needsReview")}
            </span>
            <button
              onClick={() => updateMutation.mutate({ needs_review: false })}
              disabled={isSaving}
              className="tap inline-flex items-center gap-1.5 rounded-md px-2 py-1 font-medium text-neutral-300 transition-colors hover:bg-neutral-800 hover:text-white disabled:cursor-not-allowed disabled:opacity-50"
            >
              <Check className="size-3.5" />
              {t("line.markChecked")}
            </button>
          </div>
        )}

        {error && (
          <span role="alert" className="px-1 text-xs text-danger-400">
            {error}
          </span>
        )}
      </div>

      <span role="status" className="absolute top-3 right-3">
        {isSaving ? (
          <Loader2 className="size-3.5 animate-spin text-neutral-500" />
        ) : (
          justSaved && <Check className="size-3.5 text-success-400" />
        )}
        <span className="sr-only">{justSaved ? t("line.saved") : ""}</span>
      </span>
    </motion.div>
  );
}
