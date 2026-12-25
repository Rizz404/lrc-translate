// Mirrors the JSON shapes returned by the Go backend (see
// backend/internal/httpapi/dto.go). Maintained by hand since frontend and
// backend are separate projects (npm vs Go module) — see
// docs/decisions.md (ADR-001).

export type Method = "none" | "mt" | "ai" | "scrape" | "manual";
export type TrackSource = "lrclib" | "manual";

/** translate_model is the first AI model the backend will try, or "" when translation is not set up. */
export interface HealthResponse {
  status: string;
  translate_model: string;
}

export interface SearchResult {
  lrclib_id: number;
  title: string;
  artist: string;
  album: string;
  duration_ms: number;
  instrumental: boolean;
  has_synced_lyrics: boolean;
}

/**
 * One field's (translation's or romanized's) raw scraped match plus its
 * immediate neighbors in the scraped source text, taken at align time.
 * Prev/next are "" when there's no neighbor on that side. See
 * backend/internal/align.Context — none of Align's heuristic strategies are
 * verified correct, so this lets the editor show what the scrape source
 * actually said around this point, for a quick sanity check against a
 * possible bad alignment guess.
 */
export interface LineScrapeContext {
  prev?: string;
  matched?: string;
  next?: string;
}

/** Bundles LineScrapeContext for both fields Align can independently populate on a line. */
export interface LineScrapeContexts {
  translation?: LineScrapeContext;
  romanized?: LineScrapeContext;
  /**
   * Machine-translated reference for this line's original text, requested
   * on demand via api.aiReference — always correctly positioned (a direct
   * MT call per line, not an alignment guess), so it's useful as a
   * same-language sanity check on `translation` even for a reviewer who
   * can't read the original lyric's language at all.
   */
  ai?: string;
}

export interface Line {
  id: number;
  line_index: number;
  time_ms: number;
  timestamp: string;
  original: string;
  romanized: string;
  /** "internal" (Kagome) | "ai" | "scrape" (e.g. utatime.com) | "manual" | "" (never romanized). */
  romanized_source: string;
  translation: string;
  /** Translation's language code (e.g. "en"), only set when translation came from a scrape source. */
  translation_lang?: string;
  method: Method;
  needs_review: boolean;
  /** Why the AI reviewer doubts the line; applies only while it still has `translation`. */
  review?: { reason: string; translation: string };
  /** Raw scraped neighborhood this line's scrape-derived text was matched from — undefined until scrape+align has touched this line at least once. */
  scrape_context?: LineScrapeContexts;
}

export interface Track {
  id: string;
  lrclib_id?: string;
  title: string;
  artist: string;
  album: string;
  duration_ms: number;
  language: string;
  source: TrackSource;
  lines: Line[];
}

export interface TrackSummary {
  id: string;
  title: string;
  artist: string;
  album: string;
  duration_ms: number;
  language: string;
  source: TrackSource;
}

export interface UpdateLineRequest {
  original?: string;
  romanized?: string;
  /** "[mm:ss.xx]"; the server sets time_ms from it. */
  timestamp?: string;
  translation?: string;
  /** false = reviewer confirmed the line as-is; method is kept. */
  needs_review?: boolean;
}

/** "original" = translate from the original lyric (default); "scrape" = chain off an already-scraped translation instead (see TranslatePanel.tsx). */
export type TranslateSource = "original" | "scrape";

export interface TranslateRequest {
  target_lang: string;
  line_ids?: number[];
  source?: TranslateSource;
  /** Optional style note for the AI. */
  instructions?: string;
}

/** Mirrors backend/internal/llmerr, plus "same_language" for lines that need no translation. */
export type FailureReason =
  | "not_configured"
  | "unavailable"
  | "timeout"
  | "rate_limited"
  | "auth"
  | "rejected"
  | "bad_response"
  | "canceled"
  | "other"
  | "same_language"
  | LimitReason;

/** This app's own daily limits, see GET /api/limits. */
export type LimitReason = "visitor_limit" | "server_limit";

