# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

The general public: anyone who wants multi-line synced lyrics (`.lrc`) for a
song, with the original lyric, a translation, and (for Japanese songs) romaji
on each timed line. Typical use is a listener who wants to understand or sing
along with a foreign-language song in a music player or karaoke app that reads
LRC files. Users arrive without an account and may be on desktop or a phone.

## Product Purpose

LRC Translate turns a song title or an existing LRC into an export-ready `.lrc`
file: search LRCLIB or paste your own, translate with AI, add romanization,
review and edit, then copy or download.

Success is balanced between speed and care. A session succeeds when the user
gets a usable `.lrc` quickly, and every line whose content nobody has confirmed
(machine/AI translation, scraped and aligned text) is visibly flagged so the
user reviews only those lines instead of the whole song.

## Direction

AI translation is the main path. Users bring a song from LRCLIB or their own LRC,
and AI translates it as a whole; importing published translations by scraping is
an advanced last resort.

## Positioning

One editor that keeps the original timing from LRCLIB and layers translation
and romaji onto the same timestamps, with per-line provenance: each line
records whether its translation came from MT, AI, a scraped published
translation, or a manual edit, and unconfirmed lines are marked for review.

## Operating Context

- Flow: search page, then the editor page for one track; export at the end.
- Data sources: LRCLIB for synced lyrics; external lyric pages (with a
  dedicated `utatime.com` parser) for published translations and romaji.
- Translation runs on server-configured AI: a local OpenAI-compatible LLM, with
  Gemini as the fallback. The user does not choose the provider.
- Output is consumed outside the product, in music players or karaoke apps that
  load `.lrc`; export options control whether translation is added as a second
  line at the same timestamp and whether it is wrapped in parentheses.

## Capabilities and Constraints

- Search and import from LRCLIB, or create a track from pasted or uploaded LRC;
  edit original, translation, romaji, and timestamps per line; per-line revert
  and full track reset.
- Translate all or selected lines, with optional style instructions, retry of
  failed lines, and a short history of runs. Manual translations are kept.
- Recent songs are remembered in the user's browser only.
- Romanize Japanese with Kagome; official/manual romaji is never overwritten.
- Import a published translation from a lyric page and align it to the track
  (positional, block-based, or proportional). Imported lines are always marked
  for review.
- Copy or download `.lrc`.
- No accounts or login. Data lives in the server's SQLite database. Self-hosted
  as a single container.
- Scraping must respect the target site's `robots.txt`; disallowed URLs are
  rejected.
- Every new UI string must exist in both English and Indonesian.
- Must work well on mobile, not only desktop.

## Brand Commitments

- Name: "LRC Translate".
- Voice in existing copy is plain and honest about uncertainty: it explains
  why a line needs review (a guessed alignment or an automatic translation)
  rather than implying it is wrong.
- Terminology in use: MT, AI, scrape, manual (translation method badges);
  Original/Romaji (main lyric toggle); "needs review" for unconfirmed lines.

## Evidence on Hand

- No testimonials, user counts, case studies, or press exist. Do not
  fabricate any.
- Real content comes from LRCLIB at runtime; there is no bundled sample track.

## Product Principles

1. Preserve timing: the imported LRC timestamps are the backbone; translation
   and romaji attach to lines, they do not reshape the song.
2. Show provenance: the user can always tell where a line's text came from and
   whether anyone has confirmed it.
3. Review only what needs review: flag uncertain lines so a careful result
   does not require rereading the whole song.
4. Respect sources: follow `robots.txt` and never present scraped or machine
   output as confirmed.
5. Open by default: no account, usable on any device, in English or
   Indonesian.

## Accessibility & Inclusion

- Bilingual interface (English, Indonesian) is required for all UI.
- Mobile use is a first-class requirement.
- No formal WCAG level has been set; this is an open decision.
