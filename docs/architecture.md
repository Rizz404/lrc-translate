# Architecture

How the app is put together today. The reasons are in [decisions](decisions.md); settings and endpoints are in the [README](../README.md).

## Overview

```mermaid
flowchart LR
    B[Browser: React SPA] -->|/api| G[Go server: Gin]
    G --> D[(SQLite: songs)]
    G --> H[(SQLite: translation history)]
    G --> L[LRCLIB]
    G --> T[AI providers, in order]
    G --> W[Lyric pages]
    P[Prometheus] -->|separate port| G
```

In production, one container runs the Go server, which also serves the built frontend. Unknown paths outside `/api/` return `index.html` so client-side routes survive a refresh. In development, Vite serves the frontend and proxies `/api`.

There are no accounts. A track's URL contains a random UUID, and anyone with the URL can edit the track. Listing and deleting tracks need the owner key ([ADR-029](decisions.md#adr-029-only-the-owner-lists-and-deletes-tracks)).

## Backend

Entry point: [`cmd/server/main.go`](../backend/cmd/server/main.go). It loads settings, opens the database, lists the AI providers, loads the Japanese dictionary, and starts the server.

| Package | Responsibility |
| --- | --- |
| `config` | Environment variables and defaults |
| `db` | Models, connection, automatic migration |
| `httpapi` | Routes, handlers, request and response shapes |
| `lrclib` | LRCLIB search and fetch |
| `lrc` | Parsing and formatting LRC text |
| `openaicompat` | Client for any OpenAI-compatible AI server |
| `retrieval` | Finds approved corrections of similar lines |
| `revise` | The revision assistant's tools and limits |
| `gemini` | Gemini's own API, only for the deprecated `GEMINI_*` settings |
| `llmprompt` | Prompt and response parsing shared by both providers |
| `llmerr` | Turns provider failures into short reason codes |
| `quota` | Daily limits on AI requests, counted as each request is sent |
| `romanize` | Japanese to romaji with Kagome |
| `scrape` | `robots.txt` check, page fetch, text extraction, utatime.com parser |
| `align` | Matching scraped lines to track lines |
| `aiusage` | Counts the tokens and cost of the requests of one job |
| `observability` | Prometheus metrics |

`lrc` and `align` do no I/O, so they can be tested without a network or database.

## Frontend

| Part | Responsibility |
| --- | --- |
| `pages/` | Search, editor, and AI monitoring screens |
| `components/` | Line editor, review navigator, LRC import, recent songs, translation history, and panels for translate, romanize, scrape, and export |
| `store/editorStore.ts` | The open track and the original/romaji switch |
| `store/searchStore.ts` | Search text, results, and scroll position, kept while navigating |
| `api/` | Fetch wrapper and hand-written types that mirror `httpapi/dto.go` |
| `i18n/` | English and Indonesian text; Indonesian is the fallback |
| `utils/lrcFormat.ts` | Builds the exported LRC text |
| `utils/recentTracks.ts` | Recently opened tracks, in `localStorage` only |

TanStack Query loads data and runs mutations. Once loaded, the track lives in the editor store, and mutation responses patch it line by line. Refetching on focus and reconnect is off because it would reset the editor.

## Data model

