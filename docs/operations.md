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

**Merging to `main` therefore releases to production**, including documentation-only changes.

The deployment runtime backs up the main SQLite database, applies the image, checks health, and restores the previous image if the check fails.

The runtime also refuses to promote or roll back when the schema of the main database differs from what it recorded. A release that changes that schema needs operator work on the host first; a test fails when it changes. The translation history (`translation-logs.sqlite`) is not part of the check **and not part of the deployment backup**.

## Manual workflows

Run these from the GitHub Actions page on `main`.

| Workflow | Use it to |
| --- | --- |
| Deploy production | Promote the release currently active in staging |
| Rollback production | Return to the previous verified release |
| Synchronize deployment record | Correct the record in platform-infra without redeploying |

## Monitoring

- **Health:** `GET /api/health` returns the status and the first translation provider and model. It does not test the database or the provider.
- **Container health:** in the default setup, the image's health check also verifies that the SQLite file is readable and writable.
- **Metrics:** set `METRICS_ADDR` to expose `/metrics` on a separate port. Never publish that port. It provides `http_server_requests_total` and `http_server_request_duration_seconds`.
- **Staging** is scraped by [centralized-monitoring-deployment](https://github.com/Rizz404/centralized-monitoring-deployment) at `lrc-translate-staging-metrics:9091`.
- **Production** is watched with an HTTPS probe of `/api/health`.

## Troubleshooting

| Symptom | Likely cause | Action |
| --- | --- | --- |
| Translation history shows the usage limit reason | Provider quota used up | Wait for the quota to reset, or configure the other provider |
| Translations always fall back to Gemini | The local LLM server or tunnel is down, or slower than its share of the time limit | Restore it, or use a smaller model |
| Local LLM returns an empty or cut-off answer | Token budget spent on reasoning | Retry, or reduce reasoning in the model server |
| Translation fails with the "took too long" reason | The request used up `TRANSLATE_TIMEOUT` | Retry the failed lines. Raise the limit only if every proxy in front of the app allows more |
| Translation stops with "page was closed or the connection dropped", or a 524 error | A proxy timed out before the app did | Set `TRANSLATE_TIMEOUT` below that proxy's limit |
| Translation history stays empty | The history file cannot be opened or written | Check the server log and the permissions of the data directory |
| Server exits at startup naming `TRANSLATE_PROVIDER` | A provider is forced without its URL or key | Set the missing value, or leave the provider empty |
| Container job fails in **Enforce vulnerability policy** | A base image or dependency has a fixed vulnerability | Update the image digest or dependency |

The users' translation history holds only a reason code. The server log has the provider, model, duration, and HTTP status of each attempt, never lyrics or keys.

To use one provider alone, set `TRANSLATE_PROVIDER` to `localllm` or `gemini` and restart the app. In managed environments, change it through the host configuration.

## Backup and restore (standalone)

Managed environments are backed up by the deployment runtime. For the standalone stack, stop the app so the file is not being written, then copy it:

```sh
docker compose stop app
docker compose cp app:/app/data/db.sqlite ./db-backup.sqlite
docker compose cp app:/app/data/translation-logs.sqlite ./translation-logs-backup.sqlite
docker compose start app
```

To restore, replace the file in the `app-data` volume while the app is stopped and make sure user `10001` can write to it. This procedure is not covered by CI, so try it before relying on it.
