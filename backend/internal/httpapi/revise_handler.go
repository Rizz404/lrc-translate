package httpapi

import (
	"context"
	"errors"
	"log"
	"net/http"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	appdb "lrc-translate/backend/internal/db"
	"lrc-translate/backend/internal/llmerr"
	"lrc-translate/backend/internal/revise"
)

// revisionKind marks a revision run in the history of jobs and in logs.
const revisionKind = "revision"

func revisionKey(trackID string) string { return revisionKind + "/" + trackID }

// revision is the part of a run that only a revision has. Guarded by
// Server.runsMu once the run has started.
type revision struct {
	proposals []revise.Proposal
	base      map[uint]appdb.Line // the lines as the model read them
	cut       bool
}

// POST /api/tracks/:id/revise { instruction }
// Starts the revision assistant and returns at once. It saves nothing: each
// proposal waits for handleAcceptProposal, see docs/decisions.md (ADR-027).
func (s *Server) handleStartRevision(c *gin.Context) {
	track, err := s.loadTrack(c.Param("id"))
	if err != nil {
		respondTrackLookupError(c, err)
		return
	}
	var req RevisionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	req.Instruction = strings.Join(strings.Fields(req.Instruction), " ")
	if req.Instruction == "" || utf8.RuneCountInString(req.Instruction) > maxInstructionRunes {
		c.JSON(http.StatusBadRequest, gin.H{"error": "describe the change in 1 to 300 characters"})
		return
	}

	hints := songHints(*track)
	request := revise.Request{Instruction: req.Instruction, Title: hints.Title, Artist: hints.Artist}
	base := map[uint]appdb.Line{}
	translated := false
	for _, line := range track.Lines {
		if strings.TrimSpace(line.Original) == "" {
			continue
		}
		base[line.ID] = line
		translated = translated || line.Translation != ""
		request.Lines = append(request.Lines, revise.Line{
			ID: line.ID, Number: len(request.Lines) + 1, Original: line.Original, Translation: line.Translation,
		})
	}
	if !translated {
		c.JSON(http.StatusBadRequest, gin.H{"error": "there is no translation to revise"})
		return
	}

	run := &translateRun{
		id: uuid.NewString(), trackID: track.ID, key: revisionKey(track.ID),
		req:       TranslateRequest{TargetLang: revisionKind, Instructions: req.Instruction},
		startedAt: time.Now(), revision: revision{base: base},
	}
	if !s.admit(c, run, true) {
		return
	}

	started := toRevisionDTO(run)
	switch err := s.startRun(run, func() { s.executeRevision(run, request) }); {
	case errors.Is(err, errTrackBusy):
		c.JSON(http.StatusConflict, gin.H{"error": "a revision of this track is already running"})
	case errors.Is(err, errTooManyRuns):
		c.JSON(http.StatusTooManyRequests, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusAccepted, started)
	}
}

func (s *Server) executeRevision(run *translateRun, request revise.Request) {
	// partial is the most an attempt proposed before it failed.
	var result, partial revise.Result
	var failed []TranslateFailure
	defer func() {
		// Gin's recovery does not cover this goroutine.
		if r := recover(); r != nil {
			log.Printf("revise track=%s: panic: %v\n%s", run.trackID, r, debug.Stack())
			result, failed = revise.Result{}, []TranslateFailure{{Error: string(llmerr.Other)}}
		}
		s.updateRun(func() {
			run.revision.proposals, run.revision.cut, run.failed = result.Proposals, result.Cut, failed
			run.finishedAt = time.Now()
		})
	}()

	ctx, cancel := context.WithTimeout(context.Background(), s.TranslateTimeout)
	defer cancel()
	outcome := s.withFallback(ctx, run, len(request.Lines), func(ctx context.Context, ai Translator) ([]string, error) {
		model, ok := ai.(revise.Model)
		if !ok {
			return nil, llmerr.Wrap(llmerr.NotConfigured, errors.New("this model has no tool calling"))
		}
		r, err := revise.Run(ctx, model, request)
		if err != nil {
			if len(r.Proposals) > len(partial.Proposals) {
				partial = r
			}
			return nil, err
		}
		result = r
		return []string{}, nil // non-nil marks success
	})
	switch {
	case outcome.lines != nil:
	// A daily limit reached on the way keeps what was proposed (ADR-028).
	case isDailyLimit(outcome.reason) && len(partial.Proposals) > 0:
		result = partial
	default:
		failed = []TranslateFailure{{Error: string(outcome.reason)}}
	}
}

