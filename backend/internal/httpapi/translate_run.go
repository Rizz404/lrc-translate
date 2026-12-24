package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"runtime/debug"
	"slices"
	"time"

	"github.com/gin-gonic/gin"

	"lrc-translate/backend/internal/aiusage"
	appdb "lrc-translate/backend/internal/db"
	"lrc-translate/backend/internal/llmerr"
	"lrc-translate/backend/internal/llmprompt"
	"lrc-translate/backend/internal/quota"
)

// Translations run in the background, so neither a proxy timeout nor a closed
// page ends them — see docs/decisions.md (ADR-021).
const (
	// maxActiveRuns limits how much AI work strangers can start at once.
	maxActiveRuns = 4
	// runRetention is how long a finished result can still be picked up.
	runRetention = time.Hour
	// maxAttempts applies to the last model only; the others are not retried.
	maxAttempts = 3
	// exampleTimeout bounds the search for examples, which translating does
	// not depend on.
	exampleTimeout = 30 * time.Second
)

// retryDelay grows with each attempt. A variable so tests need not wait.
var retryDelay = time.Second

var (
	errTrackBusy   = errors.New("this track is already being translated")
	errTooManyRuns = errors.New("too many translations are running, try again in a moment")
)

// queuedLine is a line and the text to translate it from.
type queuedLine struct {
	line appdb.Line
	text string
}

// translateRun is one AI job on a track: a translation, or a romanization.
// Fields below model are guarded by Server.runsMu.
type translateRun struct {
	id      string
	trackID string
	// key is what only one job may run on at a time: the track ID for a
	// translation, so both kinds can run side by side.
	key       string
	req       TranslateRequest
	hints     llmprompt.Hints
	startedAt time.Time

	model          string // being tried right now
	finishedAt     time.Time
	translated     []uint
	failed         []TranslateFailure
	skippedManual  int
	skippedChanged int
	sourceLang     string // of the translated lines, for the review
	review         string // see reviewRunning
	doubts         int    // lines the review doubted
	logID          uint   // of the history entry, 0 when there is none
	retryAt        *time.Time
	// visitor pays for every AI request of the run, see Server.admit.
	visitor quota.Visitor

	revision revision // only for a revision run
}

func (s *Server) startRun(run *translateRun, work func()) error {
	s.runsMu.Lock()
	defer s.runsMu.Unlock()

	active := 0
	for key, r := range s.runs {
		if r.finishedAt.IsZero() {
			active++
		} else if time.Since(r.finishedAt) > runRetention {
			delete(s.runs, key)
		}
	}
	if r := s.runs[run.key]; r != nil && r.finishedAt.IsZero() {
		return errTrackBusy
	}
	if active >= maxActiveRuns {
		return errTooManyRuns
	}
	s.runs[run.key] = run
	go work()
	return nil
}

func (s *Server) updateRun(update func()) {
	s.runsMu.Lock()
	defer s.runsMu.Unlock()
	update()
}

