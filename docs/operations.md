# Operations

How the app is released, monitored, and recovered. Settings are listed in the [README](../README.md#configuration).

## Environments

| Environment | File | Notes |
| --- | --- | --- |
| Standalone | `docker-compose.yml` | App and LibreTranslate, built locally |
| Staging | `compose.staging.yaml` | App only, on `127.0.0.1:${APP_PORT:-18081}`, joins the `lrc-staging-metrics` network |
| Production | `compose.production.yaml` | App and LibreTranslate, app on `127.0.0.1:${APP_PORT:-8081}`, external volumes and network |

Both managed files require `APP_IMAGE`. Staging also requires `APP_ENV_FILE`. Production requires `APP_DATA_VOLUME`, `LIBRETRANSLATE_DATA_VOLUME`, and `APP_NETWORK`. These values live on the host, not in this repository.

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

The deployment runtime backs up the SQLite database, applies the image, checks health, and restores the previous image if the check fails.

## Manual workflows

Run these from the GitHub Actions page on `main`.

| Workflow | Use it to |
| --- | --- |
| Deploy production | Promote the release currently active in staging |
| Rollback production | Return to the previous verified release |
| Synchronize deployment record | Correct the record in platform-infra without redeploying |

## Monitoring

- **Health:** `GET /api/health` returns the status and the active translation provider and model. It does not test the database or the provider.
- **Container health:** in the default setup, the image's health check also verifies that the SQLite file is readable and writable.
- **Metrics:** set `METRICS_ADDR` to expose `/metrics` on a separate port. Never publish that port. It provides `http_server_requests_total` and `http_server_request_duration_seconds`.
- **Staging** is scraped by [centralized-monitoring-deployment](https://github.com/Rizz404/centralized-monitoring-deployment) at `lrc-translate-staging-metrics:9091`.
- **Production** is watched with an HTTPS probe of `/api/health`.

## Troubleshooting

| Symptom | Likely cause | Action |
| --- | --- | --- |
| All lines fail to translate with `rate limited (429)` | Provider quota used up | Wait for the quota to reset, or switch provider |
| Local LLM requests fail | Its server or tunnel is down | Restore it, or switch provider |
| Local LLM returns an empty or cut-off answer | Token budget spent on reasoning | Retry, or reduce reasoning in the model server |
| First LibreTranslate request fails after a fresh start | Models are still downloading | Wait for the download to finish |
| Server exits at startup naming `TRANSLATE_PROVIDER` | A provider is forced without its URL or key | Set the missing value, or leave the provider empty |
| Container job fails in **Enforce vulnerability policy** | A base image or dependency has a fixed vulnerability | Update the image digest or dependency |

To switch provider, set `TRANSLATE_PROVIDER` to `localllm`, `gemini`, or `libretranslate` and restart the app. In managed environments, change it through the host configuration. Staging has no LibreTranslate service of its own.

## Backup and restore (standalone)

Managed environments are backed up by the deployment runtime. For the standalone stack, stop the app so the file is not being written, then copy it:

```sh
docker compose stop app
docker compose cp app:/app/data/db.sqlite ./db-backup.sqlite
docker compose start app
```

To restore, replace the file in the `app-data` volume while the app is stopped and make sure user `10001` can write to it. This procedure is not covered by CI, so try it before relying on it.