export interface Limits {
  visitor: { used: number; limit: number };
  server: { used: number; limit: number };
  reset_at: string;
  /** Whether the server has an owner key, and whether the request's key is it. */
  owner_access: boolean;
  owner: boolean;
  /** Too many wrong keys were sent; none is accepted for a while. */
  key_locked: boolean;
  /** Where the server read the address. `address` is only filled in for the owner. */
  client: { source: string; address: string; public: boolean };
}

/** "failed" means the check for doubtful lines did not run, "limited" that a daily limit stopped it. */
export type ReviewState = "running" | "done" | "failed" | "limited";

/** A translation running on the server, or its result. It keeps running when the page is closed. */
export interface TranslateRun {
  /** The second AI request that marks doubtful lines, made after `status` is "finished". */
  review?: ReviewState;
  /** Lines a finished review doubted. */
  doubts?: number;
  id: string;
  status: "running" | "finished";
  /** The model being tried, or the last one tried. */
  model: string;
  elapsed_ms: number;
  target_lang: string;
  source: TranslateSource;
  instructions?: string;
  /** Translated lines as they are now; empty while running. */
  lines: Line[];
  failed?: { line_id: number; error: FailureReason }[];
  /** Lines kept because the user wrote their translation. */
  skipped_manual?: number;
  /** Lines edited while the AI was still working. */
  skipped_changed?: number;
  /** When a daily limit that stopped the run resets. */
  retry_at?: string;
}

export interface TranslationLog {
  id: number;
  created_at: string;
  target_lang: string;
  status: "success" | "partial" | "failed";
  model: string;
  /** Models that failed, in order. */
  attempts?: { model: string; reason: FailureReason }[];
  lines_total: number;
  lines_translated: number;
  lines_failed: number;
  duration_ms: number;
  /** How the check for doubtful lines ended; unset when there was nothing to check. */
  review?: ReviewState;
  doubts: number;
}

export interface ImportLrcRequest {
  lrc: string;
  /** Falls back to the [ti:] tag when empty. */
  title?: string;
  /** Falls back to the [ar:] tag when empty. */
  artist?: string;
}

export interface ClearTranslationRequest {
  line_ids?: number[];
}

export interface ClearTranslationResponse {
  lines: Line[];
}

export interface RomanizeResponse {
  lines: Line[];
  /** Lines left untouched because they already had a scrape-sourced or manually-edited romanization. */
  skipped_count?: number;
}

export interface ScrapeTrackResponse {
  scrape_source_id: number;
  resolved_url: string;
  raw_text: string;
  /** raw_text's language code, auto-detected only for utatime.com — empty for any other site. */
  language?: string;
  raw_romanized?: string;
  auto_discovered: boolean;
}

export interface AlignTrackResponse {
  lines: Line[];
  /** Lines whose translation was kept because the user wrote it. */
  skipped_manual?: number;
}

export interface AIReferenceRequest {
  target_lang: string;
  line_ids?: number[];
}

export interface AIReferenceResponse {
  lines: Line[];
  cache_hits: number;
  cache_misses: number;
  failed?: { line_id: number; error: string }[];
}

export interface ResetTrackResponse {
  lines: Line[];
}

/** A running or finished revision with the proposals nobody has decided on. */
export interface RevisionRun {
  id: string;
  status: "running" | "finished";
  model: string;
  instruction: string;
  proposals: Proposal[];
  error?: FailureReason;
  /** A limit stopped the model before it was done. */
  cut?: boolean;
  /** Set when that was a daily limit, with when it resets. */
  retry_at?: string;
}

export interface Proposal {
  line_id: number;
  timestamp: string;
  original: string;
  /** The translation the model read. */
  current: string;
  translation: string;
  reason: string;
}

/** Totals of one model. Tokens and cost cover token_requests and cost_requests only. */
export interface Usage {
  day?: string;
  model: string;
  requests: number;
  failures: number;
  fallbacks: number;
  duration_ms: number;
  token_requests: number;
  input_tokens: number;
  output_tokens: number;
  cost_requests: number;
  cost: number;
}

export type StatsPeriod = "7" | "30" | "all";

export interface AIStats {
  models: Usage[];
  /** Newest first. */
  days: Usage[];
}
