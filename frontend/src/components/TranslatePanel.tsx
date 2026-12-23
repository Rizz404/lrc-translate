import { useEffect, useMemo, useRef, useState } from "react";
import { useMutation, useQuery } from "@tanstack/react-query";
import { motion } from "motion/react";
import { useTranslation } from "react-i18next";
import type { TFunction } from "i18next";
import { Languages, Loader2, Trash2 } from "lucide-react";
import { api } from "../api/client";
import { useEditorStore } from "../store/editorStore";
import { errorMessage } from "../utils/errorMessage";
import { formatElapsed, useElapsedSeconds } from "../hooks/useElapsedSeconds";
import type { HealthResponse, Line, TranslateSource } from "../api/types";

interface Props {
  trackId: string;
}

/**
 * In-progress caption shown next to the Translate button — tailored per
 * backend (see HealthResponse) because a self-hosted LLM (internal/localllm)
 * genuinely runs for minutes on a long track, and a plain spinner with no
 * explanation reads as "hung", not "working". Names the actual configured
 * model (health.translate_model) rather than the bare provider id —
 * "localllm" on its own is an internal implementation detail (this same
 * backend path works with whatever OpenAI-compatible model is configured,
 * not one specific brand) and would read oddly to whoever's actually using
 * a hosted instance of this app. Falls back to a generic message before the
 * health check resolves, for libretranslate (translate_model is "" — plain
 * NMT has no single "model" the way an LLM does), or an unrecognized
 * provider.
 */
function translatingCaption(health: HealthResponse | undefined, t: TFunction): string {
  const model = health?.translate_model ? ` (${health.translate_model})` : "";
  switch (health?.translate_provider) {
    case "localllm":
      return t("translate.captionLocalLlm", { model });
    case "gemini":
      return t("translate.captionGemini", { model });
    default:
      return t("translate.captionDefault");
  }
}

const LANGS = [
  { code: "id", label: "Indonesia" },
  { code: "en", label: "English" },
  { code: "ja", label: "日本語" },
];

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
 * Kirim baris ke provider translate yang aktif sekaligus (docs/decisions.md, ADR-009).
 *
 * Sumber teks yang diterjemahkan tergantung `source`:
 *  - "original": selalu dari lirik asli (Line.Original) — perilaku lama.
 *  - "scrape": chain dari Line.Translation pada baris yang sudah
 *    method="scrape" (mis. hasil scrape EN dari utatime.com), bukan dari
 *    lirik asli — lihat backend httpapi/translate_handler.go. Baris tanpa
 *    data scrape tetap fallback ke lirik asli di backend.
 *
 * target_lang yang sama dengan bahasa lirik asli, atau (dalam mode "scrape")
 * sama dengan bahasa hasil scrape, gak masuk akal buat ditranslate — panel
 * ini menandainya lewat `blockedReason` dan menawarkan "Hapus translation"
 * sebagai gantinya, bukan cuma diam-diam gagal.
 */
