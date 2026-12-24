# Development

How to change the app safely. For first-time setup, follow [Local Development](../README.md#local-development) in the README.

## Checks

Run the checks for the side you changed before opening a pull request.

Backend:

```sh
cd backend
go vet ./...
go test ./...
```

Frontend:

```sh
cd frontend
npm ci
npm run lint
npm run build
```

Run `npm ci` again after pulling changes to `package-lock.json`; an outdated `node_modules` causes confusing lint and build results.

CI also checks Go formatting, dependencies, secrets, and the container image. See [Operations](operations.md#pipeline).

## Tests

- Backend tests sit next to the code they cover. HTTP clients are tested against `httptest` servers, never the real service.
- Handler tests use a temporary SQLite file. Follow [`update_line_test.go`](../backend/internal/httpapi/update_line_test.go), including closing the database, which Windows requires before it can delete the file.
- The frontend has no automated tests yet ([RM-22](roadmap.md#later)).
- A bug fix should include a test that fails without it.

## Conventions

- **Branches and commits:** work on a branch from `main`. Use one-line Conventional Commits: `type(scope): description`.
- **Simple first:** prefer the smallest change that solves the problem.
- **Disable, then decide:** unused features are commented out with a short reason and an ADR reference instead of being deleted immediately.
- **Interface text:** add every string to both `en.ts` and `id.ts`.
- **Comments:** explain why. Refer to decisions by number, for example `docs/decisions.md (ADR-006)`.
- **Database:** follow the portability rules in [ADR-002](decisions.md#adr-002-sqlite-kept-portable).

## Common changes

### Add or change an endpoint

1. Define the request and response in `httpapi/dto.go`.
2. Add the handler and register it in `router.go`.
3. Mirror the types in `frontend/src/api/types.ts` and the call in `client.ts`.
4. Add a handler test.
5. Update the endpoint table in the README.

### Change a database model

Edit `db/models.go`. `AutoMigrate` adds new tables and columns at startup, but it does not remove or rename columns or convert existing data. Those changes need an explicit migration, tested on a copy of real data. Keep changes compatible with the previous release so a rollback still works.

### Add an AI provider

A server with an OpenAI-compatible API needs configuration only, see the [README](../README.md#ai-providers). For another API:

1. Implement `Translator` from `httpapi/router.go`. `TranslateBatch` must return one result per input line, in order, and ask only once.
2. Reuse `internal/llmprompt`, and classify failures with `internal/llmerr` so the fallback knows what to do.
3. Add its settings to `config` and `resolveProviders` in `main.go`.
4. Update both `.env.example` files, the Compose files, and the README.

### Change the translation prompt

Edit `llmprompt/prompt.go`. The single-line and whole-song prompts share their rules, so change both. Unit tests cannot judge quality, so [compare the results](#compare-translation-quality) before and after, and look at a few real songs.

### Compare translation quality

`cmd/eval` translates the songs in `backend/internal/evalset/songs`, scores them, and saves a report in `backend/eval-runs/` (not committed). It reads the `AI_n_*` settings, also from `backend/.env`. Every song costs one request per model, and one more with a judge.

```sh
cd backend
go run ./cmd/eval -models model-a,model-b -judge model-c   # two models side by side
go run ./cmd/eval -compare eval-runs/<earlier>.json        # after changing the prompt
```

`-review model` measures the AI reviewer instead: it shows the reviewer the reference translations with the deliberate mistakes of each song (`mistake` in its file) put in, and counts the mistakes found and the good lines marked. One request per song.

`-retrieval` sends the approved corrections of the database at `DB_DSN` as examples, using `EMBED_*`. Run once without it and once with `-retrieval -compare <first report>`. The lines of these songs are never used as examples.

`-tools` checks which configured models, or `-models`, can call tools, which the revision assistant needs. About three requests per model.

Other flags: `-songs`, `-instructions`, `-out`, `-timeout`. A model that no provider lists is asked at the first provider.

| Column | Meaning |
| --- | --- |
| CHRF | Character n-gram overlap with the reference translation, 0 to 100. No model is involved |
| JUDGE | Average line score from the judge model, 1 to 5. Pick a judge other than the model being tested |
| TIME | How long the translation took |
| FAILURE | Why the song could not be translated or judged |

One run per song is noisy: treat small differences as noise. The lyrics are original text written for this set; never add copyrighted lyrics. A song's references count only once a person has read them and changed `reference_status` from `draft` to `approved`.

## Windows notes

- Port 8080 can fall inside a range reserved by Hyper-V or WSL. The Vite proxy therefore expects the backend on port 8500; set `PORT=8500` in `backend/.env`.
- Git stores Go files with LF. `gofmt -l` may list files checked out with CRLF even though the committed content is formatted correctly.
