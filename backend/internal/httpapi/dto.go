package httpapi

import "time"

// SearchResultDTO is one candidate returned by GET /api/search.
type SearchResultDTO struct {
	LrclibID        int64  `json:"lrclib_id"`
	Title           string `json:"title"`
	Artist          string `json:"artist"`
	Album           string `json:"album"`
	DurationMs      int64  `json:"duration_ms"`
	Instrumental    bool   `json:"instrumental"`
	HasSyncedLyrics bool   `json:"has_synced_lyrics"`
}

// ImportTrackRequest is the body of POST /api/tracks/import.
type ImportTrackRequest struct {
	LrclibID int64 `json:"lrclib_id" binding:"required"`
}

// ImportLRCRequest is the body of POST /api/tracks/import-lrc. Title and
// Artist fall back to the [ti:] and [ar:] tags in the text.
type ImportLRCRequest struct {
	LRC    string `json:"lrc" binding:"required"`
	Title  string `json:"title"`
	Artist string `json:"artist"`
}

// LineDTO is one synced lyric line as exposed by the API.
type LineDTO struct {
	ID        uint   `json:"id"`
	LineIndex int    `json:"line_index"`
	TimeMs    int64  `json:"time_ms"`
	Timestamp string `json:"timestamp"`
	Original  string `json:"original"`
	Romanized string `json:"romanized"`
	// RomanizedSource is "internal" | "scrape" | "" (never romanized) — see
	// db.Line.RomanizedSource.
	RomanizedSource string `json:"romanized_source,omitempty"`
	Translation     string `json:"translation"`
	// TranslationLang is Translation's language code (e.g. "en"), set only
	// when Translation came from a scrape source — see db.Line.TranslationLang.
	TranslationLang string `json:"translation_lang,omitempty"`
	Method          string `json:"method"`
	NeedsReview     bool   `json:"needs_review"`
	// ScrapeContext surfaces the raw scraped neighborhood a scrape-aligned
	// Translation/Romanized was actually read from — see db.Line.ScrapeContext
	// and LineScrapeContextsDTO. Nil until this line has gone through a
	// scrape+align at least once.
	ScrapeContext *LineScrapeContextsDTO `json:"scrape_context,omitempty"`
	// Review is the AI reviewer's doubt. Only sent with a whole track and with
	// a translation run.
	Review *LineReviewDTO `json:"review,omitempty"`
}

// LineReviewDTO is why the AI reviewer doubts a line. It applies only while the
// line still has Translation.
type LineReviewDTO struct {
	Reason      string `json:"reason"`
	Translation string `json:"translation"`
}

// LineScrapeContextDTO is one field's (Translation's or Romanized's) raw
// scraped match plus its immediate neighbors in the scraped source text —
// see internal/align.Context, which this directly mirrors for JSON
// storage/transport (kept as its own type rather than reusing
// internal/align.Context so httpapi doesn't need every caller of this DTO
// to import that package). Prev/Next are "" when there's no neighbor on
// that side (start/end of the scraped text).
type LineScrapeContextDTO struct {
	Prev    string `json:"prev,omitempty"`
	Matched string `json:"matched,omitempty"`
	Next    string `json:"next,omitempty"`
}

// LineScrapeContextsDTO bundles the scraped-neighborhood context for both
// fields Align can independently populate on a line — Translation from
// ScrapeSource.RawText, Romanized from ScrapeSource.RawRomanized (only
// utatime.com sources provide the latter — see internal/scrape/utatime.go).
// Either may be nil if that field wasn't part of the align call that last
// touched this line.
type LineScrapeContextsDTO struct {
	Translation *LineScrapeContextDTO `json:"translation,omitempty"`
	Romanized   *LineScrapeContextDTO `json:"romanized,omitempty"`
	// AI is a machine-translated reference for this line's Original text —
	// see handleGetAIReference. Unlike Translation/Romanized above (a
	// heuristic guess at which raw scraped line goes where), this is always
	// correctly positioned by construction: it's a direct MT call on this
	// exact line, not an alignment guess — which is the point of it. It
	// exists specifically so a reviewer who can't read the original lyric's
	// language still has *something* in their own language to sanity-check
	// a scrape-derived Translation against, rather than having to trust the
	// alignment heuristic blind. "" until an AI reference has been
	// requested for this line.
	AI string `json:"ai,omitempty"`
}

