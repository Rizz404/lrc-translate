import type {
  AIStats,
  StatsPeriod,
  AIReferenceRequest,
  AIReferenceResponse,
  AlignTrackResponse,
  ClearTranslationResponse,
  HealthResponse,
  ImportLrcRequest,
  LimitReason,
  Limits,
  Line,
  RevisionRun,
  ResetTrackResponse,
  RomanizeResponse,
  ScrapeTrackResponse,
  SearchResult,
  Track,
  TrackSummary,
  TranslateRequest,
  TranslateRun,
  TranslationLog,
  UpdateLineRequest,
} from "./types";
import { getOwnerKey } from "../utils/ownerKey";

// Relative by default so requests go through Vite's dev proxy (see vite.config.ts) —
// this keeps everything on one origin/port, handy when tunneling (ngrok, etc.).
const BASE_URL = import.meta.env.VITE_API_BASE_URL ?? "/api";

/** Non-2xx response; status lets the UI pick a translated message (utils/errorMessage.ts). */
export class ApiError extends Error {
  status: number;
  /** A code for an error the UI has its own words for. */
  reason?: string;
  /** Set when a daily limit refused the request, with when it resets. */
  limit?: { reason: LimitReason; retryAt: string };
  constructor(message: string, status: number, limit?: ApiError["limit"]) {
    super(message);
    this.status = status;
    this.limit = limit;
  }
}

// The owner key goes only where it matters: actions, and the limits.
async function request<T>(
  path: string,
  init?: RequestInit,
  ownerKey = init?.method === "POST" || path === "/limits" ? getOwnerKey() : "",
): Promise<T> {
  const res = await fetch(`${BASE_URL}${path}`, {
    ...init,
    headers: { "Content-Type": "application/json", ...(ownerKey && { "X-Owner-Key": ownerKey }) },
  });

  if (!res.ok) {
    const body = await res.json().catch(() => ({}));
    const limit = body.retry_at ? { reason: body.reason, retryAt: body.retry_at } : undefined;
    const error = new ApiError(body.error ?? `Request failed with status ${res.status}`, res.status, limit);
    error.reason = body.reason;
    throw error;
  }

  if (res.status === 204) {
    return undefined as T;
  }
  return res.json() as Promise<T>;
}

