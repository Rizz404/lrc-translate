import { useEffect, useLayoutEffect, useRef, useState } from "react";
import type { KeyboardEvent } from "react";
import { useMutation } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { AlertTriangle, Check, Loader2, Music, X } from "lucide-react";
import type { Line, UpdateLineRequest } from "../api/types";
import { api } from "../api/client";
import { useEditorStore, type LineDraft } from "../store/editorStore";
import { errorMessage } from "../utils/errorMessage";
import { isDoubtful } from "../utils/review";
import { BTN_TEXT, UNCHECKED } from "../utils/ui";
// Disabled, not deleted: the scraped-neighbor and AI reference chips, see
// docs/decisions.md (ADR-008). Uncomment this import and the two blocks below.
// import { ScrapeReference } from "./ScrapeReference";

interface Props {
  trackId: string;
  line: Line;
  /** Language of the original lyric, for font selection and screen readers. */
  language: string;
  open: boolean;
  /** Other lines have a translation, so a missing one is worth pointing out. */
  showMissing: boolean;
  onOpen: () => void;
  onClose: () => void;
}

const AUTOSAVE_DEBOUNCE_MS = 800;

// Browsers with `field-sizing: content` size the textarea natively. The others
// fall back to measuring scrollHeight.
const SUPPORTS_FIELD_SIZING =
  typeof CSS !== "undefined" && CSS.supports?.("field-sizing", "content");

function useAutosizeTextarea(value: string, open: boolean) {
  const ref = useRef<HTMLTextAreaElement>(null);

  const resize = () => {
    const el = ref.current;
    if (SUPPORTS_FIELD_SIZING || !el) return;
    el.style.height = "auto";
    el.style.height = `${el.scrollHeight}px`;
  };

  useLayoutEffect(resize, [value, open]);

  useEffect(() => {
    if (SUPPORTS_FIELD_SIZING || !open) return;
    window.addEventListener("resize", resize);
    document.fonts?.ready.then(resize);
    return () => window.removeEventListener("resize", resize);
  }, [open]);

  return ref;
}

// Closed and open lines share these, so opening a line does not move its text.
const LYRIC = "block text-[1.375rem] leading-[1.45] font-medium text-neutral-100";
const TRANSLATION = "block text-base leading-normal text-secondary-300";
const COLUMNS = "lg:grid lg:grid-cols-2 lg:gap-x-12";
const TIME = "font-mono text-sm leading-5 text-neutral-400";
const EDITABLE =
  "w-full resize-none overflow-hidden rounded-md bg-transparent p-0 outline-none [field-sizing:content] focus:ring-2 focus:ring-primary-400 focus:ring-offset-4 focus:ring-offset-neutral-800";

/**
 * One lyric line. Closed, it is plain text; open, the same text becomes
 * editable in place and its actions appear. "Lyric" is either the original or
 * its romanization, following the editor's showRomanized flag; editing the
 * romanization never touches the original.
 */
