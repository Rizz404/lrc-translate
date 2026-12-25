# Product Requirements

What LRC Translate must do and how we know it does. Audience, positioning, voice, and principles are in [PRODUCT.md](../PRODUCT.md). Planned work is in the [roadmap](roadmap.md).

## Problem

Synced lyrics are easy to find in their original language, but rarely come with a translation or romanization on the same timestamps. Adding them by hand means juggling several sites and a text editor, and machine output gives no hint about which lines to trust.

## Goal

A user goes from a song title to a usable `.lrc` file in one session, and only has to review the lines nobody has confirmed.

The app has no analytics, so success is judged by the acceptance criteria below rather than by usage numbers.

## Main flow

1. Search by song title and pick a version, or paste or upload an existing LRC.
2. Edit lyrics or timestamps if the source is wrong.
3. Optionally romanize (Japanese) and translate.
4. Review the flagged lines.
5. Copy or download the `.lrc`.

Steps 2 to 4 are optional. Exporting right after import must always work.

## Functional requirements

Status: **Done** works as described, **Partial** has a known gap on the roadmap, **Planned** is not built.

### Find and import

| ID | Requirement | Status |
| --- | --- | --- |
| F1 | Search LRCLIB by title. Candidates show artist, album, and duration, and mark versions without synced lyrics. | Done |
| F2 | Import a synced version into an editable track with its own URL. | Done |
| F3 | Returning from the editor restores the previous search and scroll position. | Done |
| F4 | Reopen recent tracks without knowing their URL. | Done |
| F5 | Create a track from pasted LRC text or an uploaded `.lrc` file. | Done |
| F6 | Start translating a pasted LRC right away, in a language chosen beforehand. | Done |

### Edit

| ID | Requirement | Status |
| --- | --- | --- |
| E1 | Edit the original, romanization, translation, and timestamp of each line. Changes save automatically. A timestamp that cannot be read is refused. | Done |
| E2 | Revert a manually edited translation to the last automatic suggestion. A line that had none becomes empty, with nothing to check. | Done |
| E3 | Reset all translation and romanization progress on a track, after confirmation. Lyrics and timestamps stay. | Done |
| E4 | See the timestamp of every line while reading, without opening the line. | Done |
| E5 | Keep the pinned bottom bar small on phones, so most of the screen shows lyrics. | Done |

### Romanize

| ID | Requirement | Status |
| --- | --- | --- |
| R1 | Romanize Japanese lyrics on request. Chinese lyrics do not offer it. | Done |
| R2 | Never overwrite scraped or manually edited romanization with automatic output. | Done |
| R3 | Switch the editor between original and romanized lyrics. | Done |
| R4 | Optionally romanize with AI, which can choose readings from context. The automatic romaji stays the default. | Done |

### Translate

| ID | Requirement | Status |
| --- | --- | --- |
| T1 | Translate a whole track to Indonesian, English, or Japanese. | Done |
| T2 | Translate the song as a whole so wording stays consistent. | Done |
| T3 | Translate from the original lyric or from an imported translation. | Done |
| T4 | Refuse a translation into the language the text is already in, and offer to clear it instead, after confirmation. | Done |
| T5 | Show progress and elapsed time, and name the model being used. | Done |
| T6 | Never discard a manual translation without the user asking for it. | Done |
| T7 | Retry only the lines that failed. | Done |
| T8 | Translate with AI only, and try the next configured AI provider when one fails. | Done |
| T9 | Show whether each AI translation run worked, which model was used, and why it failed. | Done |
| T10 | Accept optional style instructions for the AI. | Done |
| T11 | Support several AI providers, each with its own URL and fallback models, tried in a configured order. | Done |
| T12 | Keep translating when the page is closed or reloaded, and show the result on return. | Done |
| T13 | Give the AI the song title and artist as context. | Done |
| T14 | Use earlier corrections of similar lines, approved by the owner, as examples for new translations. | Done |
| T15 | Ask the AI to revise the translation in plain words, then accept or reject each proposed line. | Done |

### Import a published translation

| ID | Requirement | Status |
| --- | --- | --- |
| S1 | Find a page on utatime.com automatically, or accept a URL from the user. | Done |
| S2 | Respect the site's `robots.txt`. | Done |
| S3 | Align the text to the track and flag every aligned line for review. Instrumental gaps stay empty. | Done |
| S4 | Present this as the last resort, because alignment is a guess. | Done |

### Review

| ID | Requirement | Status |
| --- | --- | --- |
| V1 | Every line records where its translation came from: MT, AI, scrape, or manual. | Done |
| V2 | Unconfirmed lines are flagged with text and an icon, not color alone. | Done |
| V3 | Jump to the next or previous flagged line. | Done |
| V4 | Confirm a line as it is, without changing its recorded source. | Done |
| V5 | After a translation, a second AI pass points out doubtful lines and says why. The editor says how many it found, none, or that it did not run, also later. | Done |

### Export

| ID | Requirement | Status |
| --- | --- | --- |
| X1 | Copy or download the `.lrc` without a server round trip. | Done |
| X2 | Export matches the editor: original or romanized lyrics, whichever is shown. | Done |
| X3 | Optionally add the translation as a second line at the same timestamp, with or without parentheses. | Done |
| X4 | Lines are written in timestamp order. | Done |

## Quality requirements

| Area | Requirement |
| --- | --- |
| Data integrity | A long-running action never overwrites an edit made while it ran. An action on many lines changes all of them or none. |
| Visual design | Lyrics and the next useful action stand out first. The look follows one documented direction. See [DESIGN.md](../DESIGN.md). |
| Mobile | The editor is usable at 375px. Fields are at least 16px and touch targets at least 44px on touch devices. |
| Accessibility | Every control has an accessible name, focus is visible, status changes are announced, and reduced motion is respected. |
| Language | Every interface string exists in English and Indonesian. |
| Errors | Messages say what happened and what to do next, in the user's language. |
| AI quality | Changes to models, prompts, or retrieval are compared on a fixed set of songs with [`cmd/eval`](development.md#compare-translation-quality). A person has approved the reference translations. |
| AI monitoring | A public page shows duration, failures, fallbacks, tokens, and cost per model, as totals only ([ADR-024](decisions.md#adr-024-ai-monitoring-is-public-and-shows-totals-only)). |
| Usage limits | AI requests are limited per visitor and for the whole server per day, so strangers cannot use up the quota. A refused action says when to try again, and reading, editing, and exporting keep working. |
| Security | Untrusted input is validated on the server. Secrets never reach the browser, logs, or Git. Only the owner can list or delete tracks. |
| Portability | Runs as one container with its data in SQLite files, without requiring a paid service. Translation needs at least one OpenAI-compatible AI server. |

Some of these are not fully met yet. The gaps are tracked in the [roadmap](roadmap.md).

## Out of scope

- Accounts, roles, and collaboration.
- Hosting or playing audio. Music players already do this, and many can create LRC files.
- Creating timestamps for songs that have no synced lyrics. Doing it accurately would need a music provider's API.
- Explaining a single line's words and grammar. It costs extra tokens, and one line alone can be explained out of context.
- Showing a translation line by line while it is generated. It makes the app feel like a generic chatbot.
- Letting visitors choose the translation provider.
- Bypassing `robots.txt` or bot protection.

## Open questions

1. Which WCAG level is the target? AA is suggested, not decided.
2. How long should unused tracks be kept?
