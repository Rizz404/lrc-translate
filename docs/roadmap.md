# Roadmap

Planned work in priority order. There are no delivery dates: **Now** comes first, then **AI providers and redesign**, then **Next**, and **Later** holds ideas that still need a decision or a reason to start.

IDs are permanent. When an item ships, remove it here and update the [PRD](prd.md); the pull request keeps the record. Each fix comes with a test that fails without it, where a test is practical.

Next free ID: **RM-34**.

## Now

Release blockers, security, and protection of user edits.

| ID | Work | Done when |
| --- | --- | --- |
| RM-02 | Tighten URL handling for lyric-page scraping. | Regression tests pass and public lyric pages still import. |
| RM-03 | Restrict track listing and deletion, which the frontend does not use. | Regression tests pass and the README endpoint table is updated. |
| RM-06 | Validate timestamps on the server and keep `time_ms` in step with them. Repair rows that already differ. | Bad formats are rejected and export order follows the edited time. |
| RM-07 | Save a pending translation edit when the user leaves the field or page. | Typing and immediately pressing Back keeps the edit. |

## AI providers and redesign

Starts after the AI-first release (pull request #57) is merged. Nothing here is built yet. The two parts are independent and ship as separate pull requests.

| ID | Work | Done when |
| --- | --- | --- |
| RM-29 | Replace the local LLM and Gemini settings with one ordered list of OpenAI-compatible AI providers. See [ADR-018](decisions.md#adr-018-one-ordered-list-of-openai-compatible-providers). | Up to five providers can be configured, each with its own ordered list of models. OmniRoute can be first. A failing model moves on to the next model, and a failing provider to the next provider. |
| RM-30 | Propose two or three design directions as mockups of the start page and editor, on a phone and on desktop. See [ADR-019](decisions.md#adr-019-redesign-the-layout-keep-the-identity). | One direction is approved and written down in `DESIGN.md`, before any interface code changes. |
| RM-31 | Redesign the start page. | It matches the approved direction, and the difference is obvious in a before and after screenshot. |
| RM-32 | Redesign the editor. | Same as RM-31, and no existing action is lost. |

### Implementation notes

**RM-29, AI provider list**

Numbered providers, tried from 1 to 5. Each has its own models, tried from left to right:

```sh
AI_1_NAME=omniroute
AI_1_URL=https://omniroute.example.com/v1
AI_1_API_KEY=
AI_1_MODELS=main-model,backup-model

AI_2_NAME=gemini
AI_2_URL=https://generativelanguage.googleapis.com/v1beta/openai
AI_2_API_KEY=
AI_2_MODELS=main-model,backup-model
```

This tries provider 1 with its main model, provider 1 with its backup model, then provider 2 in the same way. What happens next depends on the failure:

| Failure | Next step |
| --- | --- |
| Rate limit, timeout, server error, rejected request, unknown model, or unusable answer | Next model on the same provider |
| Server unreachable, or key rejected | Skip its other models and go to the next provider |
| User left the page | Stop |

- `AI_n_URL` is the full base URL, including `/v1` where the server uses it. The app adds `/chat/completions`.
- `AI_n_MODELS` is separated by commas; spaces around a name are ignored. One model is enough.
- A 404 is ambiguous today: it can mean an unknown model or an offline tunnel. Tell them apart where the response allows it, and otherwise try the next model.
- URL and at least one model are required together; the key is optional. A half-filled entry stops startup with a message naming the missing setting. Empty numbers are skipped.
- `AI_n_NAME` is a label for the server log. Users see the model name only.
- There is no default model, which also settles the outdated `gemini-2.5-flash` default.
- **Existing servers:** when no `AI_n_URL` is set, keep reading `LOCAL_LLM_*`, `GEMINI_*`, and `TRANSLATE_PROVIDER`, and log a deprecation warning. `LOCAL_LLM_URL` has no `/v1`, so add it when converting. Remove the old settings in a later release.
- **One client:** rename `localllm` to a neutral name such as `openaicompat`, and drop the separate Gemini client once Gemini has been tested through its compatible endpoint, which Google still calls beta.
- **Compatibility:** servers differ in which optional parameters they accept, such as `max_tokens` and `temperature`. Test against OmniRoute with a real song before release.
- **Time limit:** the four minutes per provider from ADR-017 do not fit a longer list, because browsers give up after about five minutes. Start with 4.5 minutes for the whole list, giving each remaining model, across all providers, an equal share of the time left. Fast failures then leave more time for the rest. Retry the same model only when it is the last one left; otherwise move on. Keep lists short: with six models, a slow first model gets only 45 seconds.
- **History:** a run currently stores one failed model. Store every attempt in order, with its model and reason code.
- **Interface:** remove the "local LLM" wording. The health response and messages use the model name.
- **Network:** inside a container, `127.0.0.1` is the container itself. The app needs a shared Docker network with OmniRoute, or its domain.
- Update the `.env.example` files, both Compose files, and the README. Check whether the server's Compose file passes the new settings through.

**RM-30 to RM-32, redesign**

- **Keep:** the name, the dark plum background, the rose and peach accents, Inter and JetBrains Mono, and every current feature.
- **Change:** layout, hierarchy, spacing, surfaces, and component shapes.
- **Start page:** give searching and pasting an LRC equal clarity, and make recent songs useful at a glance.
- **Editor:** lyrics come first. Today most elements are similar bordered boxes, and the toolbar holds many equally loud controls. Give Translate one clear primary place, group secondary actions, and make lines read like lyrics rather than a list of forms.
- Avoid generic AI-tool styling, such as decorative gradients, glows, and glass panels without a purpose.
- Keep the accessibility, mobile, and language requirements in the [PRD](prd.md#quality-requirements), and reuse the color roles in `index.css`.
- An audit or polish pass does not count as this redesign. The previous one ([pull request #47](https://github.com/Rizz404/lrc-translate/pull/47)) deliberately kept the look.

## Next

Better results, lower risk, and clearer feedback.

| ID | Work | Done when |
| --- | --- | --- |
| RM-08 | Fix alignment when the scraped line count happens to equal the track's count including instrumental gaps. | Gaps stay empty and later lines do not shift. |
| RM-09 | Add usage limits to expensive endpoints. | One client cannot exhaust the translation provider. |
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
| RM-33 | Run translations in the background and let the editor check progress. Removes the shared time limit from RM-29 and survives a closed page. | Evidence that real songs hit the limit. |
| RM-23 | Remove `deploy/smoke.env` if nothing uses it. CI now defines the smoke-test environment inline. | Confirmation that no external workflow reads it. |

## Decisions needed

1. **RM-03:** does any script or external tool use the listing or deletion endpoints?
2. **RM-19:** how long are unused tracks kept?
3. **RM-29:** which models does OmniRoute use, which providers follow it, and in which order?
4. **RM-30:** which of the proposed design directions is built?
