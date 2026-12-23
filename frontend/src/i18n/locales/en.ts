export const en = {
  common: {
    language: "Language",
  },

  search: {
    tagline:
      "Find a song or paste your own LRC, and let AI translate it line by line - all in one editor.",
    modeLabel: "How to start",
    modeSearch: "Search a song",
    modePaste: "Paste LRC",
    placeholder: "Search song title…",
    label: "Song title",
  },

  candidates: {
    empty: "No results. Try another title.",
    noAlbum: "no album",
    noSyncedLyrics: "no synced lyrics",
  },

  editor: {
    back: "Search another song",
    resetScrape: "Reset scrape search",
    resetScrapeTitle:
      "Clear the scrape search results (URL, raw text, alignment status) without changing lines that are already aligned",
    resetAll: "Reset all lines",
    resetAllTitle:
      "Remove all romanization/translation and restore every line to the original LRC",
    resetAllConfirm:
      "Remove all romanization/translation and restore every line to the original LRC? This cannot be undone.",
    reviewSummary_one: "{{count}} line needs a check",
    reviewSummary_other: "{{count}} lines need a check",
    reviewHint: "Edit a line, or mark it as checked if it's already right.",
    reviewWhy: "Why?",
    reviewExplain:
      "These lines come from machine/AI translation, or from a scraped translation whose position is only a guess and may be paired with the wrong original line. They're not necessarily wrong, but nobody has confirmed them yet.",
    reviewPosition: "{{current}} of {{total}}",
    reviewPrev: "Previous line to check",
    reviewNext: "Next line to check",
  },

  line: {
    translationPlaceholder: "Translation…",
    revertTitle: "Revert to the initial suggestion (if any)",
    timestampLabel: "Timestamp",
    lyricLabel: "Lyric",
    translationLabel: "Translation",
    needsReview: "Needs a check",
    markChecked: "Mark as checked",
    saved: "Saved",
  },

  method: {
    none: "not translated",
    mt: "MT",
    ai: "AI",
    scrape: "scrape",
    manual: "manual",
  },

  copyBar: {
    copy: "Copy LRC",
    copied: "Copied!",
    download: "Download .lrc",
    options: "Export options",
    copyFailed: "Failed to copy to clipboard. Select the text manually.",
    mainLyricHint:
      "The main lyric follows what the editor currently shows: <mode>{{mode}}</mode> - change it with the Original/Romaji toggle next to Romanize.",
    includeTranslation: "Include translation",
    includeTranslationHint: "Added as a second line at the same timestamp.",
    wrapInParens: 'Wrap in parentheses "( )"',
  },

  romanize: {
    button: "Romanize",
    original: "Original",
    romaji: "Romaji",
    modeLabel: "Lyric display",
    protectedTitle_one:
      "{{count}} line already uses official/manual romanization - it won't be overwritten, only the other lines are processed.",
    protectedTitle_other:
      "{{count}} lines already use official/manual romanization - they won't be overwritten, only the other lines are processed.",
    protectedNote_one:
      "{{count}} line with official/manual romanization - won't be overwritten",
    protectedNote_other:
      "{{count}} lines with official/manual romanization - won't be overwritten",
    kept_one: "{{count}} line kept",
    kept_other: "{{count}} lines kept",
  },

  translate: {
    button: "Translate",
    targetLabel: "Target language",
    sourceLabel: "Translation source",
    sourceScrape: "From scrape data",
    sourceScrapeTitle:
      "Translate from the existing scraped translation, not the original lyrics",
    sourceOriginal: "From original lyrics",
    sourceOriginalTitle:
      "Translate from the original lyrics. Lines you edited are kept.",
    alreadyInLang: " (already in this language)",
    blockedOriginal: "is the same as the original lyrics' language",
    blockedScrape: "is the same as the scraped result's language",
    clear: "Clear translation",
    clearTitle: "Target language {{reason}} - clear the translation instead",
    instructionsLabel: "Instructions for the AI",
    instructionsPlaceholder: "e.g. more poetic, keep names as they are",
    retryFailed_one: "Retry {{count}} failed line",
    retryFailed_other: "Retry {{count}} failed lines",
    skippedManual_one: "{{count}} line you edited was kept.",
    skippedManual_other: "{{count}} lines you edited were kept.",
    skippedChanged_one: "{{count}} line changed meanwhile was left alone.",
    skippedChanged_other: "{{count}} lines changed meanwhile were left alone.",
    inProgress: "Translating… {{elapsed}}",
    captionLocalLlm:
      "Translating with a local LLM{{model}} - the longer the song, the longer it takes (can be several minutes for a full song).",
    captionGemini: "Translating with Gemini{{model}}…",
    captionDefault: "Translating…",
    result_one: "{{count}} line translated · done in {{elapsed}}.",
    result_other: "{{count}} lines translated · done in {{elapsed}}.",
    resultWithFailed_one:
      "{{count}} line translated, {{failed}} failed · done in {{elapsed}}.",
    resultWithFailed_other:
      "{{count}} lines translated, {{failed}} failed · done in {{elapsed}}.",
    errorAfter: "{{message}} (after {{elapsed}})",
    cleared_one: "Translation cleared on {{count}} line",
    cleared_other: "Translation cleared on {{count}} lines",
  },

  scrape: {
    title: "Advanced: import a published translation from the web",
    disclaimer:
      'Last resort - use Translate (AI) first. This places a published translation by position only, so lines can end up paired with the wrong lyric while still looking sensible. The result is always marked <em>"needs review"</em>, never verified.',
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
      "{{count}} line aligned (translation) - check them one by one, lines are marked amber below.",
    aligned_other:
      "{{count}} lines aligned (translation) - check them one by one, lines are marked amber below.",
    alignedWithRomanized_one:
      "{{count}} line aligned (translation + romanization) - check them one by one, lines are marked amber below.",
    alignedWithRomanized_other:
      "{{count}} lines aligned (translation + romanization) - check them one by one, lines are marked amber below.",
    pasteLink: "or paste a page link manually →",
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

  history: {
    title: "AI translation history",
    success: "Succeeded",
    partial: "Partly failed",
    failed: "Failed",
    lines: "{{done}} of {{total}} lines",
    model: "Model: {{model}}",
    fallback: "Used as a fallback because {{model}} failed.",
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
  },

  errors: {
    network: "Can't reach the server. Check your connection and try again.",
    notFound: "Not found. It may have been deleted.",
    server: "Something went wrong on the server. Try again in a moment. ({{detail}})",
  },
};
