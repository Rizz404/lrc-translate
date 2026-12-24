export const en = {
  common: {
    language: "Language",
  },

  search: {
    tagline:
      "Search for a song or paste your own LRC. AI translates it, and you only check the lines that need it.",
    modeLabel: "How to start",
    modeSearch: "Search a song",
    modePaste: "Paste LRC",
    placeholder: "Search song title",
    label: "Song title",
  },

  candidates: {
    empty: "No results. Try another title, or paste your own LRC.",
    noAlbum: "No album",
    noSyncedLyrics: "No synced lyrics, so it can't be opened",
  },

  editor: {
    back: "Back",
    resetScrape: "Reset scrape search",
    resetScrapeTitle:
      "Clear the scrape search results (URL, raw text, alignment status) without changing lines that are already aligned",
    lineCount_one: "{{count}} line",
    lineCount_other: "{{count}} lines",
    tools: "More tools",
    resetAll: "Reset all lines",
    resetAllTitle:
      "Removes every translation and romanization. Lyrics and timestamps stay.",
    resetAllConfirm:
      "Remove every translation and romanization in this song? This cannot be undone.",
    reviewSummary_one: "{{count}} line needs a check",
    reviewSummary_other: "{{count}} lines need a check",
    reviewSummaryDoubtful_one: "{{count}} to check, {{doubtful}} doubtful",
    reviewSummaryDoubtful_other: "{{count}} to check, {{doubtful}} doubtful",
    reviewDone: "Every translation is checked",
    reviewPosition: "{{current}} of {{total}} to check",
    reviewExplain:
      "A dotted underline means nobody has checked that translation yet. It is not necessarily wrong, but a translation from the web can sit on the wrong line.",
    reviewPrev: "Previous line to check",
    reviewNext: "Next line to check",
  },

  line: {
    gap: "Break without lyrics, {{time}}",
    openLabel: "Line {{time}}",
    translationPlaceholder: "Write a translation",
    timestampLabel: "Timestamp",
    lyricLabel: "Lyric",
    translationLabel: "Translation",
    needsReview: "Needs a check",
    doubtful: "Doubtful",
    unchecked: "not checked",
    markChecked: "Looks right",
    edit: "Edit",
    revert: "Restore suggestion",
    close: "Close",
    saved: "Saved",
  },

  method: {
    none: "Not translated",
    mt: "Machine translation",
    ai: "AI translation",
    scrape: "Translation from the web, position is a guess",
    manual: "Edited by hand",
  },

  copyBar: {
    title: "Export options",
    copy: "Copy",
    copied: "Copied",
    download: "Download",
    copyFailed: "Couldn't copy. Use Download instead.",
    mainLyricHint: "The main lyric follows what the editor shows now: <mode>{{mode}}</mode>.",
    includeTranslation: "Include translation",
    includeTranslationHint: "Added as a second line at the same timestamp.",
    wrapInParens: 'Wrap in parentheses "( )"',
  },

  romanize: {
    button: "Create romaji again",
    original: "Original",
    romaji: "Romaji",
    modeLabel: "Lyric display",
    protectedNote_one:
      "{{count}} line uses official romaji or your edit, and won't be overwritten.",
    protectedNote_other:
      "{{count}} lines use official romaji or your edits, and won't be overwritten.",
    done_one: "Romaji created for {{count}} line.",
    done_other: "Romaji created for {{count}} lines.",
    aiButton: "Create romaji with AI",
    aiHint: "AI reads the whole song to choose readings. Official romaji and your edits are kept.",
    aiRunning: "Creating romaji…",
    aiRunningModel: "Creating romaji with {{model}}…",
    aiDone_one: "AI romaji created for {{count}} line.",
    aiDone_other: "AI romaji created for {{count}} lines.",
    aiFailed: "No romaji was changed.",
    aiInterrupted: "Stopped by a server restart. Try again.",
  },

  translate: {
    barLabel: "Translation and review",
    button: "Translate",
    start: "Start translating",
    cancel: "Cancel",
    targetLabel: "Target language",
    sourceLabel: "Translation source",
    sourceScrape: "Translation from the web",
    sourceOriginal: "Original lyrics",
    alreadyInLang: " (already in this language)",
    blockedOriginal: "is the same as the original lyrics' language",
    blockedScrape: "is the same as the scraped result's language",
    clear: "Clear translation",
    clearTitle: "The target language {{reason}}. Pick another language, or clear the translation.",
    instructionsLabel: "Instructions for the AI",
    instructionsPlaceholder: "e.g. more poetic, keep names as they are",
    retryFailed_one: "Retry {{count}} failed line",
    retryFailed_other: "Retry {{count}} failed lines",
    skippedManual_one: "{{count}} line you edited was kept.",
    skippedManual_other: "{{count}} lines you edited were kept.",
    skippedChanged_one: "{{count}} line changed meanwhile was left alone.",
    skippedChanged_other: "{{count}} lines changed meanwhile were left alone.",
    captionModel: "Translating with {{model}}. You can leave this page, it keeps running.",
    captionShort: "Translating with {{model}}…",
    busy: "The server is busy with other translations. Try again in a moment.",
    interrupted: "The translation was interrupted by a server restart. Try again.",
    captionDefault: "Translating…",
    reviewNone: "No doubtful lines found.",
    reviewFound_one: "{{count}} doubtful line found.",
    reviewFound_other: "{{count}} doubtful lines found.",
    reviewRunning: "Looking for doubtful lines…",
    reviewFailed: "The check for doubtful lines didn't run.",
    reviewLimited: "The check for doubtful lines didn't run: the daily AI limit was used up.",
    result_one: "{{count}} line translated · done in {{elapsed}}.",
    result_other: "{{count}} lines translated · done in {{elapsed}}.",
    resultWithFailed_one:
      "{{count}} line translated, {{failed}} failed · done in {{elapsed}}.",
    resultWithFailed_other:
      "{{count}} lines translated, {{failed}} failed · done in {{elapsed}}.",
  },

  scrape: {
    title: "Advanced: import a published translation from the web",
    disclaimer:
      'Last resort - use Translate (AI) first. This places a published translation by position only, so lines can end up paired with the wrong lyric while still looking sensible. The result is always marked <em>"needs a check"</em>, never verified.',
    auto: "Auto search (utatime.com)",
    align: "Apply Alignment",
    languagePrompt:
      "This site isn't utatime.com - the scraped language can't be detected automatically. Enter its language code (e.g. <code>en</code>) so the translate feature knows which language this is:",
    languagePlaceholder: "en",
    autoDiscovered: "Found automatically: ",
    source: "Source: ",
    romanizedTaken:
      "The site's official romanization was captured too - it will replace the automatic romanization on aligned lines.",
    showRaw_one: "Show raw scraped text ({{count}} line)",
    showRaw_other: "Show raw scraped text ({{count}} lines)",
    hideRaw_one: "Hide raw scraped text ({{count}} line)",
    hideRaw_other: "Hide raw scraped text ({{count}} lines)",
    aligned_one:
      "{{count}} line aligned (translation). Check the lines with a dotted underline.",
    aligned_other:
      "{{count}} lines aligned (translation). Check the lines with a dotted underline.",
    alignedWithRomanized_one:
      "{{count}} line aligned (translation + romanization). Check the lines with a dotted underline.",
    alignedWithRomanized_other:
      "{{count}} lines aligned (translation + romanization). Check the lines with a dotted underline.",
    pasteLink: "or paste a page link yourself",
    pasteLinkPrompt:
      "Find a page with this song's translation yourself, then paste its link:",
    urlPlaceholder: "https://…",
    scrapePage: "Scrape this page",
  },

  lrcImport: {
    textLabel: "LRC text",
    upload: "Upload .lrc file",
    title: "Title",
    artist: "Artist",
    optional: "Optional",
    createAndTranslate: "Create & translate",
    createOnly: "Create without translating",
    noTimestamps: "No timestamps found. Each line should look like [00:12.34]lyrics.",
    tooLarge: "This LRC is too large. The limit is 200 KB.",
    tooManyLines: "This LRC has too many lines. The limit is 500.",
    notUtf8: "Can't read this file. Save it as UTF-8 text, or paste the lyrics instead.",
  },

  recent: {
    title: "Recent songs",
    remove: "Remove {{title}} from this list",
    hint: "Saved only in this browser. Removing a song here does not delete it.",
  },

  revise: {
    title: "Revise the translation with AI",
    label: "What should change?",
    placeholder: "e.g. make the chorus more poetic",
    button: "Propose changes",
    running: "Reading the song…",
    runningModel: "Reading the song with {{model}}…",
    proposals_one: "{{count}} proposed change. Nothing is saved until you accept it.",
    proposals_other: "{{count}} proposed changes. Nothing is saved until you accept them.",
    none: "No changes left to decide.",
    cut: "The AI stopped at its limit, so there may be more to change.",
    cutDaily: "It was cut short: the daily AI limit is used up. Try again after {{time}}.",
    failed: "No changes were proposed.",
    now: "Now:",
    proposed: "Proposed:",
    accept: "Accept",
    reject: "Reject",
    changed: "You changed this line since, so your text is kept.",
  },

  history: {
    title: "AI translation history",
    success: "Succeeded",
    partial: "Partly failed",
    failed: "Failed",
    lines: "{{done}} of {{total}} lines",
    model: "Model: {{model}}",
    attempt: "{{model}} failed:",
  },

  reason: {
    not_configured: "AI translation isn't set up on this server.",
    unavailable: "The AI server can't be reached. It may be offline.",
    timeout: "The AI took too long to answer.",
    rate_limited: "The AI's usage limit has been reached. Try again later.",
    auth: "The AI rejected this server's access key.",
    rejected: "The AI rejected the request.",
    bad_response: "The AI's answer was incomplete or in the wrong format. Try again.",
    canceled: "Translation stopped because the page was closed or the connection dropped.",
    other: "Something unexpected went wrong. Try again.",
    same_language: "This line is already in the target language.",
    visitor_limit: "Today's limit of AI requests per visitor is used up.",
    server_limit: "This server's daily limit of AI requests is used up.",
  },

  limits: {
    title: "Daily AI limit",
    visitor: "You: {{used}} of {{limit}} AI requests used today.",
    owner: "Owner key active: only the limit for the whole server applies to you.",
    server: "Everyone together: {{used}} of {{limit}}.",
    reset: "Starts again {{time}}.",
    explain:
      "Each request sent to the AI counts, including retries. One translation usually takes two: the translation and the check for doubtful lines. A revision takes several.",
    keyLabel: "Owner key",
    save: "Save key",
    remove: "Remove key from this browser",
    rejected: "That key wasn't accepted.",
    locked: "Too many wrong keys. Try again in an hour.",
    address: "The server reads your address as {{address}} (from: {{source}}).",
  },

  errors: {
    retryAt: "Try again after {{time}}.",
    network: "Can't reach the server. Check your connection and try again.",
    notFound: "Not found. It may have been deleted.",
    server: "Something went wrong on the server. Try again in a moment. ({{detail}})",
  },
};
