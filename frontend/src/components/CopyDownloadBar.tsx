import { useState } from "react";
import { AnimatePresence, motion } from "motion/react";
import { Trans, useTranslation } from "react-i18next";
import { Check, Copy, Download, SlidersHorizontal } from "lucide-react";
import type { Track } from "../api/types";
import { useEditorStore } from "../store/editorStore";
import {
  DEFAULT_LRC_EXPORT_OPTIONS,
  lrcFileName,
  trackToLrcText,
  type LrcExportOptions,
} from "../utils/lrcFormat";

interface Props {
  track: Track;
}

/**
 * Copy or download the LRC, with or without a translation (docs/decisions.md, ADR-004).
 * Generated entirely client-side from the current editor state — no backend
 * round-trip, so this works even before any translation step runs.
 *
 * The main lyric line (original vs romanized) isn't chosen here — it just
 * mirrors whatever the editor is currently showing (RomanizeButton's
 * Asli/Romaji toggle, see store/editorStore.ts showRomanized), so export is
 * always WYSIWYG. The gear icon only opens translation-line options.
 */
// Fallback for when navigator.clipboard is missing or its write rejects —
// no secure context (plain http on a non-localhost host), the document not
// having focus (e.g. a background tab), or a browser that just prompts/denies
// clipboard-write permission. Without this the button silently did nothing:
// the promise rejected, nothing caught it, and copied never flipped to true.
function legacyCopy(text: string): boolean {
  const textarea = document.createElement("textarea");
  textarea.value = text;
  textarea.style.position = "fixed";
  textarea.style.top = "0";
  textarea.style.left = "0";
  textarea.style.opacity = "0";
  document.body.appendChild(textarea);
  textarea.focus();
  textarea.select();
  let ok = false;
  try {
    ok = document.execCommand("copy");
  } catch {
    ok = false;
  }
  document.body.removeChild(textarea);
  return ok;
}

export function CopyDownloadBar({ track }: Props) {
  const { t } = useTranslation();
  const showRomanized = useEditorStore((s) => s.showRomanized);
  const [copied, setCopied] = useState(false);
  const [copyError, setCopyError] = useState<string | null>(null);
  const [optionsOpen, setOptionsOpen] = useState(false);
  const [options, setOptions] = useState<LrcExportOptions>(DEFAULT_LRC_EXPORT_OPTIONS);

  async function handleCopy() {
    const text = trackToLrcText(track, showRomanized, options);
    try {
      if (!navigator.clipboard?.writeText) throw new Error("Clipboard API tidak tersedia");
      await navigator.clipboard.writeText(text);
    } catch {
      if (!legacyCopy(text)) {
        setCopyError(t("copyBar.copyFailed"));
        return;
      }
    }
    setCopyError(null);
    setCopied(true);
    setTimeout(() => setCopied(false), 1500);
  }

  function handleDownload() {
    const blob = new Blob([trackToLrcText(track, showRomanized, options)], {
      type: "text/plain;charset=utf-8",
    });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = lrcFileName(track);
    a.click();
    URL.revokeObjectURL(url);
  }

  return (
    <div className="relative flex gap-2">
      <motion.button
        whileTap={{ scale: 0.95 }}
        onClick={handleCopy}
        className="tap inline-flex items-center gap-2 rounded-lg border border-neutral-800 bg-neutral-900/60 px-3.5 py-2 text-sm font-medium text-neutral-300 transition-colors hover:border-neutral-700 hover:text-white"
      >
        {copied ? <Check className="size-4 text-success-400" /> : <Copy className="size-4" />}
        {copied ? t("copyBar.copied") : t("copyBar.copy")}
      </motion.button>
      {/* The label swap above is not announced while the button has focus. */}
      <span role="status" className="sr-only">
        {copied ? t("copyBar.copied") : ""}
      </span>
      <motion.button
        whileTap={{ scale: 0.95 }}
        onClick={handleDownload}
        className="tap inline-flex items-center gap-2 rounded-lg border border-neutral-800 bg-neutral-900/60 px-3.5 py-2 text-sm font-medium text-neutral-300 transition-colors hover:border-neutral-700 hover:text-white"
      >
        <Download className="size-4" />
        {t("copyBar.download")}
      </motion.button>
      <motion.button
        whileTap={{ scale: 0.95 }}
        onClick={() => setOptionsOpen((v) => !v)}
        title={t("copyBar.options")}
        aria-label={t("copyBar.options")}
        className={`tap inline-flex items-center justify-center rounded-lg border px-2.5 py-2 text-sm font-medium transition-colors ${
          optionsOpen
            ? "border-primary-500/50 bg-primary-500/10 text-primary-300"
            : "border-neutral-800 bg-neutral-900/60 text-neutral-300 hover:border-neutral-700 hover:text-white"
        }`}
      >
        <SlidersHorizontal className="size-4" />
      </motion.button>

      <AnimatePresence>
        {optionsOpen && (
          <motion.div
            initial={{ opacity: 0, y: -4, scale: 0.98 }}
            animate={{ opacity: 1, y: 0, scale: 1 }}
            exit={{ opacity: 0, y: -4, scale: 0.98 }}
            transition={{ duration: 0.15 }}
            className="absolute top-full left-0 z-20 mt-2 w-64 rounded-xl border border-neutral-800 bg-neutral-950/95 p-3.5 shadow-xl shadow-black/40 backdrop-blur"
          >
            <p className="text-xs text-neutral-500">
              <Trans
                i18nKey="copyBar.mainLyricHint"
                values={{ mode: showRomanized ? t("romanize.romaji") : t("romanize.original") }}
                components={{ mode: <span className="text-neutral-300" /> }}
              />
            </p>

            <div className="mt-3 border-t border-neutral-800/70 pt-3">
              <label className="flex items-center gap-2 text-sm text-neutral-300">
                <input
                  type="checkbox"
                  checked={options.includeTranslation}
                  onChange={(e) =>
                    setOptions((o) => ({ ...o, includeTranslation: e.target.checked }))
                  }
                  className="accent-primary-500"
                />
                {t("copyBar.includeTranslation")}
              </label>
              <p className="mt-1 pl-6 text-[11px] text-neutral-500">
                {t("copyBar.includeTranslationHint")}
              </p>
              <label
                className={`mt-1.5 flex items-center gap-2 pl-6 text-sm ${
                  options.includeTranslation ? "text-neutral-300" : "cursor-not-allowed text-neutral-600"
                }`}
              >
                <input
                  type="checkbox"
                  checked={options.wrapTranslationInParens}
                  disabled={!options.includeTranslation}
                  onChange={(e) =>
                    setOptions((o) => ({ ...o, wrapTranslationInParens: e.target.checked }))
                  }
                  className="accent-primary-500"
                />
                {t("copyBar.wrapInParens")}
              </label>
            </div>
          </motion.div>
        )}
      </AnimatePresence>

      <AnimatePresence>
        {copyError && (
          <motion.p
            initial={{ opacity: 0, y: -4 }}
            animate={{ opacity: 1, y: 0 }}
            exit={{ opacity: 0 }}
            role="alert"
            className="absolute top-full left-0 z-20 mt-2 w-max max-w-xs text-xs text-danger-400"
          >
            {copyError}
          </motion.p>
        )}
      </AnimatePresence>
    </div>
  );
}
