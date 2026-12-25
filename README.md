# LRC Translate

Web application for building multi-line synced lyrics (`.lrc`). It takes
time-synced lyrics from [LRCLIB](https://lrclib.net) or your own LRC, translates
them with AI, lets you edit lines and timestamps, adds Japanese romanization, and
exports the result as an LRC file.

## Features

- Search LRCLIB and import a synced track, or paste or upload your own LRC.
- Reopen recent songs, remembered only in your browser.
- Edit original lyrics, translations, romanization, and timestamps per line,
  with per-line revert and full track reset.
- Translate a whole song with a local OpenAI-compatible LLM, with Google Gemini
  as the fallback. Add optional style instructions, retry failed lines, and see
  the history of each run. Lines you edited are never overwritten.
- Ask the AI to revise the translation in plain words, then accept or reject
  each proposed line. The models need tool calling.
- A second AI pass marks doubtful lines, so you can check those first. It never
  changes text.
- Romanize Japanese lyrics with the Kagome tokenizer.
- Advanced: import published translations from external lyric pages and align
  them to the track. Imported lines are always marked for review.
- Daily limits on AI requests, per visitor and for the whole server, with an
  optional owner key.
- Copy or download the result as `.lrc`.
- A public AI monitoring page at `/stats` with totals only.
- English and Indonesian user interface.

## Documentation

Product requirements, roadmap, architecture, decisions, and guides for
development and operations are in [`docs/`](docs/README.md).

## Architecture

```text
Browser (React SPA)
   │  /api/*
   ▼
Go backend (Gin) ── SQLite (tracks, lines, scraped text)
   ├─ LRCLIB API                      lyrics search and import
   ├─ AI providers, in order          translation
   ├─ Kagome                          romanization
   └─ External lyric pages            scrape and align
```

In production a single container image runs the Go server, which also serves
the built frontend (`STATIC_DIR`) with an SPA fallback. Prometheus metrics are
served on a separate, unpublished listener when `METRICS_ADDR` is set.

### AI providers

Translation uses AI only, through any server with an OpenAI-compatible API:
a gateway such as OmniRoute, a local server such as LM Studio or Ollama, or a
cloud provider such as Gemini. Up to five providers can be set, each with its
own list of models:

```sh
AI_1_NAME=omniroute
AI_1_URL=https://omniroute.example.com/v1
AI_1_API_KEY=...
AI_1_MODELS=main-model,backup-model

AI_2_NAME=gemini
AI_2_URL=https://generativelanguage.googleapis.com/v1beta/openai
AI_2_API_KEY=...
AI_2_MODELS=gemini-3.5-flash-lite
```

A failing model moves on to the next model of the same provider, and an
unreachable server or rejected key to the next provider. Lyrics, song titles, and
artists may be sent to every provider listed. With none configured, search, editing, and export still
work.

Translations run on the server in the background, so they continue when the
page is closed. One translation ends after `TRANSLATE_TIMEOUT`.

See [Architecture](docs/architecture.md) for the data model and the translate,
scrape, and align flows.

## Technology Stack

| Layer | Technology |
| --- | --- |
| Backend | Go, Gin, GORM with `glebarez/sqlite` (pure Go), goquery, Kagome, `robotstxt`, Prometheus client |
| Frontend | React 19, TypeScript, Vite, Tailwind CSS 4, TanStack Query, Zustand, React Router, i18next, Motion |
| Tooling | Air (backend live reload), Oxlint, `concurrently` |
| Runtime | Single Alpine image, non-root user (UID 10001) |

## Repository Structure

```text
backend/
  cmd/server/          Entry point and provider selection
  internal/
    httpapi/           HTTP handlers and router
    db/                Database setup and models
    lrc/ lrclib/       LRC parsing and LRCLIB client
    openaicompat/ gemini/ llmprompt/ llmerr/   AI translation
    romanize/          Japanese romanization
    scrape/ align/     Lyric page scraping and alignment
    observability/     Prometheus metrics
frontend/src/          React application (pages, components, stores, i18n)
Dockerfile             Multi-stage build of frontend and backend
docker-compose.yml     Standalone stack
compose.staging.yaml   Managed staging deployment
compose.production.yaml Managed production deployment
deploy/smoke.env       Environment for container smoke tests
docs/                  Product, architecture, development, and operations docs
```

## Prerequisites

- Go 1.26.5 or later (CI uses 1.27.5)
- Node.js with npm (CI uses 26.13.1)
- [Air](https://github.com/air-verse/air) for `npm run dev` at the repository root
- Docker or Podman for the standalone stack

## Local Development

### Configure

```sh
cp backend/.env.example backend/.env
cp frontend/.env.example frontend/.env
```

The Vite dev server proxies `/api` to `http://localhost:8500`. Set `PORT=8500`
in `backend/.env`, or set `VITE_API_BASE_URL` in `frontend/.env` to point at a
different backend address.

To translate, set `AI_1_URL` and `AI_1_MODELS` in `backend/.env`.

### Run

Backend and frontend together, with live reload:

```sh
npm install
npm --prefix frontend install
npm run dev
```

Or run them separately:

```sh
cd backend
go run ./cmd/server
```

```sh
cd frontend
npm install
npm run dev
```

The frontend runs on `http://localhost:5173`. The SQLite database is created
at `backend/data/db.sqlite`.

## Configuration

The backend reads environment variables and, in local development,
`backend/.env`.

| Variable | Default | Description |
| --- | --- | --- |
| `PORT` | `8080` | HTTP port |
| `DB_DRIVER` | `sqlite` | Database driver (only `sqlite` is supported) |
| `DB_DSN` | `data/db.sqlite` | SQLite database path |
| `LRCLIB_BASE_URL` | `https://lrclib.net/api` | LRCLIB API base URL |
| `AI_n_URL` | empty | Base URL of provider `n` (1 to 5), including `/v1` where used |
| `AI_n_MODELS` | empty | Comma-separated model IDs, tried in order |
| `AI_n_API_KEY` | empty | Bearer token, if the server requires one |
| `AI_n_NAME` | `ai-n` | Label for the server log |
| `EMBED_URL` | empty (off) | OpenAI-compatible embeddings server, for [approved corrections](docs/operations.md#approved-corrections) |
| `EMBED_MODEL` | empty | Embedding model ID |
| `EMBED_API_KEY` | empty | Bearer token for it, if required |
| `TRANSLATE_TIMEOUT` | `10m` | Time limit for one translation, shared by all models |
| `AI_LIMIT_PER_VISITOR` | `60` | AI requests a visitor can send per UTC day |
| `AI_LIMIT_PER_DAY` | `300` | AI requests the whole server sends per UTC day |
| `CLIENT_IP_HEADER` | empty (connection) | Header with the visitor's address, set by a trusted proxy, see [Operations](docs/operations.md#usage-limits) |
| `CLIENT_IP_HOPS` | `1` | Which address from the right of that header |
| `OWNER_KEY` | empty (off) | Secret of 16+ characters that lifts the limit per visitor, and is needed to list or delete tracks |
| `ALLOWED_ORIGIN` | `http://localhost:5173` | CORS origin for cross-origin API use |
| `STATIC_DIR` | empty | Directory of the built frontend to serve |
| `METRICS_ADDR` | empty (disabled) | Metrics listener address, for example `:9091` |

`LOCAL_LLM_*`, `GEMINI_*`, and `TRANSLATE_PROVIDER` are deprecated. They are
read only when no `AI_n_*` setting is present.

The Compose files do not pass the `EMBED_*` settings on. To use them in a
container, add them to the `environment` of the Compose file you run.

The standalone Compose stack also reads `APP_PORT` from the root `.env`. See
[`.env.example`](.env.example).

Never commit API keys. `.env` files are ignored by Git and excluded from the
Docker build context.

## API

All endpoints are under `/api`. The owner key is sent in the `X-Owner-Key` header.

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/health` | Health status and first AI model. 503 when the main database cannot be read |
| `GET` | `/limits` | What is left of today's AI limits |
| `GET` | `/ai-stats` | Public AI totals per model and day, `?days=7`, `30`, or `all` |
| `GET` | `/search` | Search LRCLIB |
| `GET` | `/tracks` | List saved tracks. Needs the owner key |
| `POST` | `/tracks/import` | Import a track from LRCLIB |
| `POST` | `/tracks/import-lrc` | Create a track from LRC text (200 KB, 500 lines) |
| `GET`, `PUT` | `/tracks/:id` | Read or update a track |
| `DELETE` | `/tracks/:id` | Delete a track. Needs the owner key |
| `PUT` | `/tracks/:id/lines/:lineId` | Update a line. A `timestamp` such as `[01:23.45]` also sets its time |
| `POST` | `/tracks/:id/lines/:lineId/revert` | Revert a line |
| `POST` | `/tracks/:id/reset` | Clear translation and romanization progress |
| `POST` | `/tracks/:id/translate` | Start translating all or selected lines |
| `GET` | `/tracks/:id/translate` | Running or most recent translation |
| `POST` | `/tracks/:id/translate/clear` | Remove translations |
| `GET` | `/tracks/:id/translation-logs` | Recent AI translation runs |
| `POST` | `/tracks/:id/revise` | Start a revision from a request |
| `GET` | `/tracks/:id/revise` | Running or most recent revision, with undecided proposals |
| `POST` | `/tracks/:id/revise/:lineId/accept` | Save one proposed line |
| `POST` | `/tracks/:id/revise/:lineId/reject` | Discard one proposed line |
| `POST` | `/tracks/:id/romanize` | Romanize lines |
| `POST` | `/tracks/:id/romanize/ai` | Start romanizing the song with AI |
| `GET` | `/tracks/:id/romanize/ai` | Running or most recent AI romanization |
| `POST` | `/tracks/:id/scrape` | Fetch a translation from a lyric page |
| `POST` | `/tracks/:id/align` | Align scraped lines to the track |

When enabled, `GET /metrics` on `METRICS_ADDR` exposes
`http_server_requests_total` and `http_server_request_duration_seconds`.

## Development

See [Development](docs/development.md) for checks, tests, conventions, and
common changes.

## Container

Build and run the standalone stack:

```sh
cp .env.example .env
docker compose up -d --build
```

The application is published on `APP_PORT` (default `8080`). Data is stored in
the `app-data` volume: `db.sqlite`, and `translation-logs.sqlite` with the
translation history. The image runs as a non-root user and includes a health
check on `/api/health`, which fails when the main database cannot be read.
When exposing the stack publicly, place it behind a reverse proxy with HTTPS.

## CI/CD and Operations

Merging to `main` publishes an image, deploys it to staging, and promotes it to
production automatically. See [Operations](docs/operations.md) for the pipeline,
rollback, monitoring, and troubleshooting.

A change that touches only `*.md` files in the root, `docs/`,
`frontend/README.md`, or `.github/dependabot.yaml` runs only the secret scan and
is not released. **Re-run all jobs** on the newest `main` run releases it anyway.

## Related Repositories

| Repository | Role |
| --- | --- |
| [platform-workflows](https://github.com/Rizz404/platform-workflows) | Shared CI/CD workflows |
| [platform-infra](https://github.com/Rizz404/platform-infra) | Deployment runtime and deployment records |
| [centralized-monitoring-deployment](https://github.com/Rizz404/centralized-monitoring-deployment) | Metrics, dashboards, and alerts |
