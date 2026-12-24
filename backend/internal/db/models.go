// Package db defines the GORM models and database connection setup.
//
// Portability rules (see docs/decisions.md, ADR-002): only plain Go types (string,
// int64, bool, time.Time) are used so GORM maps them to native column types
// per dialect (sqlite/postgres/mysql) without custom `gorm:"type:..."` tags.
// Track.ID is an app-generated UUID string rather than relying on any
// database's autoincrement/rowid semantics.
package db

import "time"

// Method tags who/what produced a line's translation.
type Method string

const (
	MethodNone Method = "none"
	// MethodMT marks translations made by LibreTranslate, which has been
	// removed. Nothing sets it anymore; it stays for existing data.
	MethodMT Method = "mt"
	// MethodAI is set by handleTranslateTrack.
	MethodAI     Method = "ai"
	MethodScrape Method = "scrape"
	MethodManual Method = "manual"
)

// TrackSource identifies where a track's base LRC came from.
type TrackSource string

const (
	SourceLRCLIB TrackSource = "lrclib"
	SourceManual TrackSource = "manual"
)

// Track is a song with synced lyrics.
type Track struct {
	ID           string `gorm:"primaryKey"`
	LrclibID     string
	Title        string
	Artist       string
	Album        string
	DurationMs   int64
	Language     string
	Source       TrackSource
	RawSyncedLrc string `gorm:"type:text"`
	CreatedAt    time.Time
	UpdatedAt    time.Time

	Lines []Line `gorm:"constraint:OnDelete:CASCADE"`
}

