import { useEffect, useRef, useState } from "react";
import { Trans, useTranslation } from "react-i18next";
import { Check, Copy, Download, SlidersHorizontal, X } from "lucide-react";
import type { Track } from "../api/types";
import { useEditorStore } from "../store/editorStore";
import {
  DEFAULT_LRC_EXPORT_OPTIONS,
  lrcFileName,
  parseTimestamp,
  trackToLrcText,
  type LrcExportOptions,
} from "../utils/lrcFormat";
import { BTN_PRIMARY, BTN_QUIET } from "../utils/ui";

interface Props {
  track: Track;
  /** Exporting is the next step, so it carries the main color. */
  emphasized: boolean;
}

const OPTIONS_KEY = "lrc-translate:export";

// Remembered, so that one tap exports the way the user chose last time.
function loadOptions(): LrcExportOptions {
  try {
    return { ...DEFAULT_LRC_EXPORT_OPTIONS, ...JSON.parse(localStorage.getItem(OPTIONS_KEY) ?? "{}") };
  } catch {
    return DEFAULT_LRC_EXPORT_OPTIONS;
  }
}

// For when navigator.clipboard is missing or rejects: plain http on another
// host, a page without focus, or denied permission.
function legacyCopy(text: string): boolean {
  const textarea = document.createElement("textarea");
  textarea.value = text;
  textarea.style.cssText = "position:fixed;top:0;left:0;opacity:0";
  document.body.appendChild(textarea);
  textarea.focus();
  textarea.select();
  let ok = false;
  try {
    ok = document.execCommand("copy");
  } catch {
    ok = false;
  }
  textarea.remove();
  return ok;
}

/**
 * Copy and download, one tap each, with their options behind a third button.
 * Built in the browser from the editor state (docs/decisions.md, ADR-004); the
 * main lyric is whichever of original or romaji the editor shows.
 */
