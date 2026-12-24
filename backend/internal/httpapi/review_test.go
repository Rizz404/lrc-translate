package httpapi

import (
	"errors"
	"slices"
	"strings"
	"testing"

	appdb "lrc-translate/backend/internal/db"
	"lrc-translate/backend/internal/llmerr"
)

func doubts(lines []LineDTO) []string {
	var out []string
	for _, l := range lines {
		if l.Review != nil {
			out = append(out, l.Original+": "+l.Review.Reason)
		}
	}
	return out
}

func TestReviewMarksDoubtfulLinesWithoutChangingThem(t *testing.T) {
	ai := &fakeAI{reviewAnswer: `[{"line":2,"reason":"reversed"}]`}
	_, h := newTestServer(t, []Provider{{"a", "m", ai}},
		appdb.Line{LineIndex: 0, Original: "one"},
		appdb.Line{LineIndex: 1, Original: "mine", Translation: "kept", Method: appdb.MethodManual},
		appdb.Line{LineIndex: 2, Original: "three"})

	run := translate(t, h, `{"target_lang":"id"}`)
	if run.Review != reviewDone || !slices.Equal(doubts(run.Lines), []string{"three: reversed"}) {
		t.Fatalf("review=%q doubts=%v", run.Review, doubts(run.Lines))
	}
	// Only the lines this run translated are reviewed.
	if ai.reviews != 1 || !strings.Contains(ai.reviewPrompt, `1. original: "one" | translation: "AI one"`) ||
		strings.Contains(ai.reviewPrompt, "mine") {
		t.Errorf("reviews=%d prompt:\n%s", ai.reviews, ai.reviewPrompt)
	}

	track := call[TrackDTO](t, h, "GET", "/api/tracks/t1", "", 200)
	if got := []string{track.Lines[0].Translation, track.Lines[1].Translation, track.Lines[2].Translation}; !slices.Equal(got, []string{"AI one", "kept", "AI three"}) {
		t.Errorf("translations = %v", got)
	}
	// Every translated line stays unchecked, doubtful or not.
	if !track.Lines[0].NeedsReview || !track.Lines[2].NeedsReview || len(doubts(track.Lines)) != 1 {
		t.Errorf("unexpected track: %+v", track.Lines)
	}
}

func TestReviewDoubtDisappearsWhenTheLineChanges(t *testing.T) {
	ai := &fakeAI{reviewAnswer: `[{"line":1,"reason":"odd"}]`}
	gdb, h := newTestServer(t, []Provider{{"a", "m", ai}}, appdb.Line{Original: "one"})
	translate(t, h, `{"target_lang":"id"}`)
	lines := func() []LineDTO { return call[TrackDTO](t, h, "GET", "/api/tracks/t1", "", 200).Lines }

	gdb.Model(&appdb.Line{}).Where("original = ?", "one").Update("translation", "different")
	if got := doubts(lines()); got != nil {
		t.Errorf("after an edit: %v", got)
	}
	gdb.Model(&appdb.Line{}).Where("original = ?", "one").Updates(map[string]any{"translation": "AI one", "needs_review": false})
	if got := doubts(lines()); got != nil {
		t.Errorf("after confirming: %v", got)
	}
}

func TestReviewFailureLeavesTheTranslation(t *testing.T) {
	for name, ai := range map[string]*fakeAI{
		"the model fails":    {reviewErr: llmerr.Wrap(llmerr.Rejected, errors.New("no"))},
		"the answer is junk": {reviewAnswer: "all good!"},
	} {
		t.Run(name, func(t *testing.T) {
			defer fastRetries()()
			_, h := newTestServer(t, []Provider{{"a", "m", ai}}, appdb.Line{Original: "one"})

			run := translate(t, h, `{"target_lang":"id"}`)
			if run.Review != reviewFailed || len(run.Lines) != 1 || run.Lines[0].Translation != "AI one" || len(run.Failed) != 0 {
				t.Errorf("unexpected run: %+v", run)
			}
			logs := call[[]TranslationLogDTO](t, h, "GET", "/api/tracks/t1/translation-logs", "", 200)
			if len(logs) != 1 || logs[0].Status != "success" {
				t.Errorf("unexpected history: %+v", logs)
			}
		})
	}
}

