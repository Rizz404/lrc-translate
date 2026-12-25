# Decisions

Why the app is built the way it is, one record per decision (ADR: architecture decision record).

Add a record when a choice is costly to reverse or would surprise a new reader. Numbers are permanent because code comments refer to them. When a decision changes, add a new record and mark the old one **Superseded by ADR-NNN**. Fixing wording or links is fine.

Template:

```markdown

## ADR-NNN: Short statement of the decision

**Status:** Accepted, YYYY-MM

**Context:** the problem and the options that mattered.

**Decision:** what we chose.

**Consequences:** what it gives us and what it costs.
```

## ADR-001: Separate Go backend and React frontend

**Status:** Accepted, 2026-08

**Context:** The app needs a rich line editor plus server-side access to a database, dictionaries, and external services.

**Decision:** Go with Gin for the backend and React with TypeScript for the frontend, as two projects in one repository. API types are written by hand on both sides.

**Consequences:** Each side uses its own tooling, and production still ships as one container. Changing a response means editing both `httpapi/dto.go` and `api/types.ts`; nothing checks that they match. If they drift often, generate the types from an OpenAPI file.

## ADR-002: SQLite, kept portable

**Status:** Accepted, 2026-08

**Context:** One small instance does not need a database server, but moving later should not mean a rewrite. The development machine has no C compiler.

**Decision:** SQLite through GORM with the pure-Go `glebarez/sqlite` driver. Track IDs are UUIDs created by the app. Models use plain Go types, and queries avoid SQLite-only features.

**Consequences:** Builds need no cgo, and a backup is one file. Moving to PostgreSQL or MySQL needs a new driver case in `db.go` and a data migration, but should leave most query code alone.

## ADR-003: Romanize on the server, trust better sources first

**Status:** Accepted, 2026-08; extended 2026-12. ADR-022 replaces `gojp/kana`.

**Context:** Romanization needs a large Japanese dictionary. utatime.com's own romaji is generally more accurate than automatic output.

**Decision:** Kagome supplies readings and `gojp/kana` converts them to romaji, with the dictionary embedded in the server. Scraped and manual romanization is never replaced by automatic output.

**Consequences:** The browser stays light and nothing is downloaded at runtime. The server binary is larger and loads the dictionary at startup.

**Extension, AI romanization:** A dictionary cannot know how a word is sung, so the user can also ask the AI, which reads the whole song in one request and follows the spelling of ADR-022. Automatic romaji stays the default. The answer is used only when it has one line of romaji for every lyric line, and it never replaces scraped or manual romaji. It runs in the background like a translation (ADR-021). It costs an AI request, lyrics go to the AI provider, and running the automatic romaji again replaces the AI's.

## ADR-004: Build the LRC file in the browser

**Status:** Accepted, 2026-08

**Context:** Some users only want the original synced lyrics, immediately.

**Decision:** Copy and Download format the current editor state on the client. There is no export endpoint.

**Consequences:** Export is instant and matches the screen. The format is implemented in both `lrcFormat.ts` and the Go `lrc` package, so they must agree.

## ADR-005: Scrape only pages a user asks for

**Status:** Accepted, 2026-08

**Context:** The first plan was to crawl a fixed lyrics site. The candidates either disallow bots in `robots.txt` or block automated access.

**Decision:** Fetch only a page the user supplies, or the single best utatime.com match for the open track. Identify the bot honestly and check `robots.txt` first. A missing or unreachable `robots.txt` counts as allowed; an explicit disallow is final.

**Consequences:** Any readable page can work, and site policies are respected. Generic extraction is less precise than a site-specific parser.

## ADR-006: Alignment is a guess and always needs review

**Status:** Accepted, 2026-08

**Context:** Published translations merge and split lines. In one real 61-line song, about 30 lines were paired wrongly, and most still read as sensible sentences. Counting lines cannot detect this without looking at meaning.

**Decision:** Keep the simple positional strategies and flag every aligned line for review. Alignment based on machine-translation similarity was considered and postponed.

**Consequences:** The code stays small and testable, but users must check aligned songs line by line.

## ADR-007: Choose one translation provider at startup

**Status:** Superseded by ADR-015.

**Context:** LLMs produce more natural lyrics than LibreTranslate. A local LLM has no quota, Gemini does, and LibreTranslate can always be self-hosted.

**Decision:** Pick the first configured provider in the order local LLM, Gemini, LibreTranslate. `TRANSLATE_PROVIDER` overrides the order. A failing provider is not replaced automatically.

**Consequences:** Results within a song come from one engine, and behavior is predictable. Recovering from an outage or used-up quota means changing the setting and restarting.

