package httpapi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	appdb "lrc-translate/backend/internal/db"
	"lrc-translate/backend/internal/llmerr"
)

// maxInstructionRunes keeps the user's style note a note, not a second prompt.
const maxInstructionRunes = 300

// reasonSameLanguage marks a line that needs no translation. It sits next to
// the llmerr codes in TranslateResponse.Failed.
const reasonSameLanguage llmerr.Code = "same_language"

// POST /api/tracks/:id/translate { target_lang, line_ids?, source?, instructions? }
func (s *Server) handleTranslateTrack(c *gin.Context) {
	track, err := s.loadTrack(c.Param("id"))
	if err != nil {
		respondTrackLookupError(c, err)
		return
	}

	var req TranslateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	instructions := strings.Join(strings.Fields(req.Instructions), " ")
	if utf8.RuneCountInString(instructions) > maxInstructionRunes {
		c.JSON(http.StatusBadRequest, gin.H{"error": "instructions must be 300 characters or fewer"})
		return
	}

	source := req.Source
	if source == "" {
		source = TranslateSourceOriginal
	}

	// Whole-track guard: track.Language is one value for the entire track,
	// so a target_lang matching it means EVERY TranslateSourceOriginal line
	// would be a same-language no-op translate. Reject upfront with a clear
	// error rather than silently burning AI calls on it — the frontend
	// should offer "hapus translation" (see handleClearTranslation) instead.
	// (TranslateSourceScrape lines are checked per-line below instead, since
	// each line's scrape language can differ.)
	if source == TranslateSourceOriginal && track.Language != "" && track.Language == req.TargetLang {
		c.JSON(http.StatusBadRequest, gin.H{"error": "target_lang sama dengan bahasa lirik asli track ini — gunakan aksi hapus translation, bukan translate"})
		return
	}

	trackLang := track.Language
	if trackLang == "" {
		trackLang = "auto"
	}

	resp := TranslateResponse{Lines: []LineDTO{}}
	fail := func(line appdb.Line, reason llmerr.Code) {
		resp.Failed = append(resp.Failed, TranslateFailure{LineID: line.ID, Error: string(reason)})
	}

	// Grouped by source language rather than one call for the whole track,
	// since TranslateSourceScrape lines can each carry their own language —
	// almost always just one group in practice.
	type queued struct {
		line appdb.Line
		text string
	}
	groups := map[string][]queued{}
	for _, line := range selectLines(track.Lines, req.LineIDs) {
		if line.Original == "" {
			continue
		}
		if isManualTranslation(line) {
			resp.SkippedManual++
			continue
		}

		// TranslateSourceScrape chains off this line's own scraped
		// translation when it has one, falling back to the original lyric so
		// the batch still completes for that line.
		text, lang := line.Original, trackLang
		if source == TranslateSourceScrape && line.Method == appdb.MethodScrape && line.Translation != "" {
			text = line.Translation
			lang = line.TranslationLang
			if lang == "" {
				lang = "auto"
			}
		}
		if lang == req.TargetLang {
			fail(line, reasonSameLanguage)
			continue
		}
		groups[lang] = append(groups[lang], queued{line: line, text: text})
	}
	if len(groups) == 0 {
		c.JSON(http.StatusOK, resp)
		return
	}

	entry := appdb.TranslationLog{TrackID: track.ID, TargetLang: req.TargetLang}
	start := time.Now()

	// One time limit for every group, provider, and retry of this request.
	ctx, cancel := context.WithTimeout(c.Request.Context(), s.TranslateTimeout)
	defer cancel()

	// One request per group, so the model sees the whole song as context —
	// see docs/decisions.md (ADR-009).
	for lang, items := range groups {
		texts := make([]string, len(items))
		for i, it := range items {
			texts[i] = it.text
		}
		entry.LinesTotal += len(items)

		result := s.translateWithFallback(ctx, track.ID, texts, lang, req.TargetLang, instructions)
		// Once any group needed the fallback, the run reports the fallback model.
		if result.fallbackFrom != "" || entry.FallbackFrom == "" {
			entry.Provider, entry.Model = result.provider.ID, result.provider.Model
			entry.FallbackFrom = result.fallbackFrom
		}
		if result.reason != "" {
			entry.Reason = string(result.reason)
		}
		if result.lines == nil {
			for _, it := range items {
				fail(it.line, result.reason)
			}
			entry.LinesFailed += len(items)
			continue
		}

		lines := make([]appdb.Line, len(items))
		for i, it := range items {
			lines[i] = it.line
		}
		saved, err := s.saveTranslations(lines, result.lines)
		if err != nil {
			log.Printf("translate track=%s: save failed: %v", track.ID, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save translation"})
			return
		}
		for _, line := range saved {
			resp.Lines = append(resp.Lines, toLineDTO(line))
		}
		entry.LinesTranslated += len(saved)
		resp.SkippedChanged += len(items) - len(saved)
	}

	entry.DurationMs = time.Since(start).Milliseconds()
	switch {
	case entry.LinesFailed == 0:
		entry.Status = appdb.TranslationSuccess
	case entry.LinesFailed < entry.LinesTotal:
		entry.Status = appdb.TranslationPartial
	default:
		entry.Status = appdb.TranslationFailed
	}
	s.recordTranslation(entry)

	c.JSON(http.StatusOK, resp)
}

// isManualTranslation reports whether a line holds text the user wrote, which
// automatic actions must not replace. A manually emptied line may be filled.
func isManualTranslation(line appdb.Line) bool {
	return line.Method == appdb.MethodManual && line.Translation != ""
}

type batchResult struct {
	lines        []string // nil when every provider failed
	provider     Provider // the one that succeeded, or the last one tried
	fallbackFrom string   // model of the provider that failed first, if another was tried
	reason       llmerr.Code
}

// translateWithFallback tries each provider in order until one succeeds.
// Details go to the server log; callers only get a reason code, because the
// raw errors can contain private server URLs. Lyrics are never logged.
func (s *Server) translateWithFallback(ctx context.Context, trackID string, texts []string, sourceLang, targetLang, instructions string) batchResult {
	result := batchResult{reason: llmerr.NotConfigured}
	for i, p := range s.providers {
		if i > 0 {
			result.fallbackFrom = s.providers[0].Model
		}
		result.provider = p

		// A provider with a fallback gets an equal share of the time left, so
		// the next one still has its turn — see docs/decisions.md (ADR-017).
		attemptCtx, cancel := ctx, context.CancelFunc(func() {})
		if deadline, ok := ctx.Deadline(); ok && i < len(s.providers)-1 {
			attemptCtx, cancel = context.WithTimeout(ctx, time.Until(deadline)/time.Duration(len(s.providers)-i))
		}
		start := time.Now()
		lines, err := p.Client.TranslateBatch(attemptCtx, texts, sourceLang, targetLang, instructions)
		// However the client worded it, running out of time is a timeout.
		timedOut := errors.Is(attemptCtx.Err(), context.DeadlineExceeded)
		cancel()
		took := time.Since(start).Round(time.Millisecond)
		if err == nil {
			log.Printf("translate ok track=%s provider=%s model=%q target=%s lines=%d took=%s",
				trackID, p.ID, p.Model, targetLang, len(texts), took)
			if i == 0 {
				result.reason = "" // after a fallback it says why the first one failed
			}
			result.lines = lines
			return result
		}
		result.reason = llmerr.CodeOf(err)
		if timedOut {
			result.reason = llmerr.Timeout
		}
		log.Printf("translate failed track=%s provider=%s model=%q target=%s lines=%d took=%s reason=%s err=%.500q",
			trackID, p.ID, p.Model, targetLang, len(texts), took, result.reason, err.Error())
		if ctx.Err() != nil {
			break // the user left or the time is up
		}
	}
	return result
}

// saveTranslations stores AI output for lines that are unchanged since they
// were read, in one transaction, and returns the lines actually updated. The
// AI call can take minutes, so an edit made meanwhile must win.
func (s *Server) saveTranslations(lines []appdb.Line, translations []string) ([]appdb.Line, error) {
	var saved []appdb.Line
	err := s.db.Transaction(func(tx *gorm.DB) error {
		for i, line := range lines {
			res := tx.Model(&appdb.Line{}).
				Where("id = ? AND original = ? AND COALESCE(translation, '') = ? AND COALESCE(method, '') = ?",
					line.ID, line.Original, line.Translation, line.Method).
				Updates(map[string]any{
					"translation":      translations[i],
					"translation_lang": "",
					"method":           appdb.MethodAI,
					// Not yet seen by a human, see docs/decisions.md (ADR-011).
					"needs_review": true,
				})
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				continue
			}
			var fresh appdb.Line
			if err := tx.First(&fresh, line.ID).Error; err != nil {
				return err
			}
			saved = append(saved, fresh)
		}
		return nil
	})
	return saved, err
}