// AIReferenceRequest is the body of POST /api/tracks/:id/ai-reference.
// TargetLang should normally match whatever language the scrape-derived
// Translation is already in (Line.TranslationLang) so the two are actually
// comparable — the frontend is expected to infer that rather than asking
// the user. LineIDs empty means every line with non-empty Original.
type AIReferenceRequest struct {
	TargetLang string `json:"target_lang" binding:"required"`
	LineIDs    []uint `json:"line_ids"`
}

// AIReferenceResponse reports the outcome of an AI-reference batch — same
// shape as TranslateRunDTO, reused here rather than shared with it since
// the two endpoints' semantics differ enough (this one never touches
// Translation/Method) to keep confusing them.
type AIReferenceResponse struct {
	Lines       []LineDTO `json:"lines"`
	CacheHits   int       `json:"cache_hits"`
	CacheMisses int       `json:"cache_misses"`
	Failed      []struct {
		LineID uint   `json:"line_id"`
		Error  string `json:"error"`
	} `json:"failed,omitempty"`
}

// TrackDTO is a full track with its lines, as returned by GET /api/tracks/:id
// and POST /api/tracks/import.
type TrackDTO struct {
	ID         string    `json:"id"`
	LrclibID   string    `json:"lrclib_id,omitempty"`
	Title      string    `json:"title"`
	Artist     string    `json:"artist"`
	Album      string    `json:"album"`
	DurationMs int64     `json:"duration_ms"`
	Language   string    `json:"language"`
	Source     string    `json:"source"`
	Lines      []LineDTO `json:"lines"`
}

// TrackSummaryDTO is a track without its lines, used for list views.
type TrackSummaryDTO struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	Artist     string `json:"artist"`
	Album      string `json:"album"`
	DurationMs int64  `json:"duration_ms"`
	Language   string `json:"language"`
	Source     string `json:"source"`
}

// UpdateTrackRequest is the body of PUT /api/tracks/:id. All fields optional
// (partial update) — nil pointer means "leave unchanged".
type UpdateTrackRequest struct {
	Title    *string `json:"title"`
	Artist   *string `json:"artist"`
	Album    *string `json:"album"`
	Language *string `json:"language"`
}

// UpdateLineRequest is the body of PUT /api/tracks/:id/lines/:lineId.
// Editing Translation snapshots the line's current Translation/Method into
// SuggestedTranslation/SuggestedMethod (unless it's already "manual", so a
// second manual edit doesn't overwrite the original auto-generated
// suggestion) and sets Method to "manual" — see handleUpdateLine. Editing
// Romanized sets RomanizedSource to "manual", protecting it from later
// being overwritten by a bulk Romanize the same way a "scrape" source is.
type UpdateLineRequest struct {
	Original  *string `json:"original"`
	Romanized *string `json:"romanized"`
	// Timestamp is "[mm:ss.xx]". It also sets the time, which cannot be sent.
	Timestamp   *string `json:"timestamp"`
	Translation *string `json:"translation"`
	// NeedsReview lets a reviewer confirm a flagged line as-is (false)
	// without editing it, so its method (mt/ai/scrape) is kept.
	NeedsReview *bool `json:"needs_review"`
}

// TranslateSource selects what text handleTranslateTrack feeds to
// the AI as the source of each line.
type TranslateSource string

const (
	// TranslateSourceOriginal translates from Line.Original (the original
	// lyric text), same as before this field existed — the default.
	TranslateSourceOriginal TranslateSource = "original"
	// TranslateSourceScrape translates from Line.Translation on lines whose
	// Method is "scrape" (chaining off an already-scraped translation, e.g.
	// EN from utatime.com, instead of the original lyric).
	// Lines without scrape data fall back to
	// TranslateSourceOriginal so the batch still completes for them.
	TranslateSourceScrape TranslateSource = "scrape"
)

// TranslateRequest is the body of POST /api/tracks/:id/translate.
type TranslateRequest struct {
	TargetLang string `json:"target_lang" binding:"required"`
	LineIDs    []uint `json:"line_ids"` // empty = translate all lines
	// Source picks what text to translate from — see TranslateSource.
	// Defaults to TranslateSourceOriginal when empty.
	Source TranslateSource `json:"source"`
	// Instructions is an optional style note for the AI, e.g. "more poetic".
	Instructions string `json:"instructions"`
}

// TranslateFailure is one line that was not translated. Error is a reason
// code (internal/llmerr, or "same_language"), not a message.
type TranslateFailure struct {
	LineID uint   `json:"line_id"`
	Error  string `json:"error"`
}

