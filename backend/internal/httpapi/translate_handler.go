package httpapi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"

	appdb "lrc-translate/backend/internal/db"
	"lrc-translate/backend/internal/llmerr"
	"lrc-translate/backend/internal/llmprompt"
)

// maxInstructionRunes keeps the user's style note a note, not a second prompt.
const maxInstructionRunes = 300

// reasonSameLanguage marks a line that needs no translation. It sits next to
// the llmerr codes in TranslateRunDTO.Failed.
const reasonSameLanguage llmerr.Code = "same_language"

// POST /api/tracks/:id/translate { target_lang, line_ids?, source?, instructions? }
// Starts a translation and returns at once; handleGetTranslateRun reports it.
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
	req.Instructions = strings.Join(strings.Fields(req.Instructions), " ")
	if utf8.RuneCountInString(req.Instructions) > maxInstructionRunes {
		c.JSON(http.StatusBadRequest, gin.H{"error": "instructions must be 300 characters or fewer"})
		return
	}

	if req.Source == "" {
		req.Source = TranslateSourceOriginal
	}

	// Whole-track guard: track.Language is one value for the entire track,
	// so a target_lang matching it means EVERY TranslateSourceOriginal line
	// would be a same-language no-op translate. Reject upfront with a clear
	// error rather than silently burning AI calls on it — the frontend
	// should offer "hapus translation" (see handleClearTranslation) instead.
	// (TranslateSourceScrape lines are checked per-line below instead, since
	// each line's scrape language can differ.)
	if req.Source == TranslateSourceOriginal && track.Language != "" && track.Language == req.TargetLang {
		c.JSON(http.StatusBadRequest, gin.H{"error": "target_lang sama dengan bahasa lirik asli track ini — gunakan aksi hapus translation, bukan translate"})
		return
	}

	trackLang := track.Language
	if trackLang == "" {
		trackLang = "auto"
	}

	run := &translateRun{id: uuid.NewString(), trackID: track.ID, key: track.ID, req: req, startedAt: time.Now()}
	run.hints = songHints(*track)
	run.hints.Instructions = req.Instructions

	// Grouped by source language rather than one call for the whole track,
	// since TranslateSourceScrape lines can each carry their own language —
	// almost always just one group in practice.
	groups := map[string][]queuedLine{}
	for _, line := range selectLines(track.Lines, req.LineIDs) {
		if line.Original == "" {
			continue
		}
		if isManualTranslation(line) {
			run.skippedManual++
			continue
		}

		// TranslateSourceScrape chains off this line's own scraped
		// translation when it has one, falling back to the original lyric so
		// the batch still completes for that line.
		text, lang := line.Original, trackLang
		if req.Source == TranslateSourceScrape && line.Method == appdb.MethodScrape && line.Translation != "" {
			text = line.Translation
			lang = line.TranslationLang
			if lang == "" {
				lang = "auto"
			}
		}
		if lang == req.TargetLang {
			run.failed = append(run.failed, TranslateFailure{LineID: line.ID, Error: string(reasonSameLanguage)})
			continue
		}
		groups[lang] = append(groups[lang], queuedLine{line: line, text: text})
	}

	if !s.admit(c, run, len(groups) > 0) {
		return
	}

	started := toRunDTO(run)
	switch err := s.startRun(run, func() {
		s.execute(run, groups)
		s.review(run)
	}); {
	case errors.Is(err, errTrackBusy):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, errTooManyRuns):
		c.JSON(http.StatusTooManyRequests, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusAccepted, started)
	}
}

// songHints is what a prompt may say about the song.
func songHints(track appdb.Track) llmprompt.Hints {
	hints := llmprompt.Hints{Title: track.Title, Artist: track.Artist}
	if hints.Title == untitled {
		hints.Title = ""
	}
	return hints
}

// isManualTranslation reports whether a line holds text the user wrote, which
// automatic actions must not replace. A manually emptied line may be filled.
func isManualTranslation(line appdb.Line) bool {
	return line.Method == appdb.MethodManual && line.Translation != ""
}

// saveTranslations stores AI output for lines that are unchanged since they
// were read, in one transaction, and returns the IDs actually updated. The AI
// call can take minutes, so an edit made meanwhile must win.
func (s *Server) saveTranslations(lines []appdb.Line, translations []string) ([]uint, error) {
	var saved []uint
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
			if res.RowsAffected > 0 {
				saved = append(saved, line.ID)
			}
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
	// All or nothing. A line edited since it was read keeps the edit.
	err = s.db.Transaction(func(tx *gorm.DB) error {
		for _, line := range targets {
			if line.Translation == "" && line.Method == appdb.MethodNone {
				continue // already clear, nothing to do
			}
			read := line

			line.Translation = ""
			line.TranslationLang = ""
			line.Method = appdb.MethodNone
			line.SuggestedTranslation = ""
			line.SuggestedMethod = ""
			line.SuggestedTranslationLang = ""
			line.NeedsReview = false

			// Only these columns: the lyric may have been edited since it was read.
			res := tx.Select("translation", "translation_lang", "method", "suggested_translation",
				"suggested_method", "suggested_translation_lang", "needs_review").
				Where("COALESCE(translation, '') = ? AND COALESCE(method, '') = ?", read.Translation, read.Method).
				Updates(&line)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected > 0 {
				resp.Lines = append(resp.Lines, toLineDTO(line))
			}
		}
		return nil
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to clear the translation: " + err.Error()})
		return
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