// POST /api/tracks/:id/translate/clear { line_ids? }
// Wipes Translation(/TranslationLang/Method) back to empty/"none" for the
// targeted lines, without touching Original/Romanized/Timestamp. This is
// the alternative action offered when a translate would otherwise be a
// same-language no-op (see the track.Language guard in handleTranslateTrack
// and the per-line guard above it) — deleting is the sensible move there,
// not translating.
func (s *Server) handleClearTranslation(c *gin.Context) {
	track, err := s.loadTrack(c.Param("id"))
	if err != nil {
		respondTrackLookupError(c, err)
		return
	}

	var req ClearTranslationRequest
	if c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}

	targets := selectLines(track.Lines, req.LineIDs)

	resp := ClearTranslationResponse{Lines: []LineDTO{}}
	for _, line := range targets {
		if line.Translation == "" && line.Method == appdb.MethodNone {
			continue // already clear, nothing to do
		}

		line.Translation = ""
		line.TranslationLang = ""
		line.Method = appdb.MethodNone
		line.SuggestedTranslation = ""
		line.SuggestedMethod = ""
		line.SuggestedTranslationLang = ""
		line.NeedsReview = false

		// Only these columns: the lyric may have been edited since it was read.
		if err := s.db.Select("translation", "translation_lang", "method", "suggested_translation",
			"suggested_method", "suggested_translation_lang", "needs_review").Updates(&line).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to clear line: " + err.Error()})
			return
		}
		resp.Lines = append(resp.Lines, toLineDTO(line))
	}

	c.JSON(http.StatusOK, resp)
}

