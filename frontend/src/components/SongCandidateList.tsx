import { useTranslation } from "react-i18next";
import { Loader2 } from "lucide-react";
import type { SearchResult } from "../api/types";

function formatDuration(ms: number): string {
  const totalSec = Math.round(ms / 1000);
  const min = Math.floor(totalSec / 60);
  const sec = totalSec % 60;
  return `${min}:${sec.toString().padStart(2, "0")}`;
}

interface Props {
  results: SearchResult[];
  onSelect: (result: SearchResult) => void;
  pendingId: number | null;
}

/** Search results as a track list. The whole row is the button. */
export function SongCandidateList({ results, onSelect, pendingId }: Props) {
  const { t } = useTranslation();

  if (results.length === 0) {
    return <p className="py-8 text-neutral-300">{t("candidates.empty")}</p>;
  }

  return (
    <ul className="divide-y divide-neutral-800">
      {results.map((r) => (
        <li key={r.lrclib_id}>
          <button
            type="button"
            disabled={!r.has_synced_lyrics || pendingId !== null}
            onClick={() => onSelect(r)}
            className="group -mx-3.5 flex w-[calc(100%+1.75rem)] items-start gap-4 rounded-2xl px-3.5 py-3.5 text-left transition-colors enabled:hover:bg-neutral-800/50 disabled:cursor-not-allowed"
          >
            <span className="min-w-0 flex-1">
              <span
                className={`block text-lg leading-snug font-medium break-words ${
                  r.has_synced_lyrics ? "text-neutral-100" : "text-neutral-400"
                }`}
              >
                {r.title}
              </span>
              {/* Wraps instead of truncating: the album tells versions apart. */}
              <span className={`mt-0.5 block text-sm break-words ${r.has_synced_lyrics ? "text-neutral-300" : "text-neutral-400"}`}>
                {[r.artist, r.album || t("candidates.noAlbum")].filter(Boolean).join(", ")}
              </span>
              {!r.has_synced_lyrics && (
                <span className="mt-0.5 block text-sm text-warning-300">{t("candidates.noSyncedLyrics")}</span>
              )}
            </span>
            <span className="flex h-6 items-center font-mono text-sm text-neutral-300">
              {pendingId === r.lrclib_id ? (
                <Loader2 className="size-4 animate-spin text-primary-300" aria-hidden />
              ) : (
                formatDuration(r.duration_ms)
              )}
            </span>
          </button>
        </li>
      ))}
    </ul>
  );
}
