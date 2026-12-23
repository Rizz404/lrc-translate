import { useMutation } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { Loader2 } from "lucide-react";
import { api } from "../api/client";
import { useEditorStore } from "../store/editorStore";
import { errorMessage } from "../utils/errorMessage";
import { BTN_QUIET, toggleOption } from "../utils/ui";

/**
 * Romanizes the track on the server and shows the result. Lines with a scraped
 * or manually edited romanization are protected there and never overwritten.
 */
function useRomanize(trackId: string) {
  const patchLine = useEditorStore((s) => s.patchLine);
  const setShowRomanized = useEditorStore((s) => s.setShowRomanized);
  return useMutation({
    mutationFn: () => api.romanizeTrack(trackId),
    onSuccess: (resp) => {
      for (const line of resp.lines) patchLine(line.id, line);
      setShowRomanized(true);
    },
  });
}

/** Original/Romaji switch. The first switch to romaji also creates it. */
export function RomajiToggle({ trackId }: { trackId: string }) {
  const { t } = useTranslation();
  const hasRomanized = useEditorStore((s) => s.track?.lines.some((l) => l.romanized) ?? false);
  const showRomanized = useEditorStore((s) => s.showRomanized);
  const setShowRomanized = useEditorStore((s) => s.setShowRomanized);
  const romanize = useRomanize(trackId);

  return (
    <div className="relative -mr-2.5 ml-auto">
      <div role="group" aria-label={t("romanize.modeLabel")} className="flex">
        <button onClick={() => setShowRomanized(false)} aria-pressed={!showRomanized} className={toggleOption(!showRomanized)}>
          {t("romanize.original")}
        </button>
        <button
          onClick={() => (hasRomanized ? setShowRomanized(true) : romanize.mutate())}
          aria-pressed={showRomanized}
          disabled={romanize.isPending}
          className={toggleOption(showRomanized)}
        >
          {romanize.isPending && <Loader2 className="size-4 animate-spin" aria-hidden />}
          {t("romanize.romaji")}
        </button>
      </div>
      {romanize.isError && (
        <p role="alert" className="absolute top-full right-0 z-10 w-60 rounded-xl bg-neutral-800 p-3 text-sm text-danger-300">
          {errorMessage(romanize.error, t)}
        </p>
      )}
    </div>
  );
}

/** Runs the romanization again, for example after correcting the original lyric. */
export function RomanizeAgain({ trackId }: { trackId: string }) {
  const { t } = useTranslation();
  const protectedCount = useEditorStore(
    (s) => s.track?.lines.filter((l) => l.romanized_source === "scrape" || l.romanized_source === "manual").length ?? 0,
  );
  const romanize = useRomanize(trackId);

  return (
    <div className="flex flex-wrap items-center gap-x-4 gap-y-2 py-4">
      <button onClick={() => romanize.mutate()} disabled={romanize.isPending} className={BTN_QUIET}>
        {romanize.isPending && <Loader2 className="size-4 animate-spin" aria-hidden />}
        {t("romanize.button")}
      </button>
      <p role="status" className="text-sm text-neutral-300">
        {romanize.isError ? (
          <span className="text-danger-300">{errorMessage(romanize.error, t)}</span>
        ) : romanize.isSuccess ? (
          t("romanize.done", { count: romanize.data.lines.length })
        ) : (
          protectedCount > 0 && t("romanize.protectedNote", { count: protectedCount })
        )}
      </p>
    </div>
  );
}
