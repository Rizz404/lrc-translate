import { useMutation } from "@tanstack/react-query";
import { motion } from "motion/react";
import { useTranslation } from "react-i18next";
import { CaseSensitive, Loader2 } from "lucide-react";
import { api } from "../api/client";
import { useEditorStore } from "../store/editorStore";
import { errorMessage } from "../utils/errorMessage";

interface Props {
  trackId: string;
}

/**
 * Runs the internal kagome+gojp/kana pipeline over the track and switches
 * the editor to show/edit romanized text in place of the original (see
 * store/editorStore.ts showRomanized + LineRow.tsx). Lines that already
 * carry a scrape-sourced or manually-edited romanization (more trustworthy
 * than this pipeline) are protected server-side and never overwritten; this
 * button surfaces that so the user isn't left wondering why some lines
 * didn't change.
 */
export function RomanizeButton({ trackId }: Props) {
  const { t } = useTranslation();
  const track = useEditorStore((s) => s.track);
  const patchLine = useEditorStore((s) => s.patchLine);
  const showRomanized = useEditorStore((s) => s.showRomanized);
  const setShowRomanized = useEditorStore((s) => s.setShowRomanized);

  const protectedCount =
    track?.lines.filter((l) => l.romanized_source === "scrape" || l.romanized_source === "manual")
      .length ?? 0;
  const hasAnyRomanized = track?.lines.some((l) => l.romanized) ?? false;

  const mutation = useMutation({
    mutationFn: () => api.romanizeTrack(trackId),
    onSuccess: (resp) => {
      for (const line of resp.lines) patchLine(line.id, line);
      setShowRomanized(true);
    },
  });

  return (
    <div className="flex flex-wrap items-center gap-2">
      <motion.button
        whileTap={{ scale: 0.95 }}
        onClick={() => mutation.mutate()}
        disabled={mutation.isPending}
        title={protectedCount > 0 ? t("romanize.protectedTitle", { count: protectedCount }) : undefined}
        className="tap inline-flex items-center gap-2 rounded-lg border border-neutral-800 bg-neutral-900/60 px-3.5 py-2 text-sm font-medium text-neutral-300 transition-colors hover:border-neutral-700 hover:text-white disabled:cursor-not-allowed disabled:opacity-50"
      >
        {mutation.isPending ? (
          <Loader2 className="size-4 animate-spin" />
        ) : (
          <CaseSensitive className="size-4" />
        )}
        {t("romanize.button")}
      </motion.button>

      {hasAnyRomanized && (
        <div
          role="group"
          aria-label={t("romanize.modeLabel")}
          className="inline-flex rounded-lg border border-neutral-800 bg-neutral-900/60 p-0.5 text-xs"
        >
          <button
            onClick={() => setShowRomanized(false)}
            aria-pressed={!showRomanized}
            className={`tap rounded-md px-2.5 py-1 font-medium transition-colors ${
              !showRomanized ? "bg-primary-600 text-white" : "text-neutral-400 hover:text-white"
            }`}
          >
            {t("romanize.original")}
          </button>
          <button
            onClick={() => setShowRomanized(true)}
            aria-pressed={showRomanized}
            className={`tap rounded-md px-2.5 py-1 font-medium transition-colors ${
              showRomanized ? "bg-primary-600 text-white" : "text-neutral-400 hover:text-white"
            }`}
          >
            {t("romanize.romaji")}
          </button>
        </div>
      )}

      {protectedCount > 0 && !mutation.isError && (
        <span className="text-xs text-warning-400/80">
          {t("romanize.protectedNote", { count: protectedCount })}
        </span>
      )}
      {mutation.isSuccess && (mutation.data.skipped_count ?? 0) > 0 && (
        <span role="status" className="text-xs text-success-400">
          {t("romanize.kept", { count: mutation.data.skipped_count })}
        </span>
      )}
      {mutation.isError && (
        <span role="alert" className="text-xs text-danger-400">{errorMessage(mutation.error, t)}</span>
      )}
    </div>
  );
}