// execute translates every group and stores the outcome in run.
func (s *Server) execute(run *translateRun, groups map[string][]queuedLine) {
	var translated []uint
	var failed []TranslateFailure
	changed := 0
	fail := func(items []queuedLine, reason llmerr.Code) {
		for _, it := range items {
			failed = append(failed, TranslateFailure{LineID: it.line.ID, Error: string(reason)})
		}
	}
	defer func() {
		// Gin's recovery does not cover this goroutine.
		if r := recover(); r != nil {
			log.Printf("translate track=%s: panic: %v\n%s", run.trackID, r, debug.Stack())
			failed, translated = nil, nil
			for _, items := range groups {
				fail(items, llmerr.Other)
			}
		}
		s.updateRun(func() {
			run.translated = translated
			run.failed = append(run.failed, failed...)
			run.skippedChanged = changed
			run.finishedAt = time.Now()
			// Reviews have their own limit, so they never block a translation.
			if len(translated) > 0 {
				run.review = reviewFailed
				// Doubts are kept with the history, so without it there is no check.
				if s.logs != nil && s.reviews < maxActiveRuns {
					s.reviews++
					run.review = reviewRunning
				}
			}
		})
	}()
	if len(groups) == 0 {
		return
	}

	// One time limit for every group, model, and retry of this run.
	ctx, cancel := context.WithTimeout(context.Background(), s.TranslateTimeout)
	defer cancel()
	ctx = s.Quota.Context(ctx, run.visitor)

	entry := appdb.TranslationLog{TrackID: run.trackID, TargetLang: run.req.TargetLang}
	var attempts []TranslationAttempt

	// One request per group, so the model sees the whole song as context —
	// see docs/decisions.md (ADR-009).
	for lang, items := range groups {
		entry.LinesTotal += len(items)
		hints := run.hints
		hints.Examples = s.findExamples(ctx, run, items, lang)
		result := s.translateWithFallback(ctx, run, items, lang, hints)
		// Once any group needed a fallback, the run reports the fallback model.
		// A group that a limit stopped before any model was asked has none.
		if result.provider.Model != "" && (len(result.attempts) > 0 || len(attempts) == 0) {
			entry.Provider, entry.Model = result.provider.ID, result.provider.Model
		}
		for _, a := range result.attempts {
			if !slices.Contains(attempts, a) {
				attempts = append(attempts, a)
			}
		}
		if result.lines == nil {
			entry.Reason = string(result.reason)
			entry.LinesFailed += len(items)
			fail(items, result.reason)
			continue
		}

		lines := make([]appdb.Line, len(items))
		for i, it := range items {
			lines[i] = it.line
		}
		saved, err := s.saveTranslations(lines, result.lines)
		if err != nil {
			log.Printf("translate track=%s: save failed: %v", run.trackID, err)
			entry.Reason = string(llmerr.Other)
			entry.LinesFailed += len(items)
			fail(items, llmerr.Other)
			continue
		}
		translated = append(translated, saved...)
		run.sourceLang = lang
		entry.LinesTranslated += len(saved)
		changed += len(items) - len(saved)
	}

	entry.DurationMs = time.Since(run.startedAt).Milliseconds()
	switch {
	case entry.LinesFailed == 0:
		entry.Status = appdb.TranslationSuccess
	case entry.LinesFailed < entry.LinesTotal:
		entry.Status = appdb.TranslationPartial
	default:
		entry.Status = appdb.TranslationFailed
	}
	if len(attempts) > 0 {
		if attempts[0].Model != entry.Model {
			entry.FallbackFrom = attempts[0].Model
		}
		if entry.Reason == "" {
			entry.Reason = attempts[0].Reason
		}
		if encoded, err := json.Marshal(attempts); err == nil {
			entry.Attempts = string(encoded)
		}
	}
	if len(translated) > 0 {
		entry.Review = reviewRunning
	}
	run.logID = s.recordTranslation(entry)
}

type batchResult struct {
	lines    []string // nil when every model failed
	provider Provider // the one that succeeded, or the last one tried
	attempts []TranslationAttempt
	reason   llmerr.Code // of the last failure
}

// findExamples returns none when retrieval is off or fails: the translation
// goes on without them.
func (s *Server) findExamples(ctx context.Context, run *translateRun, items []queuedLine, sourceLang string) []llmprompt.Example {
	if s.Examples == nil {
		return nil
	}
	// The last request of a limit is for the translation itself.
	ctx, cancel := context.WithTimeout(quota.Keep(ctx, 1), exampleTimeout)
	defer cancel()
	texts := make([]string, len(items))
	for i, it := range items {
		texts[i] = it.text
	}
	ctx, meter := aiusage.With(ctx)
	start := time.Now()
	found, err := s.Examples.Examples(ctx, sourceLang, run.req.TargetLang, texts)
	// Nothing is sent while there are no corrections to compare with.
	if total := meter.Total(); total.Sent > 0 {
		s.recordUsage(s.Examples.Model(), err != nil && !quota.Refused(err), false, time.Since(start), total)
	}
	if err != nil {
		log.Printf("translate track=%s: translating without examples: %.500q", run.trackID, err.Error())
		return nil
	}
	if len(found) > 0 {
		log.Printf("translate track=%s: using %d approved corrections as examples", run.trackID, len(found))
	}
	return found
}

// translateWithFallback tries each model in order until one succeeds. A
// failure of the server itself skips its other models. Only the last model
// left is retried. Details go to the server log; callers get reason codes,
// because raw errors can contain private URLs. Lyrics are never logged.
func (s *Server) translateWithFallback(ctx context.Context, run *translateRun, items []queuedLine, sourceLang string, hints llmprompt.Hints) batchResult {
	texts := make([]string, len(items))
	for i, it := range items {
		texts[i] = it.text
	}
	return s.withFallback(ctx, run, len(texts), func(ctx context.Context, ai Translator) ([]string, error) {
		return ai.TranslateBatch(ctx, texts, sourceLang, run.req.TargetLang, hints)
	})
}

