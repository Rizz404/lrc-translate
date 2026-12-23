import { useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { motion, AnimatePresence } from "motion/react";
import { Trans, useTranslation } from "react-i18next";
import { errorMessage } from "../utils/errorMessage";
import { ChevronDown, Eraser, ExternalLink, Globe2, Link2, Loader2, Wand2 } from "lucide-react";
import { api } from "../api/client";
import { useEditorStore } from "../store/editorStore";
import { BTN_QUIET, BTN_TEXT, FIELD } from "../utils/ui";

interface Props {
  trackId: string;
}

/**
 * Scrape + align. Two ways in:
 *  1. "Cari otomatis" searches utatime.com for the track's title/artist
 *     (best-effort, see backend/internal/scrape/utatime.go).
 *  2. When that fails (or for any other site), paste a page URL directly.
 * Either way, stage 2 ("Terapkan Alignment") runs the positional/block
 * heuristic and writes results onto lines, always flagged "perlu dicek".
 */
export function ScrapePanel({ trackId }: Props) {
  const { t } = useTranslation();
  const [open, setOpen] = useState(false);
  const [showManual, setShowManual] = useState(false);
  const [url, setUrl] = useState("");
  const [showRaw, setShowRaw] = useState(false);
  // Only asked for when the scrape itself couldn't auto-detect a language
  // (i.e. every site except utatime.com — see ScrapeTrackResponse.language).
  // Needed so handleTranslateTrack's "translate dari data scrape" mode knows
  // what language it's chaining off of.
  const [scrapedLanguage, setScrapedLanguage] = useState("");
  const patchLine = useEditorStore((s) => s.patchLine);

  const scrapeMutation = useMutation({
    mutationFn: (sourceUrl?: string) => api.scrapeTrack(trackId, sourceUrl),
    onError: () => setShowManual(true), // auto-discovery failed -> offer the manual fallback
    onSuccess: () => setScrapedLanguage(""),
  });

  const alignMutation = useMutation({
    mutationFn: (scrapeSourceId: number) =>
      api.alignTrack(trackId, scrapeSourceId, scrapedLanguage.trim() || undefined),
    onSuccess: (resp) => {
      for (const line of resp.lines) patchLine(line.id, line);
    },
  });

  const needsManualLanguage = scrapeMutation.isSuccess && !scrapeMutation.data.language;

  /** Forgets the search; lines that are already aligned stay as they are. */
  function reset() {
    scrapeMutation.reset();
    alignMutation.reset();
    setUrl("");
    setShowManual(false);
    setShowRaw(false);
    setScrapedLanguage("");
  }

  return (
    <div>
      <button
        onClick={() => setOpen((v) => !v)}
        aria-expanded={open}
        className="flex min-h-11 w-full items-center justify-between gap-2 py-4 text-left text-sm font-semibold text-neutral-100 transition-colors hover:text-white"
      >
        <span className="flex items-center gap-2">
          <Globe2 className="size-4" />
          {t("scrape.title")}
        </span>
        <ChevronDown className={`size-4 transition-transform ${open ? "rotate-180" : ""}`} />
      </button>

      <AnimatePresence initial={false}>
        {open && (
          <motion.div
            initial={{ height: 0, opacity: 0 }}
            animate={{ height: "auto", opacity: 1 }}
            exit={{ height: 0, opacity: 0 }}
            transition={{ duration: 0.2 }}
            className="overflow-hidden"
          >
            <div className="flex flex-col gap-3 pb-5">
              <p className="text-sm text-neutral-300">
                <Trans
                  i18nKey="scrape.disclaimer"
                  components={{ em: <em /> }}
                />
              </p>

              <div className="flex flex-wrap items-center gap-2">
                <button
                  onClick={() => scrapeMutation.mutate(undefined)}
                  disabled={scrapeMutation.isPending}
                  className={BTN_QUIET}
                >
                  {scrapeMutation.isPending ? (
                    <Loader2 className="size-4 animate-spin" />
                  ) : (
                    <Globe2 className="size-4" />
                  )}
                  {t("scrape.auto")}
                </button>

                {scrapeMutation.isSuccess && !needsManualLanguage && (
                  <button
                    onClick={() => alignMutation.mutate(scrapeMutation.data.scrape_source_id)}
                    disabled={alignMutation.isPending}
                    className={BTN_QUIET}
                  >
                    {alignMutation.isPending ? (
                      <Loader2 className="size-4 animate-spin" />
                    ) : (
                      <Wand2 className="size-4" />
                    )}
                    {t("scrape.align")}
                  </button>
                )}
              </div>

              {needsManualLanguage && (
                <div className="flex flex-wrap items-center gap-2">
                  <span className="text-sm text-neutral-300">
                    <Trans i18nKey="scrape.languagePrompt" components={{ code: <code /> }} />
                  </span>
                  <input
                    value={scrapedLanguage}
                    onChange={(e) => setScrapedLanguage(e.target.value)}
                    placeholder={t("scrape.languagePlaceholder")}
                    className={`${FIELD} w-24`}
                  />
                  <button
                    onClick={() => alignMutation.mutate(scrapeMutation.data!.scrape_source_id)}
                    disabled={alignMutation.isPending || !scrapedLanguage.trim()}
                    className={BTN_QUIET}
                  >
                    {alignMutation.isPending ? (
                      <Loader2 className="size-4 animate-spin" />
                    ) : (
                      <Wand2 className="size-4" />
                    )}
                    {t("scrape.align")}
                  </button>
                </div>
              )}

              {scrapeMutation.isError && (
                <p role="alert" className="text-sm text-danger-300">
                  {errorMessage(scrapeMutation.error, t)}
                </p>
              )}

              {scrapeMutation.isSuccess && (
                <>
                  <a
                    href={scrapeMutation.data.resolved_url}
                    target="_blank"
                    rel="noreferrer"
                    className="inline-flex max-w-full flex-wrap items-center gap-1.5 text-sm break-all text-success-300 hover:underline"
                  >
                    <ExternalLink className="size-4 shrink-0" />
                    {scrapeMutation.data.auto_discovered ? t("scrape.autoDiscovered") : t("scrape.source")}
                    {scrapeMutation.data.resolved_url}
                  </a>

                  {scrapeMutation.data.raw_romanized && (
                    <p className="text-sm text-neutral-300">
                      {t("scrape.romanizedTaken")}
                    </p>
                  )}

                  <div>
                    <button
                      onClick={() => setShowRaw((v) => !v)}
                      aria-expanded={showRaw}
                      className={`${BTN_TEXT} -ml-4`}
                    >
                      {t(showRaw ? "scrape.hideRaw" : "scrape.showRaw", {
                        count: scrapeMutation.data.raw_text.split("\n").length,
                      })}
                    </button>
                    {showRaw && (
                      <pre className="max-h-48 overflow-auto text-sm whitespace-pre-wrap text-neutral-300">
                        {scrapeMutation.data.raw_text}
                      </pre>
                    )}
                  </div>
                </>
              )}

              {alignMutation.isError && (
                <p role="alert" className="text-sm text-danger-300">{errorMessage(alignMutation.error, t)}</p>
              )}
              {alignMutation.isSuccess && (
                <p role="status" className="text-sm text-success-300">
                  {t(
                    scrapeMutation.data?.raw_romanized ? "scrape.alignedWithRomanized" : "scrape.aligned",
                    { count: alignMutation.data.lines.length },
                  )}
                  {!!alignMutation.data.skipped_manual &&
                    ` ${t("translate.skippedManual", { count: alignMutation.data.skipped_manual })}`}
                </p>
              )}

              <div>
                {!showManual ? (
                  <button
                    onClick={() => setShowManual(true)}
                    className={`${BTN_TEXT} -ml-4`}
                  >
                    {t("scrape.pasteLink")}
                  </button>
                ) : (
                  <div className="flex flex-col gap-2">
                    <p className="text-sm text-neutral-300">
                      {t("scrape.pasteLinkPrompt")}
                    </p>
                    <div className="flex flex-wrap items-center gap-2">
                      <div className="relative min-w-0 flex-1">
                        <Link2 className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-neutral-300" />
                        <input
                          value={url}
                          onChange={(e) => setUrl(e.target.value)}
                          placeholder={t("scrape.urlPlaceholder")}
                          className={`${FIELD} w-full pl-9!`}
                        />
                      </div>
                      <button
                        onClick={() => scrapeMutation.mutate(url)}
                        disabled={scrapeMutation.isPending || !url.trim()}
                        className={BTN_QUIET}
                      >
                        {scrapeMutation.isPending ? (
                          <Loader2 className="size-4 animate-spin" />
                        ) : (
                          <Globe2 className="size-4" />
                        )}
                        {t("scrape.scrapePage")}
                      </button>
                    </div>
                  </div>
                )}
              </div>

              {!scrapeMutation.isIdle && !scrapeMutation.isPending && (
                <button
                  onClick={reset}
                  title={t("editor.resetScrapeTitle")}
                  className={`${BTN_TEXT} w-fit`}
                >
                  <Eraser className="size-4 shrink-0" />
                  {t("editor.resetScrape")}
                </button>
              )}
            </div>
          </motion.div>
        )}
      </AnimatePresence>
    </div>
  );
}