## ADR-008: Scraping is the last resort

**Status:** Accepted, 2026-08

**Context:** Review tools were built to compensate for alignment errors: chips showing neighboring scraped lines, and an AI reference translation per line. They added complexity to a path that is better avoided.

**Decision:** Direct users to Translate first and label scraping as the last resort. Disable the review tools and the AI-reference route, but keep the code.

**Consequences:** The editor is simpler. The disabled code still has to compile and is easy to mistake for live code, so each place says it is disabled and points here.

To re-enable the tools, restore the route in `router.go`, the mutation and button in `EditorPage.tsx`, and the import, handlers, and usages in `LineRow.tsx`.

## ADR-009: Translate the whole song in one request

**Status:** Accepted, 2026-08

**Context:** Sending one request per line was slow on local reasoning models, which pay their thinking cost every time. It also made pronouns and repeated phrases inconsistent, because the model never saw the other lines.

**Decision:** Send all lines of the same source language together and require a JSON array with one entry per line. Reject any other count. The per-line cache no longer applies, and was disconnected rather than redesigned.

**Consequences:** Translations are more consistent, and long songs take one long request. A failed request affects its whole group. Repeating a translation calls the provider again.

## ADR-010: Lyrics should be informal but properly written

**Status:** Accepted, 2026-08

**Context:** Asking an LLM for informal lyrics produced chat-style Indonesian such as "udah" and "gak".

**Decision:** Treat form of address and spelling as separate prompt rules: address the listener informally ("aku", "kamu"), but use standard spelling and vocabulary. Both LLM providers share the prompt.

**Consequences:** Output reads like a published lyric. Prompt changes affect both LLM providers and should be tried on real songs.

## ADR-011: Machine output is unconfirmed until a person says otherwise

**Status:** Accepted, 2026-08; extended 2026-12

**Context:** Machine translations looked finished. The flag could only be cleared by editing, which also erased where the text came from.

**Decision:** Flag every translated, aligned, or reverted line. A user can confirm a line as it is, which clears the flag and keeps its source.

**Consequences:** Reviewers can focus on flagged lines, and provenance stays honest. A freshly translated song starts fully flagged.

## ADR-012: Retry briefly, and give local models time

**Status:** Accepted, 2026-08

**Context:** Waiting a full minute did not help when Gemini kept returning rate-limit errors; the likely cause was a daily quota. Local reasoning models have the opposite problem: they are slow but still working.

**Decision:** Keep retries short, about seven seconds in total for Gemini. Give a local LLM up to 15 minutes per song and a large token budget, and show elapsed time and the model name meanwhile.

**Consequences:** Quota problems surface quickly. A stuck local model can hold a request for a long time.

## ADR-013: On phones, only the review navigator stays pinned

**Status:** Superseded by ADR-025.

**Context:** The editor toolbar wraps into several rows on a narrow screen and would cover much of it, especially with the keyboard open.

**Decision:** Pin the full toolbar from the `sm` breakpoint up. Below it, pin only the one-line review navigator.

**Consequences:** Lyrics stay visible on phones without an extra menu. Reaching other actions means scrolling up.

## ADR-014: Keep documentation living and small

**Status:** Accepted, 2026-12

**Context:** Dated notes per session repeated each other, went stale, and hid the current state.

**Decision:** Maintain a fixed set of undated documents, each answering one question, as described in the [documentation index](README.md).

**Consequences:** There is one place to look and update. Session-level detail is only available in Git history and pull requests.

## ADR-015: Translate with AI only, and fall back between AI providers

**Status:** Accepted, 2026-12. ADR-018 replaces the fixed provider order and settings.

**Context:** LibreTranslate is heavy on the server and gives literal results that do not suit lyrics. AI is the direction of the product. A local LLM can be offline, which today makes every translation fail until someone changes the settings.

