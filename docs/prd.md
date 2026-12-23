# Product Requirements

What LRC Translate must do and how we know it does. Audience, positioning, voice, and principles are in [PRODUCT.md](../PRODUCT.md). Planned work is in the [roadmap](roadmap.md).

## Problem

Synced lyrics are easy to find in their original language, but rarely come with a translation or romanization on the same timestamps. Adding them by hand means juggling several sites and a text editor, and machine output gives no hint about which lines to trust.

## Goal

A user goes from a song title to a usable `.lrc` file in one session, and only has to review the lines nobody has confirmed.

The app has no analytics, so success is judged by the acceptance criteria below rather than by usage numbers.

## Main flow

1. Search by song title and pick a version. Pasting an existing LRC is planned as a second way in.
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
| F4 | Reopen recent tracks without knowing their URL. | Planned ([RM-16](roadmap.md#ai-first-release)) |
| F5 | Create a track from pasted LRC text or an uploaded `.lrc` file. | Planned ([RM-24](roadmap.md#ai-first-release)) |
| F6 | Start translating a pasted LRC right away, in a language chosen beforehand. | Planned ([RM-24](roadmap.md#ai-first-release)) |

### Edit

| ID | Requirement | Status |
| --- | --- | --- |
| E1 | Edit the original, romanization, translation, and timestamp of each line. Changes save automatically. | Partial ([RM-04](roadmap.md#now), [RM-06](roadmap.md#now), [RM-07](roadmap.md#now)) |
| E2 | Revert a manually edited translation to the last automatic suggestion. | Partial ([RM-12](roadmap.md#next)) |
| E3 | Reset all translation and romanization progress on a track, after confirmation. Lyrics and timestamps stay. | Done |

### Romanize

| ID | Requirement | Status |
| --- | --- | --- |
| R1 | Romanize Japanese lyrics on request. | Partial ([RM-13](roadmap.md#next)) |
| R2 | Never overwrite scraped or manually edited romanization with automatic output. | Done |
| R3 | Switch the editor between original and romanized lyrics. | Done |

### Translate

| ID | Requirement | Status |
| --- | --- | --- |
| T1 | Translate a whole track to Indonesian, English, or Japanese. | Done |
| T2 | With an LLM provider, translate the song as a whole so wording stays consistent. | Done |
| T3 | Translate from the original lyric or from an imported translation. | Done |
| T4 | Refuse a translation into the language the text is already in, and offer to clear it instead. | Done |
| T5 | Show progress and elapsed time, and name the active model. | Done |
| T6 | Never discard a manual translation without the user asking for it. | Partial ([RM-05](roadmap.md#now)) |
| T7 | Retry only the lines that failed. | Planned ([RM-14](roadmap.md#ai-first-release)) |
| T8 | Translate with AI only, and try the next configured AI provider when one fails. | Planned ([RM-25](roadmap.md#ai-first-release)) |
| T9 | Show whether each AI translation run worked, which model was used, and why it failed. | Planned ([RM-26](roadmap.md#ai-first-release)) |
| T10 | Accept optional style instructions for the AI. | Planned ([RM-28](roadmap.md#ai-first-release)) |

### Import a published translation

| ID | Requirement | Status |
| --- | --- | --- |
| S1 | Find a page on utatime.com automatically, or accept a URL from the user. | Partial ([RM-02](roadmap.md#now), [RM-12](roadmap.md#next)) |
| S2 | Respect the site's `robots.txt`. | Done |
| S3 | Align the text to the track and flag every aligned line for review. | Partial ([RM-08](roadmap.md#next)) |
| S4 | Present this as the last resort, because alignment is a guess. | Partial ([RM-27](roadmap.md#ai-first-release)) |

### Review

| ID | Requirement | Status |
| --- | --- | --- |
| V1 | Every line records where its translation came from: MT, AI, scrape, or manual. | Done |
| V2 | Unconfirmed lines are flagged with text and an icon, not color alone. | Done |
| V3 | Jump to the next or previous flagged line. | Done |
| V4 | Confirm a line as it is, without changing its recorded source. | Done |

### Export

| ID | Requirement | Status |
| --- | --- | --- |
| X1 | Copy or download the `.lrc` without a server round trip. | Done |
| X2 | Export matches the editor: original or romanized lyrics, whichever is shown. | Done |
| X3 | Optionally add the translation as a second line at the same timestamp, with or without parentheses. | Done |
| X4 | Lines are written in timestamp order. | Partial ([RM-06](roadmap.md#now)) |

## Quality requirements

| Area | Requirement |
| --- | --- |
| Data integrity | A long-running action never overwrites an edit made while it ran. |
| Mobile | The editor is usable at 375px. Fields are at least 16px and touch targets at least 44px on touch devices. |
| Accessibility | Every control has an accessible name, focus is visible, status changes are announced, and reduced motion is respected. |
| Language | Every interface string exists in English and Indonesian. |
| Errors | Messages say what happened and what to do next, in the user's language. |
| Security | Untrusted input is validated on the server. Secrets never reach the browser, logs, or Git. |
| Portability | Runs as one container with one SQLite file, without requiring a paid service. Translation needs a local LLM or a Gemini key once [RM-25](roadmap.md#ai-first-release) ships. |

Some of these are not fully met yet. The gaps are tracked in the [roadmap](roadmap.md).

## Out of scope

- Accounts, roles, and collaboration.
- Hosting or playing audio.
- Creating timestamps for songs that have no synced lyrics.
- Letting visitors choose the translation provider.
- Bypassing `robots.txt` or bot protection.

## Open questions

1. Which WCAG level is the target? AA is suggested, not decided.
2. How long should unused tracks be kept?
