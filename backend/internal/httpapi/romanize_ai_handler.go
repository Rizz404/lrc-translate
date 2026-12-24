package httpapi

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"runtime/debug"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"

	appdb "lrc-translate/backend/internal/db"
	"lrc-translate/backend/internal/llmerr"
	"lrc-translate/backend/internal/llmprompt"
	"lrc-translate/backend/internal/romanize"
)

// romajiTarget stands in for the target language of an AI romanization.
const romajiTarget = "romaji"

func romajiKey(trackID string) string { return romajiTarget + "/" + trackID }

// isProtectedRomaji reports romanization that automatic output never replaces,
// see docs/decisions.md (ADR-003).
func isProtectedRomaji(line appdb.Line) bool {
	return line.RomanizedSource == "scrape" || line.RomanizedSource == "manual"
}

// POST /api/tracks/:id/romanize/ai
// Starts an AI romanization of the whole song and returns at once, like a
// translation (ADR-021). SkippedManual in the run counts protected lines.
func (s *Server) handleStartAIRomanize(c *gin.Context) {
	track, err := s.loadTrack(c.Param("id"))
	if err != nil {
		respondTrackLookupError(c, err)
		return
	}
	if track.Language != "ja" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "romanization is for Japanese lyrics only"})
		return
	}

	run := &translateRun{
		id: uuid.NewString(), trackID: track.ID, key: romajiKey(track.ID),
		req: TranslateRequest{TargetLang: romajiTarget}, hints: songHints(*track), startedAt: time.Now(),
	}
	// Protected lines are still sent, so the model reads the whole song.
	var lines []appdb.Line
	for _, line := range track.Lines {
		if strings.TrimSpace(line.Original) == "" {
			continue
		}
		lines = append(lines, line)
		if isProtectedRomaji(line) {
			run.skippedManual++
		}
	}

	if !s.admit(c, run, run.skippedManual < len(lines)) {
		return
	}

	started := toRunDTO(run)
	switch err := s.startRun(run, func() { s.executeRomanize(run, lines) }); {
	case errors.Is(err, errTrackBusy):
		c.JSON(http.StatusConflict, gin.H{"error": "this track is already being romanized"})
	case errors.Is(err, errTooManyRuns):
		c.JSON(http.StatusTooManyRequests, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusAccepted, started)
	}
}

// GET /api/tracks/:id/romanize/ai
func (s *Server) handleGetAIRomanizeRun(c *gin.Context) {
	s.respondRun(c, romajiKey(c.Param("id")))
}

// executeRomanize asks for every line at once and stores the outcome in run.
// Nothing is written unless the whole answer is usable.
func (s *Server) executeRomanize(run *translateRun, lines []appdb.Line) {
	var saved []uint
	var failed []TranslateFailure
	changed := 0
	fail := func(reason llmerr.Code) {
		for _, line := range lines {
			if !isProtectedRomaji(line) {
				failed = append(failed, TranslateFailure{LineID: line.ID, Error: string(reason)})
			}
		}
	}
	defer func() {
		// Gin's recovery does not cover this goroutine.
		if r := recover(); r != nil {
			log.Printf("romanize track=%s: panic: %v\n%s", run.trackID, r, debug.Stack())
			saved, failed = nil, nil
			fail(llmerr.Other)
		}
		s.updateRun(func() {
			run.translated, run.failed, run.skippedChanged = saved, failed, changed
			run.finishedAt = time.Now()
		})
	}()
	if run.skippedManual == len(lines) {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), s.TranslateTimeout)
	defer cancel()

	texts := make([]string, len(lines))
	for i, line := range lines {
		texts[i] = line.Original
	}
	result := s.withFallback(ctx, run, len(texts), func(ctx context.Context, ai Translator) ([]string, error) {
		return askRomaji(ctx, ai, texts, run.hints)
	})
	if result.lines == nil {
		fail(result.reason)
		return
	}

	var err error
	saved, changed, err = s.saveRomaji(lines, result.lines)
	if err != nil {
		log.Printf("romanize track=%s: save failed: %v", run.trackID, err)
		saved, changed = nil, 0
		fail(llmerr.Other)
	}
}

// particleWo is を spelled as written, which models do against ADR-022.
var particleWo = regexp.MustCompile(`\bwo\b`)

// askRomaji returns one romaji line per text, or an error.
func askRomaji(ctx context.Context, ai Translator, texts []string, hints llmprompt.Hints) ([]string, error) {
	answer, err := ai.Complete(ctx, llmprompt.BuildRomaji(texts, hints))
	if err != nil {
		return nil, err
	}
	out, err := llmprompt.ParseBatch(answer, len(texts))
	if err != nil {
		return nil, llmerr.WrapRetryable(llmerr.BadResponse, err)
	}
	for i, line := range out {
		out[i] = strings.TrimSpace(line)
		if strings.ContainsRune(texts[i], 'を') {
			out[i] = particleWo.ReplaceAllString(out[i], "o")
		}
		if out[i] == "" || romanize.HasJapanese(out[i]) {
			return nil, llmerr.WrapRetryable(llmerr.BadResponse, fmt.Errorf("line %d is not romaji", i+1))
		}
	}
	return out, nil
}

// saveRomaji stores the answer in one transaction, leaving protected lines and
// lines edited while the model worked. It returns the IDs written and how many
// were left alone because they changed.
func (s *Server) saveRomaji(lines []appdb.Line, romaji []string) (saved []uint, changed int, err error) {
	err = s.db.Transaction(func(tx *gorm.DB) error {
		for i, line := range lines {
			if isProtectedRomaji(line) {
				continue
			}
			res := tx.Model(&appdb.Line{}).
				Where("id = ? AND original = ? AND COALESCE(romanized, '') = ? AND COALESCE(romanized_source, '') = ?",
					line.ID, line.Original, line.Romanized, line.RomanizedSource).
				Updates(map[string]any{"romanized": romaji[i], "romanized_source": "ai"})
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				changed++
				continue
			}
			saved = append(saved, line.ID)
		}
		return nil
	})
	return saved, changed, err
}