export function TranslatePanel({ trackId }: Props) {
  const { t } = useTranslation();
  const track = useEditorStore((s) => s.track);
  const patchLine = useEditorStore((s) => s.patchLine);
  const lines = track?.lines ?? [];

  const hasScrapeData = lines.some((l) => l.method === "scrape");
  const [targetLang, setTargetLang] = useState("id");
  const [source, setSource] = useState<TranslateSource>(hasScrapeData ? "scrape" : "original");

  // hasScrapeData can flip false -> true well after this component mounted
  // (user scrapes + aligns after opening the editor) — the useState
  // initializer above only ran once, at the time there was no scrape data
  // yet, so `source` was stuck on "original" even once scrape data showed
  // up. Keep it following "scrape" as the data appears, but stop once the
  // user has actually touched the toggle themselves.
  const userPickedSourceRef = useRef(false);
  useEffect(() => {
    if (hasScrapeData && !userPickedSourceRef.current) setSource("scrape");
  }, [hasScrapeData]);

  function handleSourceChange(next: TranslateSource) {
    userPickedSourceRef.current = true;
    setSource(next);
  }

  const scrapeLang = useMemo(() => dominantScrapeLang(lines), [lines]);
  const originalLang = track?.language ?? "";

  const blockedReason = !originalLang
    ? null
    : targetLang === originalLang
      ? ("translate.blockedOriginal" as const)
      : source === "scrape" && !!scrapeLang && targetLang === scrapeLang
        ? ("translate.blockedScrape" as const)
        : null;

  // Cached indefinitely and never retried: the active provider is a
  // startup-time config choice (see cmd/server/main.go), not something that
  // changes mid-session, and this is only used for in-progress copy — not
  // worth a retry loop or a stale warning if it fails once.
  const healthQuery = useQuery({
    queryKey: ["health"],
    queryFn: api.health,
    staleTime: Infinity,
    retry: false,
  });

  const translateMutation = useMutation({
    mutationFn: () => api.translateTrack(trackId, { target_lang: targetLang, source }),
    onSuccess: (resp) => {
      for (const line of resp.lines) patchLine(line.id, line);
    },
  });
  const translateElapsed = useElapsedSeconds(translateMutation.isPending);

  const clearMutation = useMutation({
    mutationFn: () => api.clearTranslation(trackId),
    onSuccess: (resp) => {
      for (const line of resp.lines) patchLine(line.id, line);
    },
  });

  return (
    <div className="flex flex-wrap items-center gap-2">
      {hasScrapeData && (
        <div
          role="group"
          aria-label={t("translate.sourceLabel")}
          className="flex items-center gap-1 rounded-lg border border-neutral-800 bg-neutral-900/60 p-1 text-xs"
        >
          {/* Scrape listed first, matching the default selection above
              (hasScrapeData ? "scrape" : "original") — when scrape data
              exists it's the safer/preferred source, so it shouldn't sit
              behind the destructive "timpa lirik asli" option visually. */}
          <button
            onClick={() => handleSourceChange("scrape")}
            aria-pressed={source === "scrape"}
            title={t("translate.sourceScrapeTitle")}
            className={`tap rounded-md px-2 py-1 font-medium transition-colors ${
              source === "scrape" ? "bg-primary-600 text-white" : "text-neutral-400 hover:text-neutral-200"
            }`}
          >
            {t("translate.sourceScrape")}
          </button>
          <button
            onClick={() => handleSourceChange("original")}
            aria-pressed={source === "original"}
            title={t("translate.sourceOriginalTitle")}
            className={`tap rounded-md px-2 py-1 font-medium transition-colors ${
              source === "original" ? "bg-primary-600 text-white" : "text-neutral-400 hover:text-neutral-200"
            }`}
          >
            {t("translate.sourceOriginal")}
          </button>
        </div>
      )}

      <select
        value={targetLang}
        onChange={(e) => setTargetLang(e.target.value)}
        aria-label={t("translate.targetLabel")}
        className="rounded-lg border border-neutral-800 bg-neutral-900/60 px-3 py-2 text-sm text-neutral-300 transition-colors hover:border-neutral-700 focus:border-primary-500/50"
      >
        {LANGS.map((l) => {
          const disabled =
            (!!originalLang && l.code === originalLang) ||
            (source === "scrape" && !!scrapeLang && l.code === scrapeLang);
          return (
            <option key={l.code} value={l.code} disabled={disabled}>
              {l.label}
              {disabled ? t("translate.alreadyInLang") : ""}
            </option>
          );
        })}
      </select>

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
          onClick={() => translateMutation.mutate()}
          disabled={translateMutation.isPending}
          className="inline-flex items-center gap-2 rounded-lg bg-primary-600 px-3.5 py-2 text-sm font-medium text-white shadow-md shadow-primary-600/20 transition-colors hover:bg-primary-500 disabled:cursor-not-allowed disabled:bg-neutral-700 disabled:shadow-none"
        >
          {translateMutation.isPending ? (
            <>
              <Loader2 className="size-4 animate-spin" />
              {t("translate.inProgress", { elapsed: formatElapsed(translateElapsed) })}
            </>
          ) : (
            <>
              <Languages className="size-4" />
              {t("translate.button")}
            </>
          )}
        </motion.button>
      )}

      <span role="status" className="contents">
        {translateMutation.isPending && (
          <motion.span
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            className="text-xs text-neutral-500"
          >
            {translatingCaption(healthQuery.data, t)}
          </motion.span>
        )}

        {translateMutation.isSuccess && (
          <motion.span
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            className="text-xs text-neutral-500"
          >
            {translateMutation.data.failed?.length
              ? t("translate.resultWithFailed", {
                  count: translateMutation.data.lines.length,
                  failed: translateMutation.data.failed.length,
                  elapsed: formatElapsed(translateElapsed),
                })
              : t("translate.result", {
                  count: translateMutation.data.lines.length,
                  elapsed: formatElapsed(translateElapsed),
                })}
          </motion.span>
        )}
        {translateMutation.isError && (
          <span className="text-xs text-danger-400">
            {t("translate.errorAfter", {
              message: errorMessage(translateMutation.error, t),
              elapsed: formatElapsed(translateElapsed),
            })}
          </span>
        )}
        {clearMutation.isSuccess && (
          <motion.span
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            className="text-xs text-neutral-500"
          >
            {t("translate.cleared", { count: clearMutation.data.lines.length })}
          </motion.span>
        )}
        {clearMutation.isError && (
          <span className="text-xs text-danger-400">{errorMessage(clearMutation.error, t)}</span>
        )}
      </span>
    </div>
  );
}