// Line is a single synced lyric line belonging to a Track.
type Line struct {
	ID        uint   `gorm:"primaryKey"`
	TrackID   string `gorm:"index;not null"`
	LineIndex int
	TimeMs    int64
	Timestamp string // "[mm:ss.xx]"
	Original  string `gorm:"type:text"`
	Romanized string `gorm:"type:text"`
	// RomanizedSource tracks who produced Romanized ("internal" = kagome/gojp-kana
	// pipeline, "scrape" = pulled from a source like utatime.com via alignment,
	// "manual" = user-edited, "" = never romanized). Lets handleRomanizeTrack
	// avoid clobbering a scrape-sourced or manually-corrected romanization —
	// see httpapi/romanize_handler.go, httpapi/scrape_handler.go, and
	// handleUpdateLine in httpapi/tracks_handler.go.
	RomanizedSource string
	Translation     string `gorm:"type:text"`
	// TranslationLang is the language code of whatever's in Translation right
	// now (e.g. "en"), set when Translation comes from a scrape source (see
	// ScrapeSource.Language and httpapi/scrape_handler.go's handleAlignTrack).
	// Empty for method "mt"/"ai"/"manual"/"none" — those either already
	// target the language the caller asked for, or have no known language.
	// Lets handleTranslateTrack in "translate from scrape data" mode chain
	// MT off of this text/language instead of the original lyric, and refuse
	// a same-language no-op translate.
	TranslationLang string
	Method          Method `gorm:"default:none"`

	// Snapshot of the last auto-generated suggestion, taken right before a
	// manual edit overwrites Translation/Method(/TranslationLang). Powers
	// the "revert to suggestion" feature without a full edit-history table.
	SuggestedTranslation     string `gorm:"type:text"`
	SuggestedMethod          Method
	SuggestedTranslationLang string

	// ScrapeContext is a JSON-encoded snapshot (see httpapi.LineScrapeContextsDTO)
	// of the raw scraped line(s) immediately around wherever Translation
	// and/or Romanized were actually matched from during alignment — taken
	// once, at align time (httpapi.handleAlignTrack), from
	// internal/align.AlignWithContext. Empty until a scrape+align has
	// mapped something onto this line. None of Align's heuristic strategies
	// are verified correct (needs_review is always set alongside this), so
	// the editor UI shows this neighborhood next to the line to make a bad
	// guess — e.g. two original lines both mapped to the same scraped
	// line — visible at a glance instead of requiring a manual diff against
	// the full raw scraped text. Kept as a single JSON text column rather
	// than typed columns, consistent with the portability rule at the top
	// of this file (this one shape, not scalar, doesn't map cleanly to a
	// native column type across dialects anyway).
	ScrapeContext string `gorm:"type:text"`

	NeedsReview bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// TranslationCache memoizes MT/AI results across tracks so identical source
// text (e.g. repeated chorus lines) never needs to hit the external API twice.
type TranslationCache struct {
	ID             uint   `gorm:"primaryKey"`
	CacheKey       string `gorm:"uniqueIndex;not null"` // hash(sourceText+sourceLang+targetLang+provider)
	SourceText     string `gorm:"type:text"`
	TranslatedText string `gorm:"type:text"`
	Provider       string
	CreatedAt      time.Time
}

// Outcomes of a translation run, see TranslationLog.
const (
	TranslationSuccess = "success"
	TranslationPartial = "partial"
	TranslationFailed  = "failed"
)

// TranslationLog records one AI translation run so users can see whether it
// worked. It holds a reason code, never the raw error: this data is public.
type TranslationLog struct {
	ID         uint   `gorm:"primaryKey"`
	TrackID    string `gorm:"index;not null"`
	TargetLang string
	Status     string
	Provider   string
	Model      string
	// FallbackFrom is the first model that failed, if another one was used.
	FallbackFrom string
	// Reason is an internal/llmerr code. It is also set on success after a
	// fallback, where it says why the first model failed.
	Reason string
	// Attempts is every failed model with its reason, in order, as JSON (see
	// httpapi.TranslationAttempt). Empty when none failed.
	Attempts        string `gorm:"type:text"`
	LinesTotal      int
	LinesTranslated int
	LinesFailed     int
	DurationMs      int64
	CreatedAt       time.Time
	// Review is how the check for doubtful lines ended: "running", "done",
	// "failed" when it did not run, or "limited" when a daily limit stopped it.
	// Empty when there was nothing to check.
	Review string
	Doubts int // lines it doubted
}

// LineReview is the AI reviewer's doubt about one translated line. It lives in
// the second database file, see docs/decisions.md (ADR-026).
type LineReview struct {
	LineID  uint   `gorm:"primaryKey;autoIncrement:false"`
	TrackID string `gorm:"index;not null"`
	// TextHash is of the original and translation that were reviewed, so the
	// doubt disappears once either changes.
	TextHash  string
	Reason    string `gorm:"type:text"`
	CreatedAt time.Time
}

// ApprovedCorrection is a correction the owner approved as an example for new
// translations (docs/decisions.md, ADR-023). It is a copy, so later edits of
// the line do not change it. It lives in the second database file.
type ApprovedCorrection struct {
	ID          uint   `gorm:"primaryKey"`
	LineID      uint   `gorm:"uniqueIndex;not null"`
	TrackID     string `gorm:"index;not null"`
	SourceLang  string `gorm:"index:idx_correction_pair"`
	TargetLang  string `gorm:"index:idx_correction_pair"`
	Original    string `gorm:"type:text"`
	Suggestion  string `gorm:"type:text"` // what the AI had written
	Translation string `gorm:"type:text"` // what a person changed it to
	// EmbedModel made Vector. Empty until the first translation that needs it.
	EmbedModel string
	Vector     []byte
	CreatedAt  time.Time
}

// AIUsage is the total of one model on one day, for the public monitoring page
// (docs/decisions.md, ADR-024). It must never say which song or what text.
// It lives in the second database file.
type AIUsage struct {
	Day   string `gorm:"primaryKey"` // UTC, "2006-01-02"
	Model string `gorm:"primaryKey"`

	Requests   int64
	Failures   int64
	Fallbacks  int64 // answered after another model failed
	DurationMs int64
	// Tokens and cost cover only the requests that reported them.
	TokenRequests int64
	InputTokens   int64
	OutputTokens  int64
	CostRequests  int64
	Cost          float64
}

// AIQuota counts the AI requests of one day, see docs/decisions.md (ADR-028).
// Visitor is a keyed hash, never an address, or "server" for the total. It
// lives in the second database file, as does AIQuotaSalt.
type AIQuota struct {
	Day      string `gorm:"primaryKey"` // UTC, "2006-01-02"
	Visitor  string `gorm:"primaryKey"`
	Requests int
}

// AIQuotaSalt is the secret the visitors of one day are hashed with.
type AIQuotaSalt struct {
	Day  string `gorm:"primaryKey"`
	Salt []byte
}

// ScrapeSource stores raw scraped text for a track, prior to alignment.
// RawText is translation content; RawRomanized is populated only for
// sources that also expose a romanization (currently just utatime.com,
// which tends to be more accurate than our own kagome/gojp-kana pipeline —
// see internal/scrape/utatime.go).
type ScrapeSource struct {
	ID        uint   `gorm:"primaryKey"`
	TrackID   string `gorm:"index;not null"`
	SourceURL string
	RawText   string `gorm:"type:text"`
	// Language is RawText's language code (e.g. "en"). For utatime.com,
	// filled in automatically from the picked translation subtab (see
	// utatimeLangCode in internal/scrape/utatime.go). For any other site
	// there's no reliable way to detect it, so it starts empty and the user
	// fills it in via AlignTrackRequest.Language before/at align time — see
	// handleAlignTrack.
	Language     string
	RawRomanized string `gorm:"type:text"`
	FetchedAt    time.Time
}
