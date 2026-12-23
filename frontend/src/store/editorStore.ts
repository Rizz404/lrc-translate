import { create } from "zustand";
import type { Track } from "../api/types";

interface TranslateRequest {
  trackId: string;
  targetLang: string;
  instructions: string;
}

/** Text on screen that differs from the saved line. */
export type LineDraft = Partial<Pick<Track["lines"][number], "original" | "romanized" | "timestamp" | "translation">>;

interface EditorState {
  track: Track | null;
  setTrack: (track: Track | null) => void;
  /** Optimistically patch one line's fields in local state (before/without waiting for the PUT response). */
  patchLine: (lineId: number, patch: Partial<Track["lines"][number]>) => void;
  /**
   * Whether the editor (and LRC export) shows/edits `romanized` instead of
   * `original` as the main lyric text. Flips to true automatically once
   * Romanize succeeds (see Romanize.tsx); the user can flip it back.
   * Resets whenever a track is (re)loaded.
   */
  showRomanized: boolean;
  setShowRomanized: (show: boolean) => void;
  /**
   * Unsaved edits by line ID, so an export matches the screen. Kept apart from
   * `track`, which holds what the server has: a failed save must stay visible
   * as a difference to be sent again.
   */
  drafts: Record<number, LineDraft>;
  setDraft: (lineId: number, draft: LineDraft) => void;
  /**
   * A translation to start as soon as the editor opens this track. Memory
   * only, so refreshing the page never starts it again.
   */
  translateRequest: TranslateRequest | null;
  requestTranslate: (request: TranslateRequest | null) => void;
}

export const useEditorStore = create<EditorState>((set) => ({
  track: null,
  setTrack: (track) => set({ track, showRomanized: false, drafts: {} }),
  patchLine: (lineId, patch) =>
    set((state) => {
      if (!state.track) return state;
      return {
        track: {
          ...state.track,
          lines: state.track.lines.map((l) => (l.id === lineId ? { ...l, ...patch } : l)),
        },
      };
    }),
  showRomanized: false,
  setShowRomanized: (show) => set({ showRomanized: show }),
  drafts: {},
  setDraft: (lineId, draft) =>
    set((state) => {
      const isEmpty = Object.keys(draft).length === 0;
      if (isEmpty && !state.drafts[lineId]) return state;
      const drafts = { ...state.drafts };
      if (isEmpty) delete drafts[lineId];
      else drafts[lineId] = draft;
      return { drafts };
    }),
  translateRequest: null,
  requestTranslate: (translateRequest) => set({ translateRequest }),
}));