// TranslateRunDTO is a running or finished translation. Failures of the AI are
// reported in Failed, not as an HTTP error. Target, source, and instructions
// are included so the failed lines can be retried with the same settings.
type TranslateRunDTO struct {
	ID           string          `json:"id"`
	Status       string          `json:"status"` // "running" or "finished"
	Model        string          `json:"model"`
	ElapsedMs    int64           `json:"elapsed_ms"`
	TargetLang   string          `json:"target_lang"`
	Source       TranslateSource `json:"source"`
	Instructions string          `json:"instructions,omitempty"`

	Lines  []LineDTO          `json:"lines"`
	Failed []TranslateFailure `json:"failed,omitempty"`
	// SkippedManual counts lines kept because the user wrote them.
	SkippedManual int `json:"skipped_manual,omitempty"`
	// SkippedChanged counts lines edited while the AI was still working.
	SkippedChanged int `json:"skipped_changed,omitempty"`
	// Review is "running", "done", "failed", or "limited": the second AI request
	// that marks doubtful lines, made after Status is "finished".
	Review string `json:"review,omitempty"`
	// RetryAt is when a daily limit that stopped the run resets.
	RetryAt *time.Time `json:"retry_at,omitempty"`
	// Doubts counts the lines a finished review doubted.
	Doubts int `json:"doubts,omitempty"`
}

// QuotaDTO is how much of a daily limit is used.
type QuotaDTO struct {
	Used  int `json:"used"`
	Limit int `json:"limit"`
}

// ClientDTO is where the server read the request's address. Address is only
// filled in for the owner: with a wrong proxy setting it could be a proxy's.
type ClientDTO struct {
	Source  string `json:"source"` // a header name, or "connection"
	Address string `json:"address"`
	Public  bool   `json:"public"`
}

// LimitsDTO is the response of GET /api/limits.
type LimitsDTO struct {
	Visitor QuotaDTO  `json:"visitor"`
	Server  QuotaDTO  `json:"server"`
	ResetAt time.Time `json:"reset_at"`
	// OwnerAccess is whether this server has an owner key, Owner whether the
	// request's key is it, and KeyLocked that too many wrong ones were sent.
	OwnerAccess bool      `json:"owner_access"`
	Owner       bool      `json:"owner"`
	KeyLocked   bool      `json:"key_locked"`
	Client      ClientDTO `json:"client"`
}

// RevisionRequest is the body of POST /api/tracks/:id/revise.
type RevisionRequest struct {
	Instruction string `json:"instruction" binding:"required"`
}

// DecisionRequest accepts or rejects one proposal of a revision run.
type DecisionRequest struct {
	RunID string `json:"run_id" binding:"required"`
}

// RevisionRunDTO is a running or finished revision with the proposals nobody
// has decided on. Error is a reason code (internal/llmerr).
type RevisionRunDTO struct {
	ID          string        `json:"id"`
	Status      string        `json:"status"` // "running" or "finished"
	Model       string        `json:"model"`
	Instruction string        `json:"instruction"`
	Proposals   []ProposalDTO `json:"proposals"`
	Error       string        `json:"error,omitempty"`
	// Cut means a limit stopped the model before it was done.
	Cut bool `json:"cut,omitempty"`
	// RetryAt is set when that was a daily limit, and says when it resets.
	RetryAt *time.Time `json:"retry_at,omitempty"`
}

// ProposalDTO is one proposed line. Current is the translation the model read.
type ProposalDTO struct {
	LineID      uint   `json:"line_id"`
	Timestamp   string `json:"timestamp"`
	Original    string `json:"original"`
	Current     string `json:"current"`
	Translation string `json:"translation"`
	Reason      string `json:"reason"`
}

// UsageDTO is the total of one model, over a period or on one Day. Tokens and
// cost cover TokenRequests and CostRequests of the Requests only.
type UsageDTO struct {
	Day           string  `json:"day,omitempty"`
	Model         string  `json:"model"`
	Requests      int64   `json:"requests"`
	Failures      int64   `json:"failures"`
	Fallbacks     int64   `json:"fallbacks"`
	DurationMs    int64   `json:"duration_ms"` // summed
	TokenRequests int64   `json:"token_requests"`
	InputTokens   int64   `json:"input_tokens"`
	OutputTokens  int64   `json:"output_tokens"`
	CostRequests  int64   `json:"cost_requests"`
	Cost          float64 `json:"cost"` // US dollars
}