export function ExportActions({ track, emphasized }: Props) {
  const { t } = useTranslation();
  const showRomanized = useEditorStore((s) => s.showRomanized);
  const dialogRef = useRef<HTMLDialogElement>(null);
  const copyRef = useRef<HTMLButtonElement>(null);
  const [options, setOptions] = useState(loadOptions);
  const [copyState, setCopyState] = useState<"idle" | "copied" | "failed">("idle");

  useEffect(() => {
    if (copyState === "idle") return;
    const id = setTimeout(() => setCopyState("idle"), copyState === "copied" ? 1500 : 6000);
    return () => clearTimeout(id);
  }, [copyState]);

  function changeOptions(change: Partial<LrcExportOptions>) {
    const next = { ...options, ...change };
    setOptions(next);
    try {
      localStorage.setItem(OPTIONS_KEY, JSON.stringify(next));
    } catch {
      // Storage is blocked: the choice still applies until the page closes.
    }
  }

  /** The song as it is on screen, including edits that are not saved yet. */
  function exportText() {
    const { drafts } = useEditorStore.getState();
    const lines = track.lines.map((line) => {
      const { timestamp, ...draft } = drafts[line.id] ?? {};
      // A timestamp that cannot be read is not saved, so it is not exported.
      return { ...line, ...draft, ...(timestamp === undefined ? {} : parseTimestamp(timestamp)) };
    });
    return trackToLrcText({ ...track, lines }, showRomanized, options);
  }

  async function handleCopy() {
    const text = exportText();
    let ok = true;
    try {
      await navigator.clipboard.writeText(text);
    } catch {
      ok = legacyCopy(text);
      copyRef.current?.focus({ preventScroll: true });
    }
    setCopyState(ok ? "copied" : "failed");
  }

  function handleDownload() {
    const blob = new Blob([exportText()], {
      type: "text/plain;charset=utf-8",
    });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = lrcFileName(track);
    a.click();
    URL.revokeObjectURL(url);
  }

  const button = `${emphasized ? BTN_PRIMARY : BTN_QUIET} px-3.5!`;
  const buttonIcon = "size-4 max-[379px]:hidden"; // the labels alone fit small phones
  const iconButton =
    "inline-flex size-11 shrink-0 items-center justify-center rounded-xl text-neutral-300 transition-colors hover:bg-neutral-700/60 hover:text-white";
  const checkbox = "size-5 shrink-0 accent-primary-500";

  return (
    <div className="relative flex items-center gap-2">
      <button
        onClick={() => dialogRef.current?.showModal()}
        aria-label={t("copyBar.title")}
        title={t("copyBar.title")}
        className={`${iconButton} -mr-1`}
      >
        <SlidersHorizontal className="size-5" aria-hidden />
      </button>
      <button ref={copyRef} onClick={handleCopy} className={button}>
        {copyState === "copied" ? <Check className={buttonIcon} aria-hidden /> : <Copy className={buttonIcon} aria-hidden />}
        {/* Both labels share one cell, so the button keeps its width. */}
        <span className="grid">
          <span className={`col-start-1 row-start-1 ${copyState === "copied" ? "invisible" : ""}`}>{t("copyBar.copy")}</span>
          <span className={`col-start-1 row-start-1 ${copyState === "copied" ? "" : "invisible"}`}>{t("copyBar.copied")}</span>
        </span>
      </button>
      <button onClick={handleDownload} className={button}>
        <Download className={buttonIcon} aria-hidden />
        {t("copyBar.download")}
      </button>
      <span role="status" className="sr-only">
        {copyState === "copied" ? t("copyBar.copied") : ""}
      </span>
      {copyState === "failed" && (
        <p role="alert" className="absolute top-full right-0 mt-2 w-64 rounded-xl bg-neutral-800 p-3 text-sm text-danger-300">
          {t("copyBar.copyFailed")}
        </p>
      )}

      <dialog
        ref={dialogRef}
        onClick={(e) => {
          if (e.target === e.currentTarget) e.currentTarget.close(); // the backdrop
        }}
        aria-labelledby="export-title"
        className="m-0 mt-auto w-full max-w-none rounded-t-2xl bg-neutral-800 text-neutral-100 backdrop:bg-neutral-950/70 sm:m-auto sm:max-w-md sm:rounded-2xl"
      >
        <div className="flex flex-col gap-3 px-6 pt-4 pb-7">
          <div className="flex items-center justify-between">
            <h2 id="export-title" className="text-xl font-bold">
              {t("copyBar.title")}
            </h2>
            <button onClick={() => dialogRef.current?.close()} aria-label={t("line.close")} className={`${iconButton} -mr-3`}>
              <X className="size-5" />
            </button>
          </div>
          <label className="flex min-h-11 items-center gap-3">
            <input
              type="checkbox"
              checked={options.includeTranslation}
              onChange={(e) => changeOptions({ includeTranslation: e.target.checked })}
              className={checkbox}
            />
            <span>
              {t("copyBar.includeTranslation")}
              <span className="block text-sm text-neutral-300">{t("copyBar.includeTranslationHint")}</span>
            </span>
          </label>
          <label className={`flex min-h-11 items-center gap-3 ${options.includeTranslation ? "" : "opacity-50"}`}>
            <input
              type="checkbox"
              checked={options.wrapTranslationInParens}
              disabled={!options.includeTranslation}
              onChange={(e) => changeOptions({ wrapTranslationInParens: e.target.checked })}
              className={checkbox}
            />
            {t("copyBar.wrapInParens")}
          </label>
          {track.language === "ja" && (
            <p className="text-sm text-neutral-300">
              <Trans
                i18nKey="copyBar.mainLyricHint"
                values={{ mode: showRomanized ? t("romanize.romaji") : t("romanize.original") }}
                components={{ mode: <strong className="font-semibold text-neutral-100" /> }}
              />
            </p>
          )}
        </div>
      </dialog>
    </div>
  );
}