// withFallback asks each model in turn, see translateWithFallback.
func (s *Server) withFallback(ctx context.Context, run *translateRun, lineCount int,
	ask func(context.Context, Translator) ([]string, error)) batchResult {
	result := batchResult{reason: llmerr.NotConfigured}
	// Every request the model is sent is counted, and refused past a limit.
	ctx = s.Quota.Context(ctx, run.visitor)
	left := s.providers
	for attempt := 1; len(left) > 0; {
		p := left[0]
		s.updateRun(func() { run.model = p.Model })

		// Each model left gets an equal share of the time left.
		deadline, _ := ctx.Deadline()
		attemptCtx, cancel := context.WithTimeout(ctx, time.Until(deadline)/time.Duration(len(left)))
		start := time.Now()
		meterCtx, meter := aiusage.With(attemptCtx)
		lines, err := ask(meterCtx, p.Client)
		// However the client worded it, running out of time is a timeout.
		timedOut := errors.Is(attemptCtx.Err(), context.DeadlineExceeded)
		cancel()
		took := time.Since(start).Round(time.Millisecond)
		var refused *quota.Refusal
		if errors.As(err, &refused) {
			// What was sent before the limit is real use, and the refusal is
			// not the model's failure (ADR-024).
			if total := meter.Total(); total.Sent > 0 {
				s.recordUsage(p.Model, false, false, took, total)
			}
			// The model was not asked, and no other one would be either.
			log.Printf("translate refused track=%s target=%s reason=%s", run.trackID, run.req.TargetLang, refused.Code)
			s.updateRun(func() { run.retryAt = &refused.RetryAt })
			result.reason = refused.Code
			result.attempts = append(result.attempts, TranslationAttempt{Reason: string(refused.Code)})
			return result
		}
		result.provider = p
		fellBack := err == nil && slices.ContainsFunc(result.attempts, func(a TranslationAttempt) bool { return a.Model != p.Model })
		s.recordUsage(p.Model, err != nil, fellBack, took, meter.Total())
		if err == nil {
			log.Printf("translate ok track=%s provider=%q model=%q target=%s lines=%d took=%s",
				run.trackID, p.ID, p.Model, run.req.TargetLang, lineCount, took)
			result.lines = lines
			return result
		}

		result.reason = llmerr.CodeOf(err)
		if timedOut {
			result.reason = llmerr.Timeout
		}
		log.Printf("translate failed track=%s provider=%q model=%q target=%s lines=%d took=%s reason=%s err=%.500q",
			run.trackID, p.ID, p.Model, run.req.TargetLang, lineCount, took, result.reason, err.Error())
		if a := (TranslationAttempt{Model: p.Model, Reason: string(result.reason)}); !slices.Contains(result.attempts, a) {
			result.attempts = append(result.attempts, a)
		}
		if ctx.Err() != nil {
			break
		}

		next := left[1:]
		if !timedOut && llmerr.ServerFailed(err) {
			for len(next) > 0 && next[0].ID == p.ID {
				next = next[1:]
			}
		}
		if len(next) > 0 {
			left, attempt = next, 1
			continue
		}

		if timedOut || !llmerr.Retryable(err) || attempt == maxAttempts {
			break
		}
		select {
		case <-ctx.Done():
		case <-time.After(time.Duration(attempt) * retryDelay):
		}
		left = left[:1]
		attempt++
	}
	return result
}

// GET /api/tracks/:id/translate
// The running or most recent translation of a track, or null. Results live in
// memory: a restart loses them, but translations already saved stay.
func (s *Server) handleGetTranslateRun(c *gin.Context) {
	s.respondRun(c, c.Param("id"))
}

// respondRun writes the job stored under key, or null.
func (s *Server) respondRun(c *gin.Context, key string) {
	s.runsMu.Lock()
	run := s.runs[key]
	if run == nil {
		s.runsMu.Unlock()
		c.JSON(http.StatusOK, nil)
		return
	}
	dto := toRunDTO(run)
	translated, trackID := run.translated, run.trackID
	s.runsMu.Unlock()

	// Read now instead of kept from the run, so edits made since are included.
	if len(translated) > 0 {
		var lines []appdb.Line
		if err := s.db.Where("track_id = ? AND id IN ?", c.Param("id"), translated).
			Order("line_index asc").Find(&lines).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		for _, line := range lines {
			dto.Lines = append(dto.Lines, toLineDTO(line))
		}
		s.attachReviews(trackID, dto.Lines)
	}
	c.JSON(http.StatusOK, dto)
}

// toRunDTO leaves Lines empty. The caller must hold runsMu.
func toRunDTO(run *translateRun) TranslateRunDTO {
	dto := TranslateRunDTO{
		ID:             run.id,
		Status:         "running",
		Model:          run.model,
		ElapsedMs:      time.Since(run.startedAt).Milliseconds(),
		TargetLang:     run.req.TargetLang,
		Source:         run.req.Source,
		Instructions:   run.req.Instructions,
		Lines:          []LineDTO{},
		Failed:         run.failed,
		SkippedManual:  run.skippedManual,
		SkippedChanged: run.skippedChanged,
		Review:         run.review,
		Doubts:         run.doubts,
		RetryAt:        run.retryAt,
	}
	if !run.finishedAt.IsZero() {
		dto.Status = "finished"
		dto.ElapsedMs = run.finishedAt.Sub(run.startedAt).Milliseconds()
	}
	return dto
}