func TestReviewOutcomeCanBeReadLater(t *testing.T) {
	for name, tt := range map[string]struct {
		ai     *fakeAI
		review string
		doubts int
	}{
		"doubts found": {&fakeAI{reviewAnswer: `[{"line":1,"reason":"odd"}]`}, reviewDone, 1},
		"none found":   {&fakeAI{}, reviewDone, 0},
		"did not run":  {&fakeAI{reviewErr: llmerr.Wrap(llmerr.Rejected, errors.New("no"))}, reviewFailed, 0},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			s := openTestServer(t, dir, []Provider{{"a", "m", tt.ai}})
			s.db.Create(&appdb.Track{ID: "t1", Lines: []appdb.Line{{Original: "one"}}})
			h := NewRouter(s, "", "")
			if run := translate(t, h, `{"target_lang":"id"}`); run.Review != tt.review || run.Doubts != tt.doubts {
				t.Errorf("run: review=%q doubts=%d", run.Review, run.Doubts)
			}
			// A restart forgets the runs, not what the checks found.
			h = NewRouter(openTestServer(t, dir, nil), "", "")
			logs := call[[]TranslationLogDTO](t, h, "GET", "/api/tracks/t1/translation-logs", "", 200)
			if len(logs) != 1 || logs[0].Review != tt.review || logs[0].Doubts != tt.doubts {
				t.Errorf("history: %+v", logs)
			}
		})
	}
}

func TestReviewThatCannotStartOrWasCutOffDidNotRun(t *testing.T) {
	dir := t.TempDir()
	ai := &fakeAI{}
	s := openTestServer(t, dir, []Provider{{"a", "m", ai}})
	s.db.Create(&appdb.Track{ID: "t1", Lines: []appdb.Line{{Original: "one"}}})
	s.reviews = maxActiveRuns // no room for another
	h := NewRouter(s, "", "")
	if run := translate(t, h, `{"target_lang":"id"}`); run.Review != reviewFailed || ai.reviews != 0 {
		t.Errorf("review=%q calls=%d", run.Review, ai.reviews)
	}
	// A check still running when the server stops never finishes.
	s.logs.Create(&appdb.TranslationLog{TrackID: "t1", Review: reviewRunning})
	h = NewRouter(openTestServer(t, dir, nil), "", "")
	logs := call[[]TranslationLogDTO](t, h, "GET", "/api/tracks/t1/translation-logs", "", 200)
	if len(logs) != 2 || logs[0].Review != reviewFailed || logs[1].Review != reviewFailed {
		t.Errorf("history: %+v", logs)
	}
}

func TestNoReviewWhenNothingWasTranslated(t *testing.T) {
	ai := &fakeAI{err: llmerr.Wrap(llmerr.Rejected, errors.New("no"))}
	_, h := newTestServer(t, []Provider{{"a", "m", ai}}, appdb.Line{Original: "one"})
	if run := translate(t, h, `{"target_lang":"id"}`); run.Review != "" || ai.reviews != 0 {
		t.Errorf("review=%q calls=%d", run.Review, ai.reviews)
	}
}

func TestLateReviewLeavesAChangedLineAlone(t *testing.T) {
	ai := &fakeAI{reviewAnswer: `[{"line":1,"reason":"stale"}]`}
	gdb, h := newTestServer(t, []Provider{{"a", "m", ai}}, appdb.Line{Original: "one"})
	ai.reviewHook = func() {
		gdb.Model(&appdb.Line{}).Where("original = ?", "one").Update("translation", "newer")
	}
	translate(t, h, `{"target_lang":"id"}`)
	// Back to the reviewed text: a stale doubt must not have been stored.
	gdb.Model(&appdb.Line{}).Where("original = ?", "one").Update("translation", "AI one")
	if got := doubts(call[TrackDTO](t, h, "GET", "/api/tracks/t1", "", 200).Lines); got != nil {
		t.Errorf("stored %v", got)
	}
}
