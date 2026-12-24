# Roadmap

Planned work in priority order. There are no delivery dates: **Now** comes first, then **Next**, then **AI quality**, and **Later** holds ideas that still need a decision or a reason to start.

IDs are permanent. When an item ships, remove it here and update the [PRD](prd.md); the pull request keeps the record. Each fix comes with a test that fails without it, where a test is practical.

Next free ID: **RM-49**.

## Now

Release blockers, security, and protection of user edits.

| ID | Work | Done when |
| --- | --- | --- |
| RM-02 | Tighten URL handling for lyric-page scraping. | Regression tests pass and public lyric pages still import. |
| RM-03 | Restrict track listing and deletion, which the frontend does not use. | Regression tests pass and the README endpoint table is updated. |
| RM-06 | Validate timestamps on the server and keep `time_ms` in step with them. Repair rows that already differ. | Bad formats are rejected and export order follows the edited time. |

## Next

Better results, lower risk, and clearer feedback.

| ID | Work | Done when |
| --- | --- | --- |
| RM-08 | Fix alignment when the scraped line count happens to equal the track's count including instrumental gaps. | Gaps stay empty and later lines do not shift. |
| RM-09 | Add usage limits to every action that starts AI work: a limit per visitor, and a daily limit for the whole server. Ships before the revision assistant (RM-43). See the [notes](#rm-09-usage-limits). | One client cannot exhaust the translation provider, and neither can many together. A refused action says when to try again, and reading, editing, and exporting keep working. |
| RM-11 | Write multi-line changes in one transaction. | A failure midway leaves the track unchanged. |
| RM-12 | Correct small feedback errors: a failed automatic search says the data was deleted, and reverting to an empty line still flags it for review. | Both cases show the right state. |
| RM-13 | Stop detecting Chinese lyrics as Japanese. A single Han character is currently enough. | Chinese lyrics do not offer Romanize. |
| RM-45 | Remember which models reject `temperature`, so they are not asked twice every time. Today each request to such a model is refused once and then repeated. | After the first refusal, later requests to that model leave it out until the server restarts. Other models still receive it. |
| RM-46 | Include `translation-logs.sqlite` in the deployment backup, before retrieval is switched on. It will hold approved corrections and usage totals. The deployment runtime needs the change, not only this repository. | A restore on a test copy brings back both database files, and a missing file does not stop a deployment. |
| RM-47 | Start a new word after the conditional ば in automatic romaji. A dependent verb that follows it is attached today. | 拗らせてしまえばしまうほど becomes `nejiraseteshimaeba shimau hodo`, and the existing romaji tests still pass. |
| RM-48 | Show the outcome of the AI reviewer. Its message disappears after a few seconds, and nothing says that it finished without finding a doubtful line. | After a review, the editor says that it found none, how many it found, or that it did not run, and this can still be read later. |
| RM-15 | Confirm before clearing all translations, as track reset already does. | Clearing asks first. |

### RM-09, usage limits

- **Count AI requests, not clicks.** A translation also starts a review, and one revision can take up to eight requests.
- **Actions covered:** translation, AI romanization, the AI reviewer, and the revision assistant. When only the reviewer is over the limit, the translation still runs.
- **Visitors** are told apart by address, because there are no accounts. Behind the proxies the app must read the real address from a trusted header only, or everyone shares one limit or can evade it. People on one mobile network can share an address, so the limit per visitor should not be too tight.
- **The daily limit** protects the quota when addresses change. It must survive a restart.
- **Defaults:** 60 AI requests per visitor and 300 for the whole server per day. Both are settings.
- **Owner key:** an optional secret in the server settings. Entered once in the browser, it lifts the limit per visitor but not the daily limit. Without the setting, there is no owner access. Compare it in constant time, limit wrong attempts, and never put it in a URL, a log, or the built frontend.
- Record the decision as an ADR when this ships.

## AI quality

Separate features, in this order. Measure each with [`cmd/eval`](development.md#compare-translation-quality).

| ID | Work | Done when |
| --- | --- | --- |
| RM-43 | Revision assistant: the user describes a change, such as "make the chorus more poetic". The AI uses tools to read and search the lines, then proposes changes. | Nothing is saved until the user accepts a line. Rejected and untouched lines stay the same, and an edit made meanwhile wins. |
| RM-44 | AI monitoring: duration, failures, fallbacks, tokens, and cost per model over time. | Figures come from real runs, unknown token counts or costs are shown as unknown, and no lyrics or keys are stored. |

- **RM-43:** the AI gets only tools that read lines and propose changes, never one that saves. Limit the steps, time, and tokens per request, and treat lyrics as data and not as instructions. Check that each configured model supports tool calling. This is a panel in the editor, not a general chat.
- **RM-44:** a public page in the app, see [ADR-024](decisions.md#adr-024-ai-monitoring-is-public-and-shows-totals-only). Build on the existing translation history. It keeps a limited number of runs, so longer periods need separate totals. A gateway may report a cost of 0 for subscription models, and may hide which model answered.

## Later

| ID | Idea | Needs |
| --- | --- | --- |
| RM-17 | Server timeouts and graceful shutdown. | A decision on translations still running when the server stops. |
| RM-18 | Caching for whole-song translation. | A key covering the full text, languages, provider, model, and prompt. |
| RM-19 | Clean up unused tracks, and the scraped text left behind when a track is deleted. | A retention period. |
| RM-20 | Smaller first load: split the bundle by page and self-host fonts. | Measurement on a real phone. |
| RM-21 | Check the editor on iOS Safari and with a screen reader, and show explanations that currently exist only as hover tooltips. | Access to the devices. |
| RM-22 | Frontend tests, starting with export formatting and autosave. | Choice of a test runner. |
| RM-34 | Remove the deprecated `LOCAL_LLM_*`, `GEMINI_*`, and `TRANSLATE_PROVIDER` settings and the separate Gemini client. | Production uses `AI_n_*` and no longer needs to roll back to an older release. |
| RM-23 | Remove `deploy/smoke.env` if nothing uses it. CI now defines the smoke-test environment inline. | Confirmation that no external workflow reads it. |

## Decisions needed

1. **RM-03:** does any script or external tool use the listing or deletion endpoints?
2. **RM-19:** how long are unused tracks kept?
3. **Evaluation:** are the draft reference translations in `backend/internal/evalset/songs` right? Scores are provisional until they are approved.
