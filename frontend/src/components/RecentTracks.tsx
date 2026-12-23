import { useState } from "react";
import { Link } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { X } from "lucide-react";
import { getRecentTracks, removeRecentTrack } from "../utils/recentTracks";

export function RecentTracks() {
  const { t } = useTranslation();
  const [tracks, setTracks] = useState(getRecentTracks);
  if (tracks.length === 0) return null;

  return (
    <section className="mt-14">
      <h2 className="text-lg font-semibold text-neutral-100">{t("recent.title")}</h2>
      <p className="mt-1 text-sm text-neutral-300">{t("recent.hint")}</p>
      <ul className="mt-3 divide-y divide-neutral-800">
        {tracks.map((track) => (
          <li key={track.id} className="flex items-center gap-2">
            <Link
              to={`/track/${track.id}`}
              className="-ml-3.5 min-h-11 min-w-0 flex-1 content-center rounded-2xl px-3.5 py-3 transition-colors hover:bg-neutral-800/50"
            >
              <span className="block break-words text-lg leading-snug font-medium text-neutral-100">{track.title}</span>
              {track.artist && <span className="block break-words text-sm text-neutral-300">{track.artist}</span>}
            </Link>
            <button
              onClick={() => setTracks(removeRecentTrack(track.id))}
              aria-label={t("recent.remove", { title: track.title })}
              className="-mr-3 inline-flex size-11 shrink-0 items-center justify-center rounded-xl text-neutral-400 transition-colors hover:bg-neutral-800 hover:text-neutral-100"
            >
              <X className="size-4" />
            </button>
          </li>
        ))}
      </ul>
    </section>
  );
}