**Decision:** Remove LibreTranslate. Use the configured AI providers in the order local LLM, then Gemini, and try the next one when a request fails. `TRANSLATE_PROVIDER` can still force a single provider. Scraping stays as an advanced option ([ADR-008](#adr-008-scraping-is-the-last-resort)).

**Consequences:** The server needs far less memory and CPU, and an outage of one provider is survivable. Translation no longer works without an AI provider. Lines from one song can come from different models across runs, and lyrics may be sent to Gemini when the local LLM fails.

## ADR-016: Show translation results to users, keep error details on the server

**Status:** Accepted, 2026-12

**Context:** Nobody can tell afterwards whether an AI translation worked. Raw provider errors can contain private server addresses, and the app has no accounts, so anything the API returns is public.

**Decision:** Keep a short history per track with the result, model, duration, and a reason code such as `unavailable` or `rate_limited`. Write the technical detail to the server log only: network errors, the HTTP status, and the provider's short error code. Never log lyrics or keys, so response bodies are not logged and database queries are logged without their values.

**Consequences:** Users get a clear reason in their own language without exposing the server. Diagnosing an unusual failure still needs access to the server log.

## ADR-017: Cap a translate request as a whole

**Status:** Superseded by ADR-021.

**Context:** A local LLM may take 15 minutes per song and retries bad answers, and a song in two languages is sent twice. Production sits behind Cloudflare, which drops a request after 125 seconds, and nginx allows 300. A request cut off that way shows no reason and never reaches the fallback.

**Decision:** Give one translate request 110 seconds in total, covering every retry, provider, and language group. A provider with a fallback gets an equal share of the time left; the last one gets all of it. When time runs out, report `timeout` and record the run. `TRANSLATE_TIMEOUT` raises the limit where nothing in front of the app cuts requests off sooner. The default must suit production, whose Compose file does not pass the variable on.

**Consequences:** Users get an answer and a reason instead of a gateway error. With two providers the first has about 55 seconds, so a slow local model mostly ends up on Gemini. A very long song can time out; retrying sends only the failed lines. Lifting the limit needs translation to run in the background.

## ADR-018: One ordered list of OpenAI-compatible providers

**Status:** Accepted, 2026-12

**Context:** The app has one slot for a "local LLM" and one for Gemini. The local slot already speaks the OpenAI-compatible format, so it can reach a gateway such as OmniRoute, but then the real local LLM has no place and the name is wrong. Gemini offers the same format.

**Decision:** Configure providers as numbered entries, each with a URL, a key, and an ordered list of models. Try the models of one provider first, then move to the next provider. Skip the remaining models when the provider itself is unreachable or rejects the key. Call them "AI providers" regardless of where they run. The owner's intended first entry is OmniRoute. Numbered variables were chosen over a JSON setting or free-form names because they are easy to edit and Compose files can list them explicitly.

**Consequences:** Any compatible server works without new code, and one client replaces two. All models share one time limit, so a slow model in a long list gets less time. Only the last model is retried, because moving on is faster. A 404 or 403 counts as a problem with the model, since it can mean either. The older `LOCAL_LLM_*` and `GEMINI_*` settings still work when no `AI_n_*` setting is present, so an existing server keeps running after an upgrade. Lyrics may be sent to every configured provider. Provider-specific features are not available. A model that rejects `temperature`, as some Claude models do, is asked again without it, and is not sent it again until the server restarts.

## ADR-019: Redesign the layout, keep the identity

**Status:** Accepted, 2026-12. Implemented as the "lyric booklet" direction, described in [DESIGN.md](../DESIGN.md).

**Context:** The first interface pass improved accessibility and mobile use but kept the look on purpose, so the app still feels the same as at the start. The owner wants a visible change that stays recognizable.

**Decision:** Change layout, hierarchy, and components, and keep the name, dark plum base, rose and peach accents, and typefaces. Approve a mockup before writing code, and record the result in `DESIGN.md`.

**Consequences:** The change is noticeable without starting a new brand. Approval adds a step, but avoids building a redesign that turns out too subtle or too different.

## ADR-020: Keep the translation history in its own SQLite file

**Status:** Accepted, 2026-12

**Context:** The production deployment fingerprints the schema of the main database and refuses a release that changes it, to keep rollback safe. The history added by ADR-016 is convenience data.

**Decision:** Store it in `translation-logs.sqlite`, in the same directory as the main database. A file that cannot be opened or written is logged and otherwise ignored.

**Consequences:** The main schema stays as it was, so deployment and rollback work unchanged. The deployment backup copies both files, but a rollback restores neither, and restoring is manual. Deleting a track removes its history only on a best-effort basis. A test fails when the main schema changes.

## ADR-021: Translate in the background

**Status:** Accepted, 2026-12. Supersedes ADR-017.

**Context:** Translating inside one web request tied it to the shortest proxy limit, 125 seconds in production. That left each fallback model too little time, and closing the page stopped the work.

**Decision:** Start the translation, answer at once, and let the editor ask for progress every two seconds. One translation may take ten minutes in total. Each model gets an equal share of the time left, and the last one gets all of it. Allow one translation per track and four at the same time on the server. Keep running and finished translations in memory for up to an hour.

**Consequences:** Proxy limits no longer matter, and users can leave and return. Progress is lost when the server restarts, including on every deployment; translations already saved stay, and the editor asks the user to try again. It still relies on a single server process.

## ADR-022: Romaji is written the way it is sung

**Status:** Accepted, 2026-12

**Context:** Romaji is for singing along. The automatic output mixes spelling systems, writes particles as spelled instead of as pronounced, and separates verb endings from their verbs.

**Decision:** Use Hepburn spelling (`shi`, `fu`, `ja`). Particles follow their pronunciation: `wa`, `e`, `o`. Long vowels are written out as in kana (`toukyou`, `nyuusu`), without macrons or hyphens, and ん is `n'` before a vowel or `y`. Verb endings are joined to the verb, and the conditional ば ends the word. Our own table replaces `gojp/kana`; Kagome stays, as in ADR-003.

**Consequences:** One dependency less, and a table to maintain. Scraped romaji may follow other conventions, so a song can mix styles. Readings can still be wrong. Stored romaji changes only when the user runs Romanize again.

## ADR-023: Retrieval uses only corrections the owner approved

**Status:** Accepted, 2026-12

**Context:** Corrections show the wording the owner prefers, but the app has no accounts, so anyone can edit a line.

**Decision:** Only corrections the owner approved on the server are used as examples. Embeddings come from an OpenAI-compatible provider with its own optional settings; without them, retrieval is off. Vectors are stored in SQLite with the name of the model that made them, and vectors from different models are never compared.

**Consequences:** Visitors cannot influence other people's translations. Approving takes a manual step, so examples grow slowly. Lyrics are also sent to the embedding provider, and changing its model means creating the vectors again.

**Details:** Approving copies the text into the second database file, which the deployment backup includes. The server embeds a correction when a translation first needs it. At most five examples are sent, only for the same language pair and above a fixed similarity. The app only tells Japanese apart, so every other lyric shares one source language, `auto`. Lines of the evaluation songs are never used.

## ADR-024: AI monitoring is public and shows totals only

**Status:** Accepted, 2026-12

**Context:** The figures should be easy to show to others, and the app has no login.

**Decision:** Publish one read-only page with totals per model and period. A request a daily limit refused (ADR-028) was never sent, so it is neither counted nor shown as a failure of the model. It never contains song titles, track IDs or links, lyrics, user instructions, server addresses, keys, or raw error messages.

**Consequences:** Anyone can see usage and cost. Problems with a single song still need that song's history or the server log.

**Details:** Totals are kept per model and UTC day in the second database file, apart from the history, which keeps only the last runs of each song. Counting starts with the release that added the page. A request is one job given to one model. Tokens and cost count only when the server reports them for every answer of a request; a cost of 0 counts as unknown, because gateways report it for subscription models. Models are the IDs the app asked for, since a gateway may hide which one answered. The totals are part of the deployment backup.

## ADR-025: The pinned bottom bar is one row on phones

**Status:** Accepted, 2026-12. Supersedes ADR-013.

**Context:** ADR-013 described a toolbar that the redesign (ADR-019) removed. On phones the bottom bar still covered much of the screen: translation settings were open for every new song, and a result message kept a row of its own.

**Decision:** Pin the export actions at the top and one bar at the bottom on every screen size. The bottom bar is one row: the unchecked count with its arrows, and Translate. Translation settings stay closed until Translate is tapped. Progress and a successful result take the place of the count for a moment. A blocked or failed translation gets an extra row that says why.

**Consequences:** Lyrics stay visible. Translating a new song takes one more tap, and a success message can be missed, though the history keeps the run.

## ADR-026: The AI reviewer only marks lines

**Status:** Accepted, 2026-12

**Context:** A translated song starts fully unchecked (ADR-011), so a real mistake looks like every other line. A second model pass can point at the likely ones, but it is wrong sometimes too.

**Decision:** After a translation, one more request reads the originals and the results, and names doubtful lines with a short reason in the target language. It never changes text and never marks a line as checked. It runs after the translation is reported, with its own limit of four at a time, and its failure affects nothing else. The doubts are kept in the second database file, tied to the text that was reviewed, so they disappear once the line changes. How each check ended is kept there too, with its run in the history; a check that could not start, or that a restart cut off, counts as not run, and one a daily limit stopped says so.

**Consequences:** Reviewers start with the riskiest lines. Every translation costs one more request and sends the lyrics again. A line without a doubt is not thereby correct. The doubts share the history file, so the main schema stays unchanged (ADR-020).

## ADR-027: The revision assistant proposes, a person saves

**Status:** Accepted, 2026-12

**Context:** A style note only applies when a song is translated again, which replaces every line. Users want to change part of a finished translation by saying what they want.

**Decision:** A panel in the editor takes one request. The model gets three tools: read lines, search lines, and propose a change. It has no tool that saves. A request is limited to eight turns, 60,000 tokens, and the translation time limit. It runs in the background (ADR-021) and keeps the proposals in memory. A proposal is saved only when the user accepts that line, and only if the line is still as the model read it. An accepted line is checked, and stored as `ai`, except that a line written by hand stays `manual`, so translating again does not replace it.

**Consequences:** Nothing changes by surprise, and an edit made meanwhile wins. A `manual` line can therefore hold wording the AI proposed: the editor still calls it edited by hand, Revert restores the suggestion from before the first edit by hand, and `server corrections list` can show it as a correction for the owner to judge. It needs models with tool calling; a model that uses no tool counts as failed and the next one is tried. `go run ./cmd/eval -tools` checks the configured models. Proposals are lost when the server restarts. A request costs several AI requests, and each one counts against the daily limits (ADR-028); when a limit is reached on the way, what was proposed stays and is shown as cut short.

## ADR-028: Limit AI requests where they are sent

**Status:** Accepted, 2026-12

**Context:** Anyone can open the app and start AI work, and one click can mean many requests: retries, fallback models, and the reviewer. There are no accounts, and the proxies in front of production are not part of this repository.

**Decision:** Count each request as it leaves, in the HTTP transport of the AI clients, against 60 per visitor and 300 for the server per UTC day. A request to a server that was never reached is given back. Starting an action is refused when nothing is left; a run that reaches a limit on the way stops there. The counts live in memory and are written to the second database file; when that file cannot be opened, they do not survive a restart. A visitor is told apart by address, read from one configured header or else from the connection, and stored only as a hash keyed with a secret of that day; earlier days are deleted. The addresses of one IPv6 `/64` count as one. An optional owner key, sent in a request header, lifts the limit per visitor only.

**Consequences:** Retries and fallbacks cannot pass a limit, and new AI features are counted without extra code once they name who pays. Without the header setting, everyone behind a proxy shares one visitor limit. Someone who can read the file could work out today's addresses from the secret stored beside the counts. People on one network can share a limit, and many addresses can still use up the server's. The deployment backup includes the counts but not the secret, so restoring one from the same day brings back the server's older total and starts every visitor at zero. It relies on a single server process, and the main schema stays unchanged (ADR-020).

## ADR-029: Only the owner lists and deletes tracks

**Status:** Accepted, 2026-12

**Context:** The app has no accounts, and a track is reached through its link. The frontend does not list or delete tracks, so nobody needs to do either without being the owner.

**Decision:** `GET /api/tracks` and `DELETE /api/tracks/:id` need the owner key of ADR-028, with the same check and the same limit on wrong keys. Without a key on the server, both are closed. Reading, editing, and exporting a track through its link stay open.

**Consequences:** A visitor sees only the tracks they have a link to. Anyone with the link can still edit that track. The owner lists and deletes with a tool such as `curl`. The deployment's smoke test used to read the track list to show that the database works; it now relies on `/api/health`, which reads the main database itself and needs no key.

## ADR-030: Fetch only public web pages

**Status:** Accepted, 2026-12

**Context:** The server fetches links that visitors supply. It runs next to other services, and has 512 MB of memory.

**Decision:** Connect only to public addresses, on ports 80 and 443. The address is checked when the connection is made, so it covers every name and redirect. No proxy from the environment is used. Links must be `http` or `https` without a user name, at most five redirects are followed, and `robots.txt` is checked for each address. A page is read up to 3 MB, its `robots.txt` up to 500 KB, the extracted text up to 256 KB, and one import may take 30 seconds. A failed connection gives the user one general message; the reason goes to the server log.

**Consequences:** Public lyric pages work as before. Pages on a local network, on other ports, or reachable only through a proxy cannot be imported.

## ADR-031: The timestamp decides a line's time

**Status:** Accepted, 2026-12

**Context:** A line stores its timestamp as text and as milliseconds. An edit changed only the text, so exports were ordered by the old time, and any text was accepted as a timestamp.

**Decision:** The timestamp is the value a person sees, edits, and exports, so it decides. The server accepts `mm:ss` with up to three decimals, with or without brackets, stores it as `[mm:ss.xx]`, and derives `time_ms` from that. A request cannot set the time itself. At startup the server rewrites stored rows that differ, without touching when they were last edited. A timestamp it cannot read is left as it is, and only the counts are logged.

**Consequences:** Export order follows edits, and the two values cannot drift apart. Times are kept to hundredths, also on import. The repair needs no schema change (ADR-020), can run any number of times, and costs one read of all lines at startup. The editor keeps the song's line order; only the export is sorted.
