package httpapi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log"
	"runtime/debug"

	"gorm.io/gorm"

	appdb "lrc-translate/backend/internal/db"
	"lrc-translate/backend/internal/llmerr"
	"lrc-translate/backend/internal/llmprompt"
)

// Values of TranslateRunDTO.Review. Empty when no review was started.
const (
	reviewRunning = "running"
	reviewDone    = "done"
	reviewFailed  = "failed"
	// reviewLimited is a review a daily limit stopped (ADR-028).
	reviewLimited = "limited"
)

func reviewHash(original, translation string) string {
	sum := sha256.Sum256([]byte(original + "\x00" + translation))
	return hex.EncodeToString(sum[:])
}

// review asks the AI which of the lines just translated are doubtful. It only
// records doubts: the text is never changed, and a failure leaves the
// translation as it is. The translation is already reported as finished, so
// nobody waits for this.
func (s *Server) review(run *translateRun) {
	if run.review != reviewRunning {
		if run.review == reviewFailed { // too many reviews to start this one
			s.recordReview(run.logID, reviewFailed, 0)
		}
		return
	}
	outcome, found := reviewFailed, 0
	defer func() {
		// Gin's recovery does not cover this goroutine.
		if r := recover(); r != nil {
			log.Printf("review track=%s: panic: %v\n%s", run.trackID, r, debug.Stack())
		}
		// Recorded first, so the history is right once the run says so.
		s.recordReview(run.logID, outcome, found)
		s.updateRun(func() {
			run.review, run.doubts = outcome, found
			s.reviews--
		})
	}()

	var lines []appdb.Line
	if err := s.db.Where("track_id = ? AND id IN ?", run.trackID, run.translated).
		Order("line_index asc").Find(&lines).Error; err != nil {
		log.Printf("review track=%s: failed to read lines: %v", run.trackID, err)
		return
	}
	originals := make([]string, len(lines))
	translations := make([]string, len(lines))
	for i, l := range lines {
		originals[i], translations[i] = l.Original, l.Translation
	}

	ctx, cancel := context.WithTimeout(context.Background(), s.TranslateTimeout)
	defer cancel()
	prompt := llmprompt.BuildReview(originals, translations, run.sourceLang, run.req.TargetLang, run.hints)
	var doubts []llmprompt.Doubt
	result := s.withFallback(ctx, run, len(lines), func(ctx context.Context, ai Translator) ([]string, error) {
		answer, err := ai.Complete(ctx, prompt)
		if err != nil {
			return nil, err
		}
		doubts, err = llmprompt.ParseReview(answer, len(lines))
		if err != nil {
			return nil, llmerr.WrapRetryable(llmerr.BadResponse, err)
		}
		return []string{}, nil // non-nil marks success
	})
	if result.lines == nil {
		if result.reason == llmerr.VisitorLimit || result.reason == llmerr.ServerLimit {
			outcome = reviewLimited
		}
		return
	}
	saved, err := s.saveReviews(run.trackID, lines, doubts)
	if err != nil {
		log.Printf("review track=%s: save failed: %v", run.trackID, err)
		return
	}
	outcome, found = reviewDone, saved
}

// recordReview adds the outcome to the run in the history, best effort.
func (s *Server) recordReview(logID uint, outcome string, doubts int) {
	if s.logs == nil || logID == 0 {
		return
	}
	if err := s.logs.Model(&appdb.TranslationLog{}).Where("id = ?", logID).
		Updates(map[string]any{"review": outcome, "doubts": doubts}).Error; err != nil {
		log.Printf("review: failed to record the outcome: %v", err)
	}
}

// closeStaleReviews marks the checks a restart cut off as not run.
func closeStaleReviews(logs *gorm.DB) {
	if logs == nil {
		return
	}
	if err := logs.Model(&appdb.TranslationLog{}).Where("review = ?", reviewRunning).
		Update("review", reviewFailed).Error; err != nil {
		log.Printf("review: failed to close unfinished checks: %v", err)
	}
}

// saveReviews replaces the doubts about the reviewed lines. A line that has
// changed since is left alone: a later review may already have covered it. It
// returns how many doubts were kept.
func (s *Server) saveReviews(trackID string, lines []appdb.Line, doubts []llmprompt.Doubt) (saved int, err error) {
	var now []appdb.Line
	if err := s.db.Where("track_id = ?", trackID).Find(&now).Error; err != nil {
		return 0, err
	}
	current := make(map[uint]string, len(now))
	for _, l := range now {
		current[l.ID] = reviewHash(l.Original, l.Translation)
	}
	same := func(l appdb.Line) bool { return current[l.ID] == reviewHash(l.Original, l.Translation) }
	var ids []uint
	for _, l := range lines {
		if same(l) {
			ids = append(ids, l.ID)
		}
	}
	err = s.logs.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("line_id IN ?", ids).Delete(&appdb.LineReview{}).Error; err != nil {
			return err
		}
		for _, d := range doubts {
			l := lines[d.Line-1]
			if !same(l) {
				continue
			}
			if err := tx.Create(&appdb.LineReview{LineID: l.ID, TrackID: trackID,
				TextHash: reviewHash(l.Original, l.Translation), Reason: d.Reason}).Error; err != nil {
				return err
			}
			saved++
		}
		return nil
	})
	return saved, err
}

// attachReviews adds the doubts that still match each line's text. Best effort,
// like the history.
func (s *Server) attachReviews(trackID string, lines []LineDTO) {
	if s.logs == nil || len(lines) == 0 {
		return
	}
	var reviews []appdb.LineReview
	if err := s.logs.Where("track_id = ?", trackID).Find(&reviews).Error; err != nil {
		log.Printf("review track=%q: failed to read: %v", trackID, err)
		return
	}
	byLine := make(map[uint]appdb.LineReview, len(reviews))
	for _, r := range reviews {
		byLine[r.LineID] = r
	}
	for i, l := range lines {
		if r, ok := byLine[l.ID]; ok && l.NeedsReview && r.TextHash == reviewHash(l.Original, l.Translation) {
			lines[i].Review = &LineReviewDTO{Reason: r.Reason, Translation: l.Translation}
		}
	}
}
