# Roadmap

Planned work in priority order. There are no delivery dates: **Now** comes first, then **Next**, and **Later** holds ideas that still need a decision or a reason to start.

IDs are permanent. When an item ships, remove it here and update the [PRD](prd.md); the pull request keeps the record. Each fix comes with a test that fails without it, where a test is practical.

Next free ID: **RM-29**.

## Now

Release blockers, security, and protection of user edits.

| ID | Work | Done when |
| --- | --- | --- |
| RM-01 | Update the Go and Alpine base images. The container scan currently fails on fixed vulnerabilities, which blocks releases. | The Container job passes on `main`. |
| RM-02 | Tighten URL handling for lyric-page scraping. | Regression tests pass and public lyric pages still import. |
| RM-03 | Restrict track listing and deletion, which the frontend does not use. | Regression tests pass and the README endpoint table is updated. |
| RM-06 | Validate timestamps on the server and keep `time_ms` in step with them. Repair rows that already differ. | Bad formats are rejected and export order follows the edited time. |
| RM-07 | Save a pending translation edit when the user leaves the field or page. | Typing and immediately pressing Back keeps the edit. |

## Next

Better results, lower risk, and clearer feedback.

| ID | Work | Done when |
| --- | --- | --- |
| RM-08 | Fix alignment when the scraped line count happens to equal the track's count including instrumental gaps. | Gaps stay empty and later lines do not shift. |
| RM-09 | Add usage limits to expensive endpoints. | One client cannot exhaust the translation provider. |
| RM-10 | Replace the default Gemini model. Google now routes `gemini-2.5-flash` to another model, so the name shown in the UI is wrong. | A current model is chosen after comparing real songs, and set everywhere. |
| RM-11 | Write multi-line changes in one transaction. | A failure midway leaves the track unchanged. |
| RM-12 | Correct small feedback errors: a failed automatic search says the data was deleted, and reverting to an empty line still flags it for review. | Both cases show the right state. |
| RM-13 | Stop detecting Chinese lyrics as Japanese. A single Han character is currently enough. | Chinese lyrics do not offer Romanize. |
| RM-15 | Confirm before clearing all translations, as track reset already does. | Clearing asks first. |

## Later

| ID | Idea | Needs |
| --- | --- | --- |
| RM-17 | Server timeouts and graceful shutdown. | Limits that still allow long local-LLM requests. |
| RM-18 | Caching for whole-song translation. | A key covering the full text, languages, provider, model, and prompt. |
| RM-19 | Clean up unused tracks, and the scraped text left behind when a track is deleted. | A retention period. |
| RM-20 | Smaller first load: split the bundle by page and self-host fonts. | Measurement on a real phone. |
| RM-21 | Check the editor on iOS Safari and with a screen reader, and show explanations that currently exist only as hover tooltips. | Access to the devices. |
| RM-22 | Frontend tests, starting with export formatting and autosave. | Choice of a test runner. |
| RM-23 | Remove `deploy/smoke.env` if nothing uses it. CI now defines the smoke-test environment inline. | Confirmation that no external workflow reads it. |

## Decisions needed

1. **RM-03:** does any script or external tool use the listing or deletion endpoints?
2. **RM-10:** which Gemini model becomes the default?
3. **RM-19:** how long are unused tracks kept?
