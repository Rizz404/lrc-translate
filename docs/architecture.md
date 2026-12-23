# Architecture

How the app is put together today. The reasons are in [decisions](decisions.md); settings and endpoints are in the [README](../README.md).

## Overview

```mermaid
flowchart LR
    B[Browser: React SPA] -->|/api| G[Go server: Gin]
    G --> D[(SQLite)]
    G --> L[LRCLIB]
    G --> T[One translation provider]
    G --> W[Lyric pages]
    P[Prometheus] -->|separate port| G
```

In production, one container runs the Go server, which also serves the built frontend. Unknown paths outside `/api/` return `index.html` so client-side routes survive a refresh. In development, Vite serves the frontend and proxies `/api`.

There are no accounts. A track's URL contains a random UUID, and anyone with the URL can edit the track.

## Backend

Entry point: [`cmd/server/main.go`](../backend/cmd/server/main.go). It loads settings, opens the database, picks the translation provider, loads the Japanese dictionary, and starts the server.

| Package | Responsibility |
| --- | --- |
| `config` | Environment variables and defaults |
| `db` | Models, connection, automatic migration |
| `httpapi` | Routes, handlers, request and response shapes |
| `lrclib` | LRCLIB search and fetch |
| `lrc` | Parsing and formatting LRC text |
| `localllm`, `gemini`, `libretranslate` | Translation providers behind the `Translator` interface |
| `llmprompt` | Prompt and response parsing shared by both LLM providers |
| `romanize` | Japanese to romaji with Kagome |
| `scrape` | `robots.txt` check, page fetch, text extraction, utatime.com parser |
| `align` | Matching scraped lines to track lines |
| `observability` | Prometheus metrics |

`lrc` and `align` do no I/O, so they can be tested without a network or database.

## Frontend

| Part | Responsibility |
| --- | --- |
| `pages/` | Search and editor screens |
| `components/` | Line editor, review navigator, and panels for translate, romanize, scrape, and export |
| `store/editorStore.ts` | The open track and the original/romaji switch |
| `store/searchStore.ts` | Search text, results, and scroll position, kept while navigating |
| `api/` | Fetch wrapper and hand-written types that mirror `httpapi/dto.go` |
| `i18n/` | English and Indonesian text; Indonesian is the fallback |
| `utils/lrcFormat.ts` | Builds the exported LRC text |

TanStack Query loads data and runs mutations. Once loaded, the track lives in the editor store, and mutation responses patch it line by line. Refetching on focus and reconnect is off because it would reset the editor.

## Data model

| Table | Contents |
| --- | --- |
| `tracks` | Song metadata, detected language, and the raw LRC as imported |
| `lines` | One row per timestamp: original, romanized, translation, and review state |
| `scrape_sources` | Raw text fetched from a lyric page |
| `translation_caches` | Single-line translation results; only used by the disabled AI-reference feature |

The schema is migrated automatically at startup with GORM `AutoMigrate`.

### Line provenance

`method` records where the translation came from:

| Value | Source |
| --- | --- |
| `none` | No translation |
| `mt` | LibreTranslate |
| `ai` | Gemini or local LLM |
| `scrape` | Published translation, aligned automatically |
| `manual` | Edited by the user |

`romanized_source` does the same for romanization: `internal` (Kagome), `scrape`, or `manual`. Automatic romanization skips the last two.

`needs_review` marks text nobody has confirmed:

- **Set** by translate, align, and revert.
- **Cleared** by editing the translation, confirming the line, clearing translations, or resetting the track.

The first manual edit stores the previous translation in the `suggested_*` fields, which is what Revert restores.

## Main flows

### Import

The server fetches the chosen LRCLIB entry, parses its LRC, guesses whether the lyrics are Japanese, and saves a new track. A source line with several timestamps becomes several lines. Importing the same song twice creates two independent tracks.

### Translate

1. Load the track and pick the source text: the original lyric, or an imported translation where one exists.
2. Skip lines already in the target language.
3. Group lines by source language, usually one group, and send each group as a single request.
4. Save each result as `mt` or `ai` and flag it for review.

LLM providers must return a JSON array with exactly one entry per line. A different count is rejected and retried, because there is no safe way to guess which line is missing.

### Scrape and align

1. **Scrape** checks `robots.txt`, fetches the page, and stores its raw text. utatime.com has a dedicated parser that also reads romaji; other pages use generic text extraction, and the user supplies the language.
2. **Align** maps that text onto the track using the first strategy that fits:
   1. same length with blank lines in the same places: one to one;
   2. same number of non-blank lines as track lines: one to one;
   3. same number of blocks: block by block;
   4. otherwise: proportional.

Every aligned line is flagged for review.

### Save and export

Translations save 800 ms after typing stops; lyrics and timestamps save when the field loses focus. Export runs entirely in the browser from the editor state.

## External calls

| Service | Timeout | Attempts |
| --- | --- | --- |
| LRCLIB | 10 s | 1 |
| Lyric pages | 15 s | 1 |
| LibreTranslate | 30 s | 3 |
| Gemini | 30 s | 4 |
| Local LLM | 15 min per song | 3 |

Translation providers retry on rate limits, server errors, and network failures.

## Disabled code

The AI reference endpoint and the `ScrapeReference` component are kept but not reachable. See [ADR-008](decisions.md#adr-008-scraping-is-the-last-resort).

## Constraints

- One server process with one SQLite file. Running several replicas is not supported.
- Saving is last-write-wins; there is no conflict detection.
- Known defects are listed in the [roadmap](roadmap.md).
