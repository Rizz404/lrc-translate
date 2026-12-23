# Roadmap

Planned work in priority order. There are no delivery dates: **Now** comes first, then **Next**, then **AI quality**, and **Later** holds ideas that still need a decision or a reason to start.

IDs are permanent. When an item ships, remove it here and update the [PRD](prd.md); the pull request keeps the record. Each fix comes with a test that fails without it, where a test is practical.

Next free ID: **RM-45**.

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
| RM-09 | Add usage limits to expensive endpoints. | One client cannot exhaust the translation provider. |
| RM-11 | Write multi-line changes in one transaction. | A failure midway leaves the track unchanged. |
| RM-12 | Correct small feedback errors: a failed automatic search says the data was deleted, and reverting to an empty line still flags it for review. | Both cases show the right state. |
| RM-13 | Stop detecting Chinese lyrics as Japanese. A single Han character is currently enough. | Chinese lyrics do not offer Romanize. |
| RM-35 | Fix the spelling and word spacing of automatic romaji. See [ADR-022](decisions.md#adr-022-romaji-is-written-the-way-it-is-sung) and the [notes](#rm-35-romaji). | Every example in the notes is covered by a test. |
| RM-36 | Show each line's timestamp in the closed line too, above the lyric on every screen size, small and muted so the lyric stays dominant. Update `DESIGN.md`, which shows it only in the open line. | Timestamps are readable on phone and desktop, and opening a line does not move its text. |
| RM-37 | Make the editor's bottom bar smaller on phones. Keep the translation settings closed until Translate is tapped, also for a song without a translation; tighten the open settings; and do not let the result message keep a row of its own. Update ADR-013, which describes the bar before the redesign. | At 390x844 the closed bar is one row, touch targets stay 44px, and a blocked or failed translation still says why. |
| RM-38 | Send the song title and artist with the lyrics, quoted as context and not as instructions. Leave out empty values. | Both reach the prompt, neither is translated as an extra line, and a few real songs are compared with and without them. |
| RM-39 | Offer AI romanization next to the automatic one, after RM-35. Send the whole song in one request to the configured providers, require one line back per lyric line, and follow the spelling in ADR-022. Never replace scraped or manual romaji. Extend ADR-003. | The user chooses it explicitly, a failed run leaves the existing romaji unchanged, and real songs show better readings than the automatic romaji. |
| RM-15 | Confirm before clearing all translations, as track reset already does. | Clearing asks first. |

### RM-35, romaji

Exports contain the romaji, so these mistakes end up in the user's file. They come from `backend/internal/romanize/romanize.go`, not from the AI.

| Lyric | Now | Expected | Cause |
| --- | --- | --- | --- |
| さぁ, あぁ | `saxa`, `axa` | `saa`, `aa` | `gojp/kana` writes a small vowel as `x` plus the vowel |
| こんな | `konnna` | `konna` | `gojp/kana` doubles ん before な, に, ぬ, ね, の |
| こんにちは | `konnnichiha` | `konnichiwa` | The same, and は read as written |
| ニュース, コーヒー | `nyu-su`, `ko-hi-` | `nyuusu`, `koohii` | ー becomes a hyphen |
| 八方塞がり | `happouhusagari` | `happoufusagari` | ふ is written `hu` |
| 小遣い, 行き詰まり | `kodukai`, `ikidumari` | `kozukai`, `ikizumari` | づ is written `du` |
| 私は, 本当は | `watashi ha`, `hontouha` | `watashi wa`, `hontouwa` | The written reading is used for particles |
| 東京へ | `toukyou he` | `toukyou e` | The same |
| 愛を | `ai wo` | `ai o` | The same |
| あっ at the end of a line | `a` plus U+FFFD | `a` | A final っ has no consonant to double |
| 居なければ, 見ていた, 許されなくて | `i nakere ba`, `mi te i ta`, `yurusa re naku te` | `inakereba`, `miteita`, `yurusarenakute` | Every token is separated by a space |
| さぁ 出発だ | `saxa   shuppatsu da` | `saa shuppatsu da` | A space in the lyric becomes a token of its own |

- **Kana to romaji:** replace `gojp/kana` with a small table in the `romanize` package. Most spelling mistakes come from that library, and correcting its output afterwards is fragile. Cover small vowels (ファ `fa`, ティ `ti`, ウィ `wi`, ヴ `vu`), and write ん as `n'` before a vowel or `y`.
- **Particles:** Kagome also reports a pronunciation. Use it only where the reading has ハ or ヘ and the pronunciation has ワ or エ at the same position, including inside words such as 本当は. Do not use the pronunciation for everything: it turns おう into ー and loses `ou`.
- **Spacing:** attach a token to the one before it only when that one is a verb, adjective, or auxiliary, and the token is an auxiliary (助動詞), a dependent verb or verb suffix (動詞, 非自立 or 接尾), or one of the connecting particles て, で, ば, ちゃ. Nouns keep their particles and だ separate.
- **Keep:** the っ handling across tokens, and text that is already Latin.
- **Tests:** the table above plus the existing cases. `ototteru no ha` in `romanize_test.go` changes to `ototteru no wa` on purpose.
- **Existing songs** keep their stored romaji until the user runs Romanize again in the editor. Scraped and manual romaji stay protected. No migration is needed.
- **Not included:** choosing between valid readings, such as 身体 as `karada` instead of `shintai`. The dictionary cannot know how a word is sung.

## AI quality

Separate features, in this order. Evaluation comes first so the later ones can be measured.

| ID | Work | Done when |
| --- | --- | --- |
| RM-40 | Evaluation: a developer command that translates a fixed set of songs, scores the results, and compares them with an earlier run. | Two models or prompts can be compared with one command, and the report shows scores, duration, and failures per song. |
| RM-41 | AI reviewer: after a translation, a second request reads the original and the result, and marks doubtful lines with a short reason. | Doubtful lines can be stepped through first. Other lines stay unchecked, the reviewer never changes text, and its failure does not affect the translation. |
| RM-42 | Retrieval (RAG): find earlier corrections of similar lines with embeddings, and send the best few as examples. | RM-40 compares results with and without retrieval. Translation still works when retrieval fails or finds nothing. |
| RM-43 | Revision assistant: the user describes a change, such as "make the chorus more poetic". The AI uses tools to read and search the lines, then proposes changes. | Nothing is saved until the user accepts a line. Rejected and untouched lines stay the same, and an edit made meanwhile wins. |
| RM-44 | AI monitoring: duration, failures, fallbacks, tokens, and cost per model over time. | Figures come from real runs, unknown token counts or costs are shown as unknown, and no lyrics or keys are stored. |

- **RM-40:** do not commit copyrighted lyrics. Use original or public-domain text, or keep the songs outside Git. A model should not be the only judge of its own output; include reference translations approved by a person. The songs are original lyrics written for this purpose and kept in the repository. Mark references as drafts until the owner approves them.
- **RM-41:** measure how many real mistakes it finds and how many good lines it marks. It adds one request per translation.
- **RM-42:** see [ADR-023](decisions.md#adr-023-retrieval-uses-only-corrections-the-owner-approved). A correction is a line where the stored AI suggestion and the manual translation differ. The owner lists and approves corrections with a command on the server; nothing is approved by default. Match the language pair, treat examples as data and not as instructions, and never use the evaluation songs as examples. Start with a similarity search in the server over SQLite data; a separate vector database is not needed at this size.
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
