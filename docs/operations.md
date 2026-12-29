# Operations

How the app is released, monitored, and recovered. Settings are listed in the [README](../README.md#configuration).

## Environments

| Environment | File | Notes |
| --- | --- | --- |
| Standalone | `docker-compose.yml` | App only, built locally |
| Staging | `compose.staging.yaml` | App only, on `127.0.0.1:${APP_PORT:-18081}`, joins the `lrc-staging-metrics` network |
| Production | `compose.production.yaml` | App only, on `127.0.0.1:${APP_PORT:-8081}`, external volume and network |

Both managed files require `APP_IMAGE`. Staging also requires `APP_ENV_FILE`. Production requires `APP_DATA_VOLUME` and `APP_NETWORK`. These values live on the host, not in this repository.

Staging and production run on a host managed by [platform-infra](https://github.com/Rizz404/platform-infra). Do not rebuild or restart managed containers by hand.

## Pipeline

[`ci.yaml`](../.github/workflows/ci.yaml) uses shared workflows from [platform-workflows](https://github.com/Rizz404/platform-workflows), pinned by commit. That file is the source of truth for versions.

| Job | Purpose |
| --- | --- |
| Backend | Formatting, vet, tests, build, and module verification |
| Frontend | Clean install, lint, build, and `npm audit` |
| Source Security | Secret and dependency scan |
| PR validation plan | Decides whether a pull request needs the container job |
| Container | Image build, vulnerability scan, SBOM, smoke test; on `main` also publish and sign |
| Build and Test | Required status check that combines the results |
| Delivery | Staging, then production, with deployment records |

Pull requests skip the container job when they only touch `README.md`, `docs/*.md`, frontend `ts`/`tsx`/`css` sources, or Go files in `align`, `gemini`, or `httpapi`. Pushes to `main` always run everything.

## Release

1. Open a pull request against `main` and wait for **Build and Test**.
2. Squash merge.
3. The pipeline publishes the image, deploys it to staging, verifies it, and promotes the same image digest to production.

**Merging to `main` therefore releases to production**, including documentation-only changes. A release also ends translations that are still running.

The deployment runtime backs up the main SQLite database, applies the image, checks health, and restores the previous image if the check fails.

The runtime also refuses to promote or roll back when the schema of the main database differs from what it recorded. A release that changes that schema needs operator work on the host first; a test fails when it changes. The second database (`translation-logs.sqlite`) is not part of the check. The deployment backup includes it, without the secret behind the visitor counts, once the host's setting `sqlite_extra_databases` names it. A rollback restores neither database.

### Flash release

For a change you are completely sure of, label the pull request and merge it without waiting for its checks:

```sh
gh pr edit <number> --add-label flash
gh pr merge <number> --squash --admin
```

This skips the smoke test and staging and goes straight to production. The image scan runs beside the deployment: if it fails, the release is already live, so fix it or run **Rollback production**. The tests, the secret scan, the backup, and the health check on the server still run. If the new version is unhealthy, the server restores the previous image, but production can be down for a few minutes.

The normal path is used instead when the change touches a migration, schema, or SQL file, when an earlier change has not reached production, or when the run is a re-run. Do not use it for authentication or payment changes. Staging keeps its old version until the next normal release.

A change to the main schema must update `main-schema.sql`, which also sends it down the normal path.

## Manual workflows

Run these from the GitHub Actions page on `main`.

| Workflow | Use it to |
| --- | --- |
| Deploy production | Promote the release currently active in staging |
| Rollback production | Return to the previous verified release |
| Synchronize deployment record | Correct the record in platform-infra without redeploying |

## Monitoring

- **AI:** the public page `/stats` shows requests, failures, fallbacks, average time, tokens, and cost per model ([ADR-024](decisions.md#adr-024-ai-monitoring-is-public-and-shows-totals-only)). Anyone who can open the app can open it.
- **Health:** `GET /api/health` reads the main database, then returns the status and the first AI model. When the database cannot be read it answers 503 with the status `unavailable`, and the server log says why. It waits up to 2 seconds for a locked database, so a brief lock is not reported. It does not test the translation history or the AI.
- **Container health:** the image's health check calls `/api/health`, and in the default setup also verifies that the SQLite file is readable and writable. It takes three failures in a row, 30 seconds apart, to mark the container unhealthy.
- **Metrics:** set `METRICS_ADDR` to expose `/metrics` on a separate port. Never publish that port. It provides `http_server_requests_total` and `http_server_request_duration_seconds`.
- **Staging** is scraped by [centralized-monitoring-deployment](https://github.com/Rizz404/centralized-monitoring-deployment) at `lrc-translate-staging-metrics:9091`.
- **Production** is watched with an HTTPS probe of `/api/health`.

## Troubleshooting

| Symptom | Likely cause | Action |
| --- | --- | --- |
| History shows the usage limit reason | A model's quota is used up | Wait for the reset, or add another model or provider |
| Visitors are refused after little use | All of them are counted as one, or the limits are low | Check [the visitor's address](#usage-limits), then the limits |
| A lyric page cannot be loaded | It is not a public web server on port 80 or 443, or it needs a proxy | Check the server log line starting with `scrape:` |
| The log says `line times: ... cannot be read` | Some stored timestamps are not in the `[mm:ss.xx]` form | Open those songs and correct the timestamps; the lines are left as they are |
| A provider is always skipped | Its server is unreachable from the app, or its key is rejected | Check the reason in the history, then the server log. In a container, `127.0.0.1` is the container itself |
| A model always fails with "can't be reached" while its server works | The model ID is wrong | Compare it with `GET <URL>/models` |
| A model fails with the "took too long" reason | It used up its share of `TRANSLATE_TIMEOUT` | List fewer models, use a faster one, or raise the limit |
| Answers are incomplete or in the wrong format | The model does not follow the format, or reached its output limit | Use another model |
| Translation history stays empty | The history file cannot be opened or written | Check the server log and the permissions of the data directory |
| Server exits at startup naming an `AI_n_` setting | That provider is only partly filled in | Set the named value, or empty the whole group |
| Container job fails in **Enforce vulnerability policy** | A base image or dependency has a fixed vulnerability | Update the image digest or dependency |
| `/api/health` answers 503 | The main database is missing, damaged, locked for long, or not readable | Check the server log line starting with `health:`, and the data volume |

The users' translation history holds only a reason code. The server log has the provider, model, duration, and HTTP status of each attempt, never lyrics or keys.

AI providers are set with `AI_n_*` and need a restart. In managed environments, change them through the host configuration. The Compose file on the host must pass them on, and a deployment does not update that file.

## Usage limits

AI requests are limited per visitor and for the whole server per UTC day ([ADR-028](decisions.md#adr-028-limit-ai-requests-where-they-are-sent)). Set `AI_LIMIT_PER_VISITOR`, `AI_LIMIT_PER_DAY`, `CLIENT_IP_HEADER`, `CLIENT_IP_HOPS`, and `OWNER_KEY` in the host configuration. In production, the Compose file on the host must pass them on:

```yaml
      AI_LIMIT_PER_VISITOR: ${AI_LIMIT_PER_VISITOR:-}
      AI_LIMIT_PER_DAY: ${AI_LIMIT_PER_DAY:-}
      CLIENT_IP_HEADER: ${CLIENT_IP_HEADER:-}
      CLIENT_IP_HOPS: ${CLIENT_IP_HOPS:-}
      OWNER_KEY: ${OWNER_KEY:-}
```

Without `CLIENT_IP_HEADER`, the app sees the proxy's address, so all visitors share one visitor limit.

### Read the visitor's address

Name only a header that your proxy **sets or appends to** on every request. A header it merely passes through can be typed by any visitor.

1. Find out what is in front of the app (CDN, nginx, Apache) and which header carries the address. With Cloudflare in front, `CF-Connecting-IP` is such a header only if the server refuses connections that bypass Cloudflare. A proxy that was told the real address can instead send `X-Real-IP`. For `X-Forwarded-For`, set `CLIENT_IP_HOPS` to the number of proxies that append to it. A value above 1 is safe only if no request can skip the outer proxies, or a visitor who does can choose the address.
2. Restart with that setting and a long random `OWNER_KEY`.
3. Open a song, then **More tools**, **Daily AI limit**, and enter the key. The address shown must be your public address, and change when you use another network.
4. Try to fake it from outside. The answer must still show your own address. With a CDN in front, also repeat it straight to the server, by adding `--resolve <domain>:443:<server ip>`:

   ```sh
   curl -H "X-Owner-Key: $OWNER_KEY" -H "X-Forwarded-For: 203.0.113.9" -H "X-Real-IP: 203.0.113.9" -H "CF-Connecting-IP: 203.0.113.9" https://<domain>/api/limits
   ```

Without the key, `GET /api/limits` still says which header was read (`client.source`, or `connection`) and whether the address is a public one (`client.public`). `connection` or `false` behind a proxy means the setting is wrong. The app never logs or stores the address; your proxies have their own logs.

Five wrong keys from one address close owner access to it for an hour.

## Listing and deleting tracks

Only the owner can ([ADR-029](decisions.md#adr-029-only-the-owner-lists-and-deletes-tracks)). Without `OWNER_KEY`, nobody can.

```sh
curl -H "X-Owner-Key: $OWNER_KEY" https://<domain>/api/tracks
curl -X DELETE -H "X-Owner-Key: $OWNER_KEY" https://<domain>/api/tracks/<id>
```

## Approved corrections

Corrections you approve are sent as examples with new translations of similar lines ([ADR-023](decisions.md#adr-023-retrieval-uses-only-corrections-the-owner-approved)). Retrieval needs `EMBED_URL` and `EMBED_MODEL`, passed on by the Compose file on the host. Approve them with a command inside the app container:

```sh
docker compose exec app /app/server corrections list
docker compose exec app /app/server corrections approve 12 15
docker compose exec app /app/server corrections approved
docker compose exec app /app/server corrections remove 12
```

`list` shows lines where a person changed the AI's translation. Anyone can edit a line, so read each one before approving it. `approve` stores a copy, so later edits do not change it. When the history cannot tell the target language, add `-target id` (or another code). A removed or deleted track keeps its approved copies until you remove them.

Approved corrections are kept in `translation-logs.sqlite`, which the deployment backup includes. After restoring only the main database, check `corrections approved`: new lines can reuse the IDs of lines made after the backup.

## Backup and restore (standalone)

Managed environments are backed up by the deployment runtime, only when a deployment or rollback runs. Restoring those backups is manual and described in the infrastructure repository. For the standalone stack, stop the app so the file is not being written, then copy it:

```sh
docker compose stop app
docker compose cp app:/app/data/db.sqlite ./db-backup.sqlite
docker compose cp app:/app/data/translation-logs.sqlite ./translation-logs-backup.sqlite
docker compose start app
```

To restore, replace the file in the `app-data` volume while the app is stopped and make sure user `10001` can write to it. This procedure is not covered by CI, so try it before relying on it.
