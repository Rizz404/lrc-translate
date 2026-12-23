import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { Link, useNavigate } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { Loader2, Search } from "lucide-react";
import type { SearchResult } from "../api/types";
import { api } from "../api/client";
import { LanguageSwitcher } from "../components/LanguageSwitcher";
import { LrcImportPanel } from "../components/LrcImportPanel";
import { RecentTracks } from "../components/RecentTracks";
import { SongCandidateList } from "../components/SongCandidateList";
import { errorMessage } from "../utils/errorMessage";
import { useSearchStore } from "../store/searchStore";
import { BTN_TEXT, toggleOption } from "../utils/ui";

const SEARCH_DEBOUNCE_MS = 400;
const MIN_QUERY_LENGTH = 2;
// On a phone, focusing would open the keyboard over the recent songs.
const AUTO_FOCUS = window.matchMedia("(pointer: fine)").matches;

// Trims and collapses internal whitespace runs (stray double spaces, tabs)
// down to one — a query like "naruto  shippuden" or " naruto" otherwise
// comes back with zero LRCLIB results even though the clean version
// matches. Mirrors backend/internal/httpapi/search_handler.go normalizeQuery
// as defense in depth (this is also enforced server-side).
function normalizeQuery(s: string): string {
  return s.trim().replace(/\s+/g, " ");
}

export function SearchPage() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const title = useSearchStore((s) => s.title);
  const setTitle = useSearchStore((s) => s.setTitle);
  const results = useSearchStore((s) => s.results);
  const setResults = useSearchStore((s) => s.setResults);
  const mode = useSearchStore((s) => s.mode);
  const setMode = useSearchStore((s) => s.setMode);
  const [importingId, setImportingId] = useState<number | null>(null);

  const searchMutation = useMutation({
    mutationFn: (query: string) => api.search(query),
    onSuccess: setResults,
  });
  const searchMutationRef = useRef(searchMutation);
  searchMutationRef.current = searchMutation;

  // Restore the scroll position the user was at before they navigated away
  // to the editor — runs before paint so there's no visible jump back to
  // the top first. Only on mount: this must not re-fire on every re-render
  // (e.g. as results come back), or it'd fight the user's own scrolling.
  useLayoutEffect(() => {
    window.scrollTo(0, useSearchStore.getState().scrollY);
  }, []);

  // Auto-search as the user types, debounced so we don't hit the API on every keystroke.
  useEffect(() => {
    const query = normalizeQuery(title);
    if (query.length < MIN_QUERY_LENGTH) {
      setResults(null);
      return;
    }

    const timer = setTimeout(() => {
      searchMutationRef.current.mutate(query);
    }, SEARCH_DEBOUNCE_MS);

    return () => clearTimeout(timer);
  }, [title, setResults]);

  const importMutation = useMutation({
    mutationFn: (lrclibId: number) => api.importTrack(lrclibId),
    onSuccess: (track) => navigate(`/track/${track.id}`),
    onSettled: () => setImportingId(null),
  });

  function handleSelect(result: SearchResult) {
    // Snapshot scroll position now, before the import round-trip — restored
    // in the useLayoutEffect above whenever the user comes back here.
    useSearchStore.getState().setScrollY(window.scrollY);
    setImportingId(result.lrclib_id);
    importMutation.mutate(result.lrclib_id);
  }

  return (
    <div className="mx-auto flex min-h-svh max-w-2xl flex-col px-6 pt-14 lg:pt-24">
      <header>
        <h1 className="text-[2.125rem] leading-[1.15] font-bold tracking-tight text-neutral-100 lg:text-5xl">
          LRC Translate
        </h1>
        <p className="mt-3 max-w-md text-pretty text-neutral-300">{t("search.tagline")}</p>
      </header>

      <main className="mt-8 lg:mt-12">
        <div role="group" aria-label={t("search.modeLabel")} className="-mx-2.5 mb-3 flex">
          {(["search", "paste"] as const).map((option) => (
            <button
              key={option}
              onClick={() => setMode(option)}
              aria-pressed={mode === option}
              className={`${toggleOption(mode === option)} text-base!`}
            >
              {t(option === "search" ? "search.modeSearch" : "search.modePaste")}
            </button>
          ))}
        </div>

        {/* Hidden rather than unmounted, so switching tabs keeps the pasted text. */}
        <div hidden={mode !== "paste"}>
          <LrcImportPanel />
        </div>

        {mode === "search" && (
          <>
            <form
              role="search"
              onSubmit={(e) => {
                e.preventDefault();
                // Enter triggers an immediate search, bypassing the debounce.
                const query = normalizeQuery(title);
                if (query.length >= MIN_QUERY_LENGTH) searchMutation.mutate(query);
              }}
              className="relative"
            >
              <Search
                aria-hidden
                className="pointer-events-none absolute top-1/2 left-4 size-5 -translate-y-1/2 text-neutral-300"
              />
              <input
                type="search"
                enterKeyHint="search"
                autoFocus={AUTO_FOCUS}
                aria-label={t("search.label")}
                placeholder={t("search.placeholder")}
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                className="keep-size h-14 w-full rounded-2xl border border-neutral-700 bg-neutral-950/50 pr-12 pl-12 text-lg text-neutral-100 outline-none transition-colors placeholder:text-neutral-400 hover:border-neutral-600 focus:border-primary-400 focus:ring-2 focus:ring-primary-400/40"
              />
              {searchMutation.isPending && (
                <Loader2
                  aria-hidden
                  className="pointer-events-none absolute top-1/2 right-4 size-5 -translate-y-1/2 animate-spin text-primary-300"
                />
              )}
            </form>

            {(searchMutation.isError || importMutation.isError) && (
              <p role="alert" className="mt-4 text-sm text-danger-300">
                {errorMessage(importMutation.error ?? searchMutation.error, t)}
              </p>
            )}

            {results && (
              <div className="mt-4">
                <SongCandidateList results={results} onSelect={handleSelect} pendingId={importingId} />
              </div>
            )}
          </>
        )}

        {(mode === "paste" || !results) && <RecentTracks />}
      </main>

      <footer className="mt-auto flex flex-wrap items-center justify-between gap-x-4 pt-16 pb-6">
        <LanguageSwitcher />
        <Link to="/stats" className={`${BTN_TEXT} -mr-3 px-3!`}>
          {t("stats.title")}
        </Link>
      </footer>
    </div>
  );
}