export const api = {
  /** Also reports translate_model — see HealthResponse. */
  health(): Promise<HealthResponse> {
    return request("/health");
  },

  /** Public totals of the AI requests. */
  aiStats(days: StatsPeriod): Promise<AIStats> {
    return request(`/ai-stats?days=${days}`);
  },

  /** What is left of today's AI limits. ownerKey tries a key before it is stored. */
  limits(ownerKey?: string): Promise<Limits> {
    return request("/limits", undefined, ownerKey);
  },

  search(title: string): Promise<SearchResult[]> {
    const params = new URLSearchParams({ title });
    return request(`/search?${params.toString()}`);
  },

  importTrack(lrclibId: number): Promise<Track> {
    return request("/tracks/import", {
      method: "POST",
      body: JSON.stringify({ lrclib_id: lrclibId }),
    });
  },

  /** Creates a track from LRC text the user already has. */
  importLrc(body: ImportLrcRequest): Promise<Track> {
    return request("/tracks/import-lrc", { method: "POST", body: JSON.stringify(body) });
  },

  listTracks(): Promise<TrackSummary[]> {
    return request("/tracks");
  },

  getTrack(id: string): Promise<Track> {
    return request(`/tracks/${id}`);
  },

  deleteTrack(id: string): Promise<void> {
    return request(`/tracks/${id}`, { method: "DELETE" });
  },

  updateLine(trackId: string, lineId: number, body: UpdateLineRequest): Promise<Line> {
    return request(`/tracks/${trackId}/lines/${lineId}`, {
      method: "PUT",
      body: JSON.stringify(body),
    });
  },

  revertLine(trackId: string, lineId: number): Promise<Line> {
    return request(`/tracks/${trackId}/lines/${lineId}/revert`, { method: "POST" });
  },

  /** Wipes translation/romanization/method progress on every line back to pristine. */
  resetTrack(trackId: string): Promise<ResetTrackResponse> {
    return request(`/tracks/${trackId}/reset`, { method: "POST" });
  },

  /** Starts a translation; follow it with translateRun. */
  startTranslation(trackId: string, body: TranslateRequest): Promise<TranslateRun> {
    return request(`/tracks/${trackId}/translate`, {
      method: "POST",
      body: JSON.stringify(body),
    });
  },

  /** The running or most recent translation, or null. */
  translateRun(trackId: string): Promise<TranslateRun | null> {
    return request(`/tracks/${trackId}/translate`);
  },

  /** Recent AI translation runs, newest first. */
  translationLogs(trackId: string): Promise<TranslationLog[]> {
    return request(`/tracks/${trackId}/translation-logs`);
  },

  /** Wipes translation (not lyric/timestamp) on the targeted lines — omit lineIds for all lines. */
  clearTranslation(trackId: string, lineIds?: number[]): Promise<ClearTranslationResponse> {
    return request(`/tracks/${trackId}/translate/clear`, {
      method: "POST",
      body: JSON.stringify({ line_ids: lineIds }),
    });
  },

  romanizeTrack(trackId: string): Promise<RomanizeResponse> {
    return request(`/tracks/${trackId}/romanize`, { method: "POST" });
  },

  /** Starts an AI romanization of the whole song; follow it with aiRomanizeRun. */
  startAiRomanization(trackId: string): Promise<TranslateRun> {
    return request(`/tracks/${trackId}/romanize/ai`, { method: "POST" });
  },

  /** The running or most recent AI romanization, or null. */
  aiRomanizeRun(trackId: string): Promise<TranslateRun | null> {
    return request(`/tracks/${trackId}/romanize/ai`);
  },

  /** Starts the revision assistant; follow it with revision. */
  startRevision(trackId: string, instruction: string): Promise<RevisionRun> {
    return request(`/tracks/${trackId}/revise`, { method: "POST", body: JSON.stringify({ instruction }) });
  },

  revision(trackId: string): Promise<RevisionRun | null> {
    return request(`/tracks/${trackId}/revise`);
  },

  /** Saves one proposal; fails with 409 when the line changed since. */
  acceptProposal(trackId: string, runId: string, lineId: number): Promise<Line> {
    return request(`/tracks/${trackId}/revise/${lineId}/accept`, {
      method: "POST",
      body: JSON.stringify({ run_id: runId }),
    });
  },

  rejectProposal(trackId: string, runId: string, lineId: number): Promise<void> {
    return request(`/tracks/${trackId}/revise/${lineId}/reject`, {
      method: "POST",
      body: JSON.stringify({ run_id: runId }),
    });
  },

  /** Omit sourceUrl to try auto-discovering a utatime.com page first. */
  scrapeTrack(trackId: string, sourceUrl?: string): Promise<ScrapeTrackResponse> {
    return request(`/tracks/${trackId}/scrape`, {
      method: "POST",
      body: sourceUrl ? JSON.stringify({ source_url: sourceUrl }) : undefined,
    });
  },

  /** language fills in a scrape source that came back with no auto-detected language (i.e. anything but utatime.com). */
  alignTrack(trackId: string, scrapeSourceId: number, language?: string): Promise<AlignTrackResponse> {
    return request(`/tracks/${trackId}/align`, {
      method: "POST",
      body: JSON.stringify({ scrape_source_id: scrapeSourceId, language }),
    });
  },

  /** Fetches a fresh MT reference translation per line (see Line.scrape_context.ai) — a same-language sanity check on a scrape-aligned translation for a reviewer who can't read the original lyric's language. Omit lineIds for every line. */
  aiReference(trackId: string, body: AIReferenceRequest): Promise<AIReferenceResponse> {
    return request(`/tracks/${trackId}/ai-reference`, {
      method: "POST",
      body: JSON.stringify(body),
    });
  },
};