// translateOneCached checks translation_cache before calling out to the first
// AI provider, and writes a cache entry on a fresh call. Only used by the
// disabled handleGetAIReference. The cache key is namespaced by provider so
// switching providers doesn't return a result from a different engine.
func (s *Server) translateOneCached(ctx context.Context, text, sourceLang, targetLang string) (translated string, cacheHit bool, err error) {
	if len(s.providers) == 0 {
		return "", false, llmerr.Wrap(llmerr.NotConfigured, errors.New("no AI provider configured"))
	}
	provider := s.providers[0]
	key := translationCacheKey(text, sourceLang, targetLang, provider.ID)

	var cached appdb.TranslationCache
	err = s.db.Where("cache_key = ?", key).First(&cached).Error
	if err == nil {
		return cached.TranslatedText, true, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return "", false, err
	}

	translated, err = provider.Client.Translate(ctx, text, sourceLang, targetLang)
	if err != nil {
		return "", false, err
	}

	// Best-effort cache write: a failure here shouldn't fail the translate
	// request itself, just means this result won't be reused next time.
	s.db.Create(&appdb.TranslationCache{
		CacheKey:       key,
		SourceText:     text,
		TranslatedText: translated,
		Provider:       provider.ID,
	})

	return translated, false, nil
}

func translationCacheKey(text, sourceLang, targetLang, provider string) string {
	sum := sha256.Sum256([]byte(text + "|" + sourceLang + "|" + targetLang + "|" + provider))
	return hex.EncodeToString(sum[:])
}

// selectLines returns the lines matching ids, or all lines if ids is empty.
func selectLines(lines []appdb.Line, ids []uint) []appdb.Line {
	if len(ids) == 0 {
		out := make([]appdb.Line, len(lines))
		copy(out, lines)
		return out
	}
	idSet := make(map[uint]bool, len(ids))
	for _, id := range ids {
		idSet[id] = true
	}
	var out []appdb.Line
	for _, l := range lines {
		if idSet[l.ID] {
			out = append(out, l)
		}
	}
	return out
}