| Table | Contents |
| --- | --- |
| `tracks` | Song metadata, source (LRCLIB or pasted), detected language, and the raw LRC as imported |
| `lines` | One row per timestamp: original, romanized, translation, and review state |
| `scrape_sources` | Raw text fetched from a lyric page |
| `translation_caches` | Single-line translation results; only used by the disabled AI-reference feature |
| `approved_corrections` | Corrections the owner approved, with their vectors, in the same file as `translation_logs` |
| `ai_usages` | Totals per model and day for the monitoring page, in the same file as `translation_logs` |
| `line_reviews` | The AI reviewer's doubts, in the same file as `translation_logs` |
| `ai_quota`, `ai_quota_salts` | Today's AI request counts by hashed visitor, in the same file as `translation_logs` ([ADR-028](decisions.md#adr-028-limit-ai-requests-where-they-are-sent)) |
| `translation_logs` | The last 20 AI translation runs of each track, with a reason code, never the raw error. Lives in its own file, `translation-logs.sqlite` ([ADR-020](decisions.md#adr-020-keep-the-translation-history-in-its-own-sqlite-file)) |

Both files are migrated automatically at startup with GORM `AutoMigrate`. Changing the schema of the main file needs operator work in production, see [Operations](operations.md#release).

### Line provenance

`method` records where the translation came from:

| Value | Source |
| --- | --- |
| `none` | No translation |
| `mt` | LibreTranslate, removed; only older data has it |
| `ai` | AI translation |
| `scrape` | Published translation, aligned automatically |
| `manual` | Edited by the user |

`romanized_source` does the same for romanization: `internal` (Kagome), `ai`, `scrape`, or `manual`. Automatic and AI romanization skip the last two.

AI romanization sends every lyric line in one request, in the background like a translation, with the same model fallback. It writes nothing unless the answer has one line of romaji for every line sent, and it skips a line edited meanwhile.

`needs_review` marks text nobody has confirmed:

- **Set** by translate, align, and revert.
- **Cleared** by editing the translation, confirming the line, clearing translations, or resetting the track.

The first manual edit stores the previous translation in the `suggested_*` fields, which is what Revert restores.

## Main flows

### Import

The LRC comes from the chosen LRCLIB entry, or from text the user pasted or uploaded (at most 200 KB and 500 lines). The server parses it, applies `[offset:]`, removes per-word tags, guesses whether the lyrics are Japanese, and saves a new track. The guess reads the whole song: it is Japanese when at least a tenth of its kana and Han characters are kana. For pasted text, title and artist come from the form, then from `[ti:]` and `[ar:]`. A source line with several timestamps becomes several lines. Importing the same song twice creates two independent tracks.

"Create & translate" hands the chosen language to the editor in memory, so a refresh never starts the translation again.

### Translate

Starting a translation returns at once, or is refused when a daily limit is used up. The work continues in the background, and the editor asks for its state every two seconds.

1. Load the track and pick the source text: the original lyric, or an imported translation where one exists.
2. Skip lines the user translated by hand, and lines already in the target language.
3. Group lines by source language, usually one group, and send each group as a single request. The song title and artist go along, quoted as context; an unknown one is left out.
   When retrieval is on, approved corrections of similar lines are added as examples; if that fails, translate without them.
4. If a model fails, send the same request to the next one. An unreachable server or rejected key skips that server's other models.
5. Save each result as `ai` and flag it for review, but only if the line has not changed since step 1.
6. Record the run in the history file, with every model that failed. A failure here is only logged.
7. Report the translation as finished, then ask which of the saved lines are doubtful ([ADR-026](decisions.md#adr-026-the-ai-reviewer-only-marks-lines)), and add the outcome to the run in the history.

A failing model is not an HTTP error: the result lists the failed lines with a reason code, and the user can retry just those. Results are kept in memory for an hour, one per track ([ADR-021](decisions.md#adr-021-translate-in-the-background)).

Models must return a JSON array with exactly one entry per line. A different count is rejected, because there is no safe way to guess which line is missing. A user's style instructions are quoted in the prompt and rank below this format.

### Revise

The revision assistant sends the user's request with three tools: read lines, search lines, and propose a change ([ADR-027](decisions.md#adr-027-the-revision-assistant-proposes-a-person-saves)). The model's proposals stay in memory until the user accepts or rejects each line. Accepting writes the line only if it has not changed since the model read it.

### Scrape and align

1. **Scrape** fetches the page from a public web server only, checking `robots.txt` for every address on the way, and stores its raw text ([ADR-030](decisions.md#adr-030-fetch-only-public-web-pages)). utatime.com has a dedicated parser that also reads romaji; other pages use generic text extraction, and the user supplies the language.
2. **Align** maps that text onto the track using the first strategy that fits. A gap is a line without a letter or digit, and never receives text.
   1. same length with gaps in the same places: one to one;
   2. as many lines of text as the track has lines with words, or lines in total: in order onto the lines with words, leaving the rest of the text unused;
   3. same number of blocks: block by block;
   4. otherwise: proportional.

Every aligned line is flagged for review. Translations the user wrote by hand are kept.

### Save and export

Translations save 800 ms after typing stops. Leaving a field, line, or page saves whatever is still pending. Export runs entirely in the browser from the editor state. A line's time is always read from its timestamp ([ADR-031](decisions.md#adr-031-the-timestamp-decides-a-lines-time)).

## External calls

| Service | Timeout | Attempts |
| --- | --- | --- |
| LRCLIB | 10 s | 1 |
| Lyric pages | 15 s each, 30 s for one import | 1 |
| AI model | Its share of 10 min per translation | 1, or 3 for the last model |

Each model gets an equal share of the time left ([ADR-018](decisions.md#adr-018-one-ordered-list-of-openai-compatible-providers)). Only the last model is retried, on rate limits, server errors, network failures, and unusable answers.

## Disabled code

The AI reference endpoint and the `ScrapeReference` component are kept but not reachable. See [ADR-008](decisions.md#adr-008-scraping-is-the-last-resort).

## Constraints

- One server process with its two SQLite files. Running translations live in its memory, so a restart ends them. Running several replicas is not supported.
- Each request writes only the columns it changes, and long actions skip lines edited meanwhile. Two edits of the same field are still last-write-wins.
- A change to many lines is one transaction, opened only to write, after any AI or network call.
- Known defects are listed in the [roadmap](roadmap.md).
