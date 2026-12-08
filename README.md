# LRC Translate

Web application for building multi-line synced lyrics (`.lrc`). It imports
time-synced lyrics from [LRCLIB](https://lrclib.net), lets you edit lines and
timestamps, adds translations and Japanese romanization per line, and exports
the result as an LRC file.

## Features

- Search LRCLIB and import a synced track.
- Edit original lyrics, translations, romanization, and timestamps per line,
  with per-line revert and full track reset.
- Translate all or selected lines with a local OpenAI-compatible LLM, Google
  Gemini, or LibreTranslate. Results are cached per provider.
- Romanize Japanese lyrics with the Kagome tokenizer.
- Import published translations from external lyric pages and align them to
  the track. Imported lines are always marked for review.
- Copy or download the result as `.lrc`.
- English and Indonesian user interface.

## Architecture

```text
Browser (React SPA)
   │  /api/*
   ▼
Go backend (Gin) ── SQLite (tracks, lines, translation cache)
   ├─ LRCLIB API                      lyrics search and import
   ├─ Local LLM / Gemini / LibreTranslate   translation
   ├─ Kagome + kana                   romanization
   └─ External lyric pages            scrape and align
```

In production a single container image runs the Go server, which also serves
the built frontend (`STATIC_DIR`) with an SPA fallback. Prometheus metrics are
served on a separate, unpublished listener when `METRICS_ADDR` is set.

### Translation providers

The provider is selected once at startup:

1. `localllm` when `LOCAL_LLM_URL` is set (any OpenAI-compatible chat
   completions server, such as LM Studio or Ollama).
2. `gemini` when `GEMINI_API_KEY` is set.
3. `libretranslate` otherwise.

Set `TRANSLATE_PROVIDER` to `localllm`, `gemini`, or `libretranslate` to force
a provider. A provider change requires a restart; there is no automatic
runtime fallback. Both LLM providers use the same prompt, which asks for
natural, lyric-style translations. `GET /api/health` reports the active
provider and model.

### Scraping and alignment

Before fetching a page, the backend checks the site's `robots.txt` and
rejects disallowed URLs. Generic pages use readability-style text
extraction. Pages from `utatime.com` use a dedicated parser that reads the
original, translation, and romaji blocks; the frontend can also guess a
utatime URL from the title and artist, with manual URL input as a fallback.

Alignment uses positional matching when line counts are equal, block-based
matching when blank-line blocks match, and proportional mapping otherwise.
Romaji from utatime replaces automatic romanization on aligned lines.

## Technology Stack

| Layer | Technology |
| --- | --- |
| Backend | Go, Gin, GORM with `glebarez/sqlite` (pure Go), goquery, Kagome, `robotstxt`, Prometheus client |
| Frontend | React 19, TypeScript, Vite, Tailwind CSS 4, TanStack Query, Zustand, React Router, i18next, Motion |
| Tooling | Air (backend live reload), Oxlint, `concurrently` |
| Runtime | Single Alpine image, non-root user (UID 10001), optional self-hosted LibreTranslate |

## Repository Structure

```text
backend/
  cmd/server/          Entry point and provider selection
  internal/
    httpapi/           HTTP handlers and router
    db/                Database setup and models
    lrc/ lrclib/       LRC parsing and LRCLIB client
    localllm/ gemini/ libretranslate/ llmprompt/   Translation providers
    romanize/          Japanese romanization
    scrape/ align/     Lyric page scraping and alignment
    observability/     Prometheus metrics
frontend/src/          React application (pages, components, stores, i18n)
Dockerfile             Multi-stage build of frontend and backend
docker-compose.yml     Standalone stack (app + LibreTranslate)
compose.staging.yaml   Managed staging deployment
compose.production.yaml Managed production deployment
deploy/smoke.env       Environment for container smoke tests
```

## Prerequisites

- Go 1.26.5 or later (CI uses 1.27.3)
- Node.js with npm (CI uses 26.13.1)
- [Air](https://github.com/air-verse/air) for `npm run dev` at the repository root
- Docker or Podman for the standalone stack or a local LibreTranslate

## Local Development

### Configure

```sh
cp backend/.env.example backend/.env
cp frontend/.env.example frontend/.env
```

The Vite dev server proxies `/api` to `http://localhost:8500`. Set `PORT=8500`
in `backend/.env`, or set `VITE_API_BASE_URL` in `frontend/.env` to point at a
different backend address.

Configure at least one translation provider in `backend/.env`. The default
`LIBRETRANSLATE_URL=https://libretranslate.com` requires a paid API key; for a
free alternative, run LibreTranslate locally:

```sh
docker compose run -d --name libretranslate-dev -p 5000:5000 libretranslate
```

Then set `LIBRETRANSLATE_URL=http://localhost:5000`. The first start downloads
language models, which can take several minutes.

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
| `TRANSLATE_PROVIDER` | empty (auto) | `localllm`, `gemini`, or `libretranslate` |
| `LOCAL_LLM_URL` | empty | OpenAI-compatible server URL without `/v1` |
| `LOCAL_LLM_API_KEY` | empty | Bearer token, if the server requires one |
| `LOCAL_LLM_MODEL` | see `.env.example` | Model ID as reported by `GET /v1/models` |
| `GEMINI_API_KEY` | empty | Google AI Studio API key |
| `GEMINI_MODEL` | `gemini-2.5-flash` | Gemini model |
| `LIBRETRANSLATE_URL` | `https://libretranslate.com` | LibreTranslate endpoint |
| `LIBRETRANSLATE_API_KEY` | empty | LibreTranslate API key, if required |
| `ALLOWED_ORIGIN` | `http://localhost:5173` | CORS origin for cross-origin API use |
| `STATIC_DIR` | empty | Directory of the built frontend to serve |
| `METRICS_ADDR` | empty (disabled) | Metrics listener address, for example `:9091` |

The standalone Compose stack also reads `APP_PORT`, `LT_LOAD_ONLY` (default
`ja,en,id`; do not set it to an empty value), and `LT_THREADS` (default `3`)
from the root `.env`. See [`.env.example`](.env.example).

Never commit API keys. `.env` files are ignored by Git and excluded from the
Docker build context.

## API

All endpoints are under `/api`.

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/health` | Health status and active translation provider |
| `GET` | `/search` | Search LRCLIB |
| `GET` | `/tracks` | List saved tracks |
| `POST` | `/tracks/import` | Import a track from LRCLIB |
| `GET`, `PUT`, `DELETE` | `/tracks/:id` | Read, update, or delete a track |
| `PUT` | `/tracks/:id/lines/:lineId` | Update a line |
| `POST` | `/tracks/:id/lines/:lineId/revert` | Revert a line |
| `POST` | `/tracks/:id/reset` | Reset a track to its imported state |
| `POST` | `/tracks/:id/translate` | Translate all or selected lines |
| `POST` | `/tracks/:id/translate/clear` | Remove translations |
| `POST` | `/tracks/:id/romanize` | Romanize lines |
| `POST` | `/tracks/:id/scrape` | Fetch a translation from a lyric page |
| `POST` | `/tracks/:id/align` | Align scraped lines to the track |

When enabled, `GET /metrics` on `METRICS_ADDR` exposes
`http_server_requests_total` and `http_server_request_duration_seconds`.

## Testing

```sh
cd backend
go test ./...
```

```sh
cd frontend
npm run lint
npm run build
```

The frontend has no automated test suite; CI runs lint and build only.

## Container

Build and run the standalone stack (application and self-hosted
LibreTranslate):

```sh
cp .env.example .env
docker compose up -d --build
```

The application is published on `APP_PORT` (default `8080`). Data is stored in
the `app-data` volume and LibreTranslate models in `libretranslate-data`. The
image runs as a non-root user and includes a health check on `/api/health`.
When exposing the stack publicly, place it behind a reverse proxy with HTTPS.

## CI/CD

CI uses the shared workflows from
[platform-workflows](https://github.com/Rizz404/platform-workflows), pinned to
`v0.7.1` by commit SHA in [`.github/workflows/ci.yaml`](.github/workflows/ci.yaml).

| Job | Description |
| --- | --- |
| Backend | Go formatting, `go vet`, tests, build, and module verification |
| Frontend | `npm ci`, Oxlint, build, and `npm audit` |
| Source Security | Trivy secret and dependency scan |
| PR validation plan | Skips container validation only for reviewed low-risk edits |
| Container | Image build, Trivy scan, SBOM, smoke test, publish to `docker.io/rizz404/lrc-translate`, signed provenance, release metadata |
| Build and Test | Required aggregate status check |
| Delivery | Automatic staging and production deployment with deployment records |

Container validation can be skipped on pull requests that only modify
`README.md`, `docs/*.md`, frontend `ts`/`tsx`/`css` sources, or Go files in
`backend/internal/align`, `gemini`, or `httpapi`. Pushes to `main` always run
the full pipeline.

### Workflow

1. Create a feature branch from `main` and open a pull request.
2. Wait for the **Build and Test** check to pass.
3. Squash merge into `main`.
4. The pipeline publishes the image, deploys it to staging, verifies it, and
   promotes the same image digest to production.

### Operational workflows

| Workflow | Purpose |
| --- | --- |
| Deploy production | Promote the release currently active in staging |
| Rollback production | Restore the previous verified production release |
| Synchronize deployment record | Reconcile the record in platform-infra without redeploying |

## Deployment

Staging and production run on a host managed by
[platform-infra](https://github.com/Rizz404/platform-infra). The deployment
runtime backs up the SQLite database, applies the release image, verifies
health, and recovers the previous image on failure. Do not rebuild or restart
managed containers manually.

| File | Purpose |
| --- | --- |
| `compose.staging.yaml` | Application only, bound to `127.0.0.1:${APP_PORT:-18081}`, resource limits, joins the external `lrc-staging-metrics` network |
| `compose.production.yaml` | Application and LibreTranslate, bound to `127.0.0.1:${APP_PORT:-8081}`, external data volumes and network |

Both files require `APP_IMAGE`. Staging also requires `APP_ENV_FILE`;
production requires `APP_DATA_VOLUME`, `LIBRETRANSLATE_DATA_VOLUME`, and
`APP_NETWORK`. These values and the release override are managed on the
host.

## Monitoring

Staging metrics are scraped by
[centralized-monitoring-deployment](https://github.com/Rizz404/centralized-monitoring-deployment)
through the `lrc-staging-metrics` network (alias
`lrc-translate-staging-metrics`, port `9091`). Production availability is
checked with an HTTPS probe of `/api/health`.

## Related Repositories

| Repository | Role |
| --- | --- |
| [platform-workflows](https://github.com/Rizz404/platform-workflows) | Shared CI/CD workflows |
| [platform-infra](https://github.com/Rizz404/platform-infra) | Deployment runtime and deployment records |
| [centralized-monitoring-deployment](https://github.com/Rizz404/centralized-monitoring-deployment) | Metrics, dashboards, and alerts |