// toRevisionDTO copies the run. The caller must hold runsMu once it started.
func toRevisionDTO(run *translateRun) RevisionRunDTO {
	dto := RevisionRunDTO{
		ID: run.id, Status: "running", Model: run.model, Instruction: run.req.Instructions,
		Proposals: []ProposalDTO{}, Cut: run.revision.cut, RetryAt: run.retryAt,
	}
	if !run.finishedAt.IsZero() {
		dto.Status = "finished"
	}
	if len(run.failed) > 0 {
		dto.Error = run.failed[0].Error
	}
	for _, p := range run.revision.proposals {
		line := run.revision.base[p.LineID]
		dto.Proposals = append(dto.Proposals, ProposalDTO{
			LineID: p.LineID, Timestamp: line.Timestamp, Original: line.Original,
			Current: line.Translation, Translation: p.Translation, Reason: p.Reason,
		})
	}
	return dto
}

// GET /api/tracks/:id/revise
// The running or most recent revision and what is still undecided, or null.
func (s *Server) handleGetRevision(c *gin.Context) {
	s.runsMu.Lock()
	defer s.runsMu.Unlock()
	run := s.runs[revisionKey(c.Param("id"))]
	if run == nil {
		c.JSON(http.StatusOK, nil)
		return
	}
	c.JSON(http.StatusOK, toRevisionDTO(run))
}

// proposal looks up one undecided proposal of the current run.
func (s *Server) proposal(trackID, runID string, lineID uint) (revise.Proposal, appdb.Line, bool) {
	s.runsMu.Lock()
	defer s.runsMu.Unlock()
	run := s.runs[revisionKey(trackID)]
	if run == nil || run.id != runID {
		return revise.Proposal{}, appdb.Line{}, false
	}
	i := slices.IndexFunc(run.revision.proposals, func(p revise.Proposal) bool { return p.LineID == lineID })
	if i < 0 {
		return revise.Proposal{}, appdb.Line{}, false
	}
	return run.revision.proposals[i], run.revision.base[lineID], true
}

func (s *Server) dropProposal(trackID, runID string, lineID uint) {
	s.runsMu.Lock()
	defer s.runsMu.Unlock()
	if run := s.runs[revisionKey(trackID)]; run != nil && run.id == runID {
		// A new slice: a response may still be reading the old one.
		run.revision.proposals = slices.DeleteFunc(slices.Clone(run.revision.proposals),
			func(p revise.Proposal) bool { return p.LineID == lineID })
	}
}

func decision(c *gin.Context) (runID string, lineID uint, ok bool) {
	var req DecisionRequest
	n, err := strconv.ParseUint(c.Param("lineId"), 10, 32)
	if err != nil || c.ShouldBindJSON(&req) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "a run_id and a line are needed"})
		return "", 0, false
	}
	return req.RunID, uint(n), true
}

// POST /api/tracks/:id/revise/:lineId/accept { run_id }
// Saves one proposal, only if the line is as the model read it.
func (s *Server) handleAcceptProposal(c *gin.Context) {
	trackID := c.Param("id")
	runID, lineID, ok := decision(c)
	if !ok {
		return
	}
	p, base, found := s.proposal(trackID, runID, lineID)
	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "this proposal is gone, ask again"})
		return
	}

	// AI wording that a person has now read and chosen. A line written by hand
	// stays theirs, so translating again does not replace it.
	method := appdb.MethodAI
	if base.Method == appdb.MethodManual {
		method = appdb.MethodManual
	}
	res := s.db.Model(&appdb.Line{}).
		Where("id = ? AND track_id = ? AND original = ? AND COALESCE(translation, '') = ? AND COALESCE(method, '') = ?",
			lineID, trackID, base.Original, base.Translation, base.Method).
		Updates(map[string]any{"translation": p.Translation, "translation_lang": "", "method": method, "needs_review": false})
	if res.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": res.Error.Error()})
		return
	}
	s.dropProposal(trackID, runID, lineID)
	if res.RowsAffected == 0 {
		c.JSON(http.StatusConflict, gin.H{"error": "the line changed since, your edit is kept"})
		return
	}
	var saved appdb.Line
	if err := s.db.First(&saved, lineID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, toLineDTO(saved))
}

// POST /api/tracks/:id/revise/:lineId/reject { run_id }
// Forgets one proposal. The line is not touched.
func (s *Server) handleRejectProposal(c *gin.Context) {
	runID, lineID, ok := decision(c)
	if !ok {
		return
	}
	s.dropProposal(c.Param("id"), runID, lineID)
	c.Status(http.StatusNoContent)
}
