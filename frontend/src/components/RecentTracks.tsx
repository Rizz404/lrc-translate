import { useState } from "react";
import { Link } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { History, X } from "lucide-react";
import { getRecentTracks, removeRecentTrack } from "../utils/recentTracks";

export function RecentTracks() {
  const { t } = useTranslation();
  const [tracks, setTracks] = useState(getRecentTracks);
  if (tracks.length === 0) return null;

  return (
    <section className="mt-10 w-full">
      <h2 className="mb-2 flex items-center gap-2 text-sm font-medium text-neutral-400">
        <History className="size-4" />
        {t("recent.title")}
      </h2>
      <ul className="flex flex-col gap-1.5">
        {tracks.map((track) => (
          <li
            key={track.id}
            className="flex items-center rounded-xl border border-neutral-800/80 bg-neutral-900/50 transition-colors hover:border-primary-500/40"
          >
            <Link to={`/track/${track.id}`} className="tap min-w-0 flex-1 content-center px-3.5 py-2.5">
              <span className="block truncate text-sm font-medium text-neutral-100">{track.title}</span>
              {track.artist && <span className="block truncate text-xs text-neutral-500">{track.artist}</span>}
            </Link>
            <button
              onClick={() => setTracks(removeRecentTrack(track.id))}
              aria-label={t("recent.remove", { title: track.title })}
              className="tap mr-2 inline-flex items-center justify-center rounded-md p-1.5 text-neutral-500 transition-colors hover:bg-neutral-800 hover:text-neutral-200"
            >
              <X className="size-4" />
            </button>
          </li>
        ))}
      </ul>
      <p className="mt-2 text-xs text-neutral-500">{t("recent.hint")}</p>
    </section>
  );
}