export function LineRow({ trackId, line, language, open, showMissing, onOpen, onClose }: Props) {
  const { t } = useTranslation();
  const patchLine = useEditorStore((s) => s.patchLine);
  const setDraft = useEditorStore((s) => s.setDraft);
  const showRomanized = useEditorStore((s) => s.showRomanized);
  const usingRomanized = showRomanized && !!line.romanized;
  const savedLyric = usingRomanized ? line.romanized : line.original;

  const [lyric, setLyric] = useState(savedLyric);
  const [timestamp, setTimestamp] = useState(line.timestamp);
  const [translation, setTranslation] = useState(line.translation);
  const [error, setError] = useState<string | null>(null);
  // Kept apart: a refused timestamp must not be cleared by another save.
  const [timeError, setTimeError] = useState<string | null>(null);
  const [justSaved, setJustSaved] = useState(false);
  useEffect(() => {
    if (!justSaved) return;
    const id = setTimeout(() => setJustSaved(false), 1500);
    return () => clearTimeout(id);
  }, [justSaved]);

  // Follow the store when the mode switches or a batch action changes the line.
  useEffect(() => setLyric(savedLyric), [savedLyric]);
  // Pending autosave of the translation; null when nothing is being typed.
  const debounceRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  // Text still waiting to be saved wins over a translation arriving meanwhile.
  useEffect(() => {
    if (debounceRef.current === null) setTranslation(line.translation);
  }, [line.translation]);

  /** What is on screen but not saved yet. */
  function unsaved(): LineDraft {
    const draft: LineDraft = {};
    if (lyric !== savedLyric) draft[usingRomanized ? "romanized" : "original"] = lyric;
    if (timestamp !== line.timestamp) draft.timestamp = timestamp;
    if (translation !== line.translation) draft.translation = translation;
    return draft;
  }
  useEffect(() => {
    setDraft(line.id, unsaved());
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [lyric, savedLyric, usingRomanized, timestamp, line.timestamp, translation, line.translation]);

  const updateMutation = useMutation({
    mutationFn: (body: UpdateLineRequest) => api.updateLine(trackId, line.id, body),
    onSuccess: ({ timestamp: _, time_ms: __, ...updated }) => {
      patchLine(line.id, updated);
      setError(null);
      setJustSaved(true);
    },
    onError: (err: Error) => setError(errorMessage(err, t)),
  });

  // On its own request, so a timestamp the server refuses does not stop the
  // lyric and translation from being saved.
  const timeMutation = useMutation({
    mutationFn: (typed: string) => api.updateLine(trackId, line.id, { timestamp: typed }),
    onSuccess: (updated, typed) => {
      patchLine(line.id, { timestamp: updated.timestamp, time_ms: updated.time_ms });
      // The server's spelling, unless the field was changed again meanwhile.
      setTimestamp((now) => (now === typed ? updated.timestamp : now));
      setTimeError(null);
      setJustSaved(true);
    },
    onError: (err: Error) => setTimeError(errorMessage(err, t)),
  });

  const revertMutation = useMutation({
    mutationFn: () => api.revertLine(trackId, line.id),
    onSuccess: (updated) => {
      patchLine(line.id, updated);
      setError(null);
    },
    onError: (err: Error) => setError(errorMessage(err, t)),
  });

  /** Sends whatever differs from the saved line, also after a save that failed. */
  function save(extra: UpdateLineRequest = {}) {
    const { timestamp: typed, ...patch }: UpdateLineRequest = { ...unsaved(), ...extra };
    if (debounceRef.current !== null) clearTimeout(debounceRef.current);
    debounceRef.current = null;
    if (typed !== undefined) timeMutation.mutate(typed);
    if (Object.keys(patch).length > 0) updateMutation.mutate(patch);
  }
  const saveRef = useRef(save);
  useEffect(() => {
    saveRef.current = save;
  });
  // Leaving the page keeps an edit that is still waiting for its autosave.
  useEffect(() => () => saveRef.current(), []);

  function handleTranslationChange(value: string) {
    setTranslation(value);
    if (debounceRef.current) clearTimeout(debounceRef.current);
    debounceRef.current = setTimeout(() => saveRef.current(), AUTOSAVE_DEBOUNCE_MS);
  }

  // Disabled, see the ScrapeReference import above.
  // function pickLyric(text: string) {
  //   setLyric(text);
  //   if (text !== savedLyric) updateMutation.mutate({ [usingRomanized ? "romanized" : "original"]: text });
  // }
  // function pickTranslation(text: string) {
  //   setTranslation(text);
  //   if (text !== line.translation) updateMutation.mutate({ translation: text });
  // }

  function close() {
    save();
    onClose();
  }

  const isSaving = updateMutation.isPending || timeMutation.isPending || revertMutation.isPending;
  // Gone again once the field is back to the saved time.
  const shownError = error ?? (timestamp !== line.timestamp ? timeError : null);
  const lyricRef = useAutosizeTextarea(lyric, open);
  const translationRef = useAutosizeTextarea(translation, open);
  const lyricLang = usingRomanized ? `${language || "ja"}-Latn` : language || undefined;
  const id = `line-${line.id}`;
  // For buttons that disappear once they worked, which would drop the focus.
  const focusLine = () => document.getElementById(id)?.focus({ preventScroll: true });

  const doubtful = isDoubtful(line);
  const doubtMark = doubtful && (
    <span className="ml-2 inline-flex items-center gap-1 align-top font-sans text-warning-300">
      <AlertTriangle className="size-3.5 shrink-0" aria-hidden />
      {t("line.doubtful")}
    </span>
  );

  if (!open) {
    const isGap = !lyric.trim() && !translation.trim();
    return (
      <button
        id={id}
        onClick={onOpen}
        className={`-mx-3.5 w-[calc(100%+1.75rem)] rounded-2xl px-3.5 text-left transition-colors hover:bg-neutral-800/50 ${
          isGap ? "flex min-h-11 items-start gap-2 py-2 text-neutral-400" : `block py-2 ${COLUMNS}`
        }`}
      >
        {isGap ? (
          <>
            <span className={TIME} aria-hidden>
              {line.timestamp}
            </span>
            <Music className="mt-0.5 size-4" aria-hidden />
            <span className="sr-only">{t("line.gap", { time: line.timestamp })}</span>
          </>
        ) : (
          <>
            <span className={`block lg:col-span-2 ${TIME}`}>
              {line.timestamp}
              {doubtMark}
            </span>
            <span lang={lyricLang} className={`${LYRIC} break-words`}>
              {lyric}
            </span>
            <span className="block min-w-0 lg:pt-1">
              {translation ? (
                <span className={`${TRANSLATION} break-words ${line.needs_review ? UNCHECKED : ""}`}>
                  {translation}
                </span>
              ) : (
                showMissing && <span className="block text-sm text-neutral-400">{t("method.none")}</span>
              )}
              {line.needs_review && <span className="sr-only">. {t("line.needsReview")}</span>}
              {doubtful && <span className="sr-only">. {line.review?.reason}</span>}
            </span>
          </>
        )}
        {shownError && (
          <span role="alert" className="mt-1 flex items-center gap-1.5 text-sm text-danger-300">
            <AlertTriangle className="size-4 shrink-0" aria-hidden />
            {shownError}
          </span>
        )}
      </button>
    );
  }

  return (
    <div
      id={id}
      tabIndex={-1} // focus target when the line opens
      role="group"
      aria-label={t("line.openLabel", { time: line.timestamp })}
      onKeyDown={(e: KeyboardEvent) => {
        if (e.key === "Escape" && !e.nativeEvent.isComposing) close();
      }}
      className="-mx-3.5 rounded-2xl bg-neutral-800 px-3.5 py-2 outline-none"
    >
      {/* Where the closed line has it, so the lyric stays put. */}
      <span className={`block ${TIME}`}>
        <span aria-hidden>{line.timestamp}</span>
        {doubtMark}
      </span>
      <div className={COLUMNS}>
        <textarea
          ref={lyricRef}
          lang={lyricLang}
          value={lyric}
          onChange={(e) => setLyric(e.target.value)}
          onBlur={() => save()}
          aria-label={t("line.lyricLabel")}
          rows={1}
          className={`${LYRIC} ${EDITABLE} keep-size`}
        />
        <div className="min-w-0 lg:pt-1">
          <textarea
            ref={translationRef}
            value={translation}
            onChange={(e) => handleTranslationChange(e.target.value)}
            onBlur={() => save()}
            aria-label={t("line.translationLabel")}
            placeholder={t("line.translationPlaceholder")}
            rows={1}
            className={`${TRANSLATION} ${EDITABLE} placeholder:text-neutral-400 ${line.needs_review ? UNCHECKED : ""}`}
          />
        </div>
      </div>

      {doubtful && <p className="mt-2 text-sm break-words text-warning-300">{line.review?.reason}</p>}

      {/* Disabled, see the ScrapeReference import above.
      {usingRomanized && line.scrape_context?.romanized && (
        <ScrapeReference context={line.scrape_context.romanized} current={lyric} onPick={pickLyric} />
      )}
      {(line.scrape_context?.translation || line.scrape_context?.ai) && (
        <ScrapeReference
          context={line.scrape_context.translation ?? {}}
          aiText={line.scrape_context.ai}
          current={translation}
          onPick={pickTranslation}
        />
      )}
      */}

      <div className="mt-1 flex items-center gap-2 text-sm text-neutral-300">
        <p className="min-w-0 flex-1">
          {t(`method.${line.method}`)}
          {line.needs_review && `, ${t("line.unchecked")}`}
        </p>
        <span role="status" className="flex items-center gap-1.5">
          {isSaving ? (
            <Loader2 className="size-4 animate-spin text-neutral-400" aria-hidden />
          ) : (
            justSaved && (
              <>
                <Check className="size-4 text-success-300" aria-hidden />
                {t("line.saved")}
              </>
            )
          )}
        </span>
        <button
          onClick={close}
          aria-label={t("line.close")}
          className="-mr-2.5 inline-flex size-11 shrink-0 items-center justify-center rounded-xl text-neutral-300 transition-colors hover:bg-neutral-700 hover:text-white"
        >
          <X className="size-5" />
        </button>
      </div>

      <div className="flex flex-wrap items-center gap-x-1 gap-y-2 pb-1.5">
        <input
          value={timestamp}
          onChange={(e) => setTimestamp(e.target.value)}
          onBlur={() => save()}
          aria-label={t("line.timestampLabel")}
          className="mr-auto min-h-11 w-30 rounded-md bg-transparent font-mono text-sm text-neutral-300 outline-none transition-colors hover:text-neutral-100 focus:text-neutral-100 focus:ring-2 focus:ring-primary-400 focus:ring-offset-4 focus:ring-offset-neutral-800"
        />
        {line.method === "manual" && (
          <button
            onClick={() => {
              focusLine();
              revertMutation.mutate();
            }}
            disabled={isSaving}
            className={`${BTN_TEXT} px-3!`}
          >
            {t("line.revert")}
          </button>
        )}
        <button
          onClick={() => {
            const el = translationRef.current;
            el?.focus();
            el?.setSelectionRange(el.value.length, el.value.length);
          }}
          className={`${BTN_TEXT} px-3!`}
        >
          {t("line.edit")}
        </button>
        {line.needs_review && (
          <button
            onClick={() => {
              focusLine();
              save({ needs_review: false });
            }}
            className={`${BTN_TEXT} bg-neutral-700 text-neutral-100! hover:bg-neutral-600`}
          >
            {t("line.markChecked")}
          </button>
        )}
      </div>

      {shownError && (
        <p role="alert" className="pb-2 text-sm text-danger-300">
          {shownError}
        </p>
      )}
    </div>
  );
}
