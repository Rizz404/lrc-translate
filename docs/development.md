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

### Add a translation provider

1. Implement `Translator` from `httpapi/router.go`: `Translate` and `TranslateBatch`. A batch must return one result per input line, in order.
2. Reuse `internal/llmprompt`, and report failures with `internal/llmerr` codes. Never put a response body in an error, because it can echo lyrics.
3. Add its settings to `config.go` and its place in the fallback order to `resolveProviders` in `main.go`.
4. Add it to both `.env.example` files, the Compose files, and the README.
5. Record any change to the provider order in [decisions](decisions.md).

### Change the translation prompt

Edit `llmprompt/prompt.go`. The single-line and whole-song prompts share their rules, so change both. Compare the result on a few real songs; unit tests cannot judge quality.

## Windows notes

- Port 8080 can fall inside a range reserved by Hyper-V or WSL. The Vite proxy therefore expects the backend on port 8500; set `PORT=8500` in `backend/.env`.
- Git stores Go files with LF. `gofmt -l` may list files checked out with CRLF even though the committed content is formatted correctly.
