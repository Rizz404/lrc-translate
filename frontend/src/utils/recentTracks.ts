/**
 * Tracks opened in this browser. Kept in localStorage because there are no
 * accounts, and a public list on the server would expose everyone's tracks.
 */
export interface RecentTrack {
  id: string;
  title: string;
  artist: string;
}

const KEY = "lrc-translate:recent";
const MAX_RECENT = 10;

export function getRecentTracks(): RecentTrack[] {
  try {
    const parsed: unknown = JSON.parse(localStorage.getItem(KEY) ?? "[]");
    if (!Array.isArray(parsed)) return [];
    return parsed.filter((t): t is RecentTrack => typeof t?.id === "string" && typeof t?.title === "string");
  } catch {
    return []; // storage blocked or corrupted: the list is only a convenience
  }
}

function save(tracks: RecentTrack[]): RecentTrack[] {
  try {
    localStorage.setItem(KEY, JSON.stringify(tracks));
  } catch {
    // see getRecentTracks
  }
  return tracks;
}

export function addRecentTrack({ id, title, artist }: RecentTrack) {
  save([{ id, title, artist }, ...getRecentTracks().filter((t) => t.id !== id)].slice(0, MAX_RECENT));
}

export function removeRecentTrack(id: string): RecentTrack[] {
  return save(getRecentTracks().filter((t) => t.id !== id));
}