// AIStatsResponse is the body of GET /api/ai-stats. Days are newest first.
type AIStatsResponse struct {
	Models []UsageDTO `json:"models"`
	Days   []UsageDTO `json:"days"`
}

// TranslationAttempt is one model that failed during a run.
type TranslationAttempt struct {
	Model  string `json:"model"`
	Reason string `json:"reason"` // internal/llmerr code
}

// TranslationLogDTO is one entry of GET /api/tracks/:id/translation-logs, see
// db.TranslationLog.
type TranslationLogDTO struct {
	ID         uint      `json:"id"`
	CreatedAt  time.Time `json:"created_at"`
	TargetLang string    `json:"target_lang"`
	Status     string    `json:"status"`
	Model      string    `json:"model"`
	// Attempts lists the models that failed, in order.
	Attempts        []TranslationAttempt `json:"attempts,omitempty"`
	LinesTotal      int                  `json:"lines_total"`
	LinesTranslated int                  `json:"lines_translated"`
	LinesFailed     int                  `json:"lines_failed"`
	DurationMs      int64                `json:"duration_ms"`
	// Review and Doubts say how the check for doubtful lines ended, see
	// db.TranslationLog.
	Review string `json:"review,omitempty"`
	Doubts int    `json:"doubts"`
}

// ClearTranslationRequest is the body of POST /api/tracks/:id/translate/clear.
type ClearTranslationRequest struct {
	LineIDs []uint `json:"line_ids"` // empty = clear all lines
}

// ClearTranslationResponse reports every line actually cleared (lines that
// were already empty/method "none" are left out).
type ClearTranslationResponse struct {
	Lines []LineDTO `json:"lines"`
}

// RomanizeResponse reports the outcome of a romanize batch. SkippedCount
// counts lines left untouched because they already carry a scrape-sourced or
// manually-edited romanization (see db.Line.RomanizedSource) — those are
// trusted over this app's internal kagome/gojp-kana pipeline, so they're
// never overwritten by a bulk Romanize.
type RomanizeResponse struct {
	Lines        []LineDTO `json:"lines"`
	SkippedCount int       `json:"skipped_count,omitempty"`
}

// ScrapeTrackRequest is the body of POST /api/tracks/:id/scrape.
// SourceURL is optional: leave it empty to have the backend try guessing a
// utatime.com URL from the track's title/artist first (see
// internal/scrape/utatime.go); if that guess fails, or for any other site,
// pass the page URL the user found themselves.
type ScrapeTrackRequest struct {
	SourceURL string `json:"source_url"`
}

// ScrapeTrackResponse is stage 1 of scrape + align: raw extracted text, not yet
// aligned to any line. ResolvedURL is always populated — it's either the
// SourceURL the caller passed, or the URL auto-discovery guessed and
// successfully fetched.
type ScrapeTrackResponse struct {
	ScrapeSourceID uint   `json:"scrape_source_id"`
	ResolvedURL    string `json:"resolved_url"`
	RawText        string `json:"raw_text"`
	// Language is RawText's language code, auto-detected only for
	// utatime.com (from its picked translation subtab); empty for any other
	// site — the frontend should then prompt the user to fill it in (see
	// AlignTrackRequest.Language) before relying on it for the
	// same-language checks in handleTranslateTrack.
	Language       string `json:"language,omitempty"`
	RawRomanized   string `json:"raw_romanized,omitempty"` // only present for sources that provide one, e.g. utatime.com
	AutoDiscovered bool   `json:"auto_discovered"`
}

// AlignTrackRequest is the body of POST /api/tracks/:id/align. Language is
// optional and only meant to fill in a scrape source that came back with an
// empty ScrapeTrackResponse.Language (i.e. every non-utatime.com source) —
// when set, it overwrites the stored ScrapeSource.Language before aligning.
type AlignTrackRequest struct {
	ScrapeSourceID uint   `json:"scrape_source_id" binding:"required"`
	Language       string `json:"language,omitempty"`
}

// AlignTrackResponse is stage 2 of scrape + align: lines updated with the
// heuristically-aligned translation, all flagged needs_review.
type AlignTrackResponse struct {
	Lines []LineDTO `json:"lines"`
	// SkippedManual counts lines whose translation the user wrote.
	SkippedManual int `json:"skipped_manual,omitempty"`
}

// ResetTrackResponse reports every line after POST /api/tracks/:id/reset
// wipes translation/romanization/method progress back to pristine (just the
// imported original text + timestamps, same as right after import).
type ResetTrackResponse struct {
	Lines []LineDTO `json:"lines"`
}
