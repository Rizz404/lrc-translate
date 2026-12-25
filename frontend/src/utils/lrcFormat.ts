import type { Track } from "../api/types";

export interface LrcExportOptions {
  /** When true, emit a second line at the same timestamp with the translation. */
  includeTranslation: boolean;
  /** Wrap the translation line in "( )" — only relevant when includeTranslation is true. */
  wrapTranslationInParens: boolean;
}

// includeTranslation defaults to true: the whole point of this app is
// ending up with a translated LRC, so that shouldn't be something the user
// has to dig into an options panel to switch on (per user feedback).
export const DEFAULT_LRC_EXPORT_OPTIONS: LrcExportOptions = {
  includeTranslation: true,
  wrapTranslationInParens: true,
};

/**
 * Reads a typed timestamp the way the server does (lrc.ParseTimestamp), or
 * null. For edits that are exported before they are saved.
 */
export function parseTimestamp(value: string): { timestamp: string; time_ms: number } | null {
  let s = value.trim();
  if (s.startsWith("[") && s.endsWith("]")) s = s.slice(1, -1);
  const m = /^(\d{1,3}):([0-5]\d)(?:[.:](\d{1,3}))?$/.exec(s);
  if (!m) return null;
  const centis = (m[3] ?? "").padEnd(2, "0").slice(0, 2);
  return {
    timestamp: `[${String(Number(m[1])).padStart(2, "0")}:${m[2]}.${centis}]`,
    time_ms: Number(m[1]) * 60_000 + Number(m[2]) * 1000 + Number(centis) * 10,
  };
}

/**
 * Builds plain LRC text from a track's lines, purely client-side. This is
 * what makes "skip terjemahan -> copy/download langsung" instant with no
 * backend round-trip (see docs/decisions.md, ADR-004).
 *
 * Mirrors the format backend/internal/lrc/lrc.go parses: "[mm:ss.xx]text"
 * per line, sorted by time. The main lyric line is WYSIWYG with the editor:
 * `showRomanized` is the same store flag LineRow.tsx uses to switch between
 * original and romanized text (see store/editorStore.ts), so export always
 * matches whatever's currently shown/edited on screen — never both at once.
 * When `includeTranslation` is on, the translation is emitted as a second
 * line sharing the same timestamp (enhanced-LRC style, understood by
 * players like Musixmatch) right below the lyric line.
 */
export function trackToLrcText(
  track: Track,
  showRomanized: boolean,
  options: LrcExportOptions = DEFAULT_LRC_EXPORT_OPTIONS,
): string {
  const header = [`[ti:${track.title}]`];
  if (track.artist) header.push(`[ar:${track.artist}]`);
  if (track.album) header.push(`[al:${track.album}]`);

  const body: string[] = [];
  for (const line of [...track.lines].sort((a, b) => a.time_ms - b.time_ms)) {
    const lyric = showRomanized && line.romanized ? line.romanized : line.original;
    body.push(`${line.timestamp}${lyric}`);

    if (options.includeTranslation && line.translation) {
      const text = options.wrapTranslationInParens ? `(${line.translation})` : line.translation;
      body.push(`${line.timestamp}${text}`);
    }
  }

  return [...header, "", ...body].join("\n") + "\n";
}

export function lrcFileName(track: Track): string {
  const safe = (s: string) => s.replace(/[\\/:*?"<>|]/g, "").trim();
  return `${[track.artist, track.title].map(safe).filter(Boolean).join(" - ") || "lyrics"}.lrc`;
}
