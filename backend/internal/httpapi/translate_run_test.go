package httpapi

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	appdb "lrc-translate/backend/internal/db"
	"lrc-translate/backend/internal/llmerr"
	"lrc-translate/backend/internal/llmprompt"
)

func status(code int) error {
	err, _ := llmerr.FromStatus(code, errors.New("x"))
	return err
}

func unreachable() error {
	err, _ := llmerr.FromTransport(errors.New("connection refused"))
	return err
}

func TestTranslateModelFallback(t *testing.T) {
	defer func(d time.Duration) { retryDelay = d }(retryDelay)
	retryDelay = time.Millisecond

	tests := []struct {
		name     string
		a1, a2   error // models of the first server
		b1       error // model of the second server
		calls    [3]int
		model    string
		attempts []TranslationAttempt
		failed   string
	}{
		{"next model on the same server", status(429), nil, nil, [3]int{1, 1, 0}, "a2",
			[]TranslationAttempt{{"a1", "rate_limited"}}, ""},
		{"then the next server", status(503), status(404), nil, [3]int{1, 1, 1}, "b1",
			[]TranslationAttempt{{"a1", "unavailable"}, {"a2", "unavailable"}}, ""},
		{"a rejected key skips the server", status(401), nil, nil, [3]int{1, 0, 1}, "b1",
			[]TranslationAttempt{{"a1", "auth"}}, ""},
		{"an unreachable server is skipped", unreachable(), nil, nil, [3]int{1, 0, 1}, "b1",
			[]TranslationAttempt{{"a1", "unavailable"}}, ""},
		{"only the last model is retried", status(503), status(503), status(503), [3]int{1, 1, maxAttempts}, "b1",
			[]TranslationAttempt{{"a1", "unavailable"}, {"a2", "unavailable"}, {"b1", "unavailable"}}, "unavailable"},
		{"but not when that cannot help", status(503), status(503), status(400), [3]int{1, 1, 1}, "b1",
			[]TranslationAttempt{{"a1", "unavailable"}, {"a2", "unavailable"}, {"b1", "rejected"}}, "rejected"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a1, a2, b1 := &fakeAI{err: tt.a1}, &fakeAI{err: tt.a2}, &fakeAI{err: tt.b1}
			_, h := newTestServer(t, []Provider{{"a", "a1", a1}, {"a", "a2", a2}, {"b", "b1", b1}}, appdb.Line{Original: "x"})

			run := translate(t, h, `{"target_lang":"id"}`)
			if calls := [3]int{a1.calls, a2.calls, b1.calls}; calls != tt.calls {
				t.Errorf("calls = %v, want %v", calls, tt.calls)
			}
			if tt.failed == "" && len(run.Lines) != 1 || tt.failed != "" && (len(run.Failed) != 1 || run.Failed[0].Error != tt.failed) {
				t.Errorf("unexpected run: %+v", run)
			}
			logs := call[[]TranslationLogDTO](t, h, "GET", "/api/tracks/t1/translation-logs", "", 200)
			if logs[0].Model != tt.model || !slices.Equal(logs[0].Attempts, tt.attempts) {
				t.Errorf("unexpected log: %+v", logs[0])
			}
		})
	}
}

// blockingAI answers once release is closed.
type blockingAI struct {
	fakeAI
	started, release chan struct{}
}

func (f *blockingAI) TranslateBatch(_ context.Context, lines []string, _, _ string, _ llmprompt.Hints) ([]string, error) {
	f.started <- struct{}{}
	<-f.release
	return make([]string, len(lines)), nil
}

// Complete answers the review without recording it, which would race here.
func (f *blockingAI) Complete(context.Context, string) (string, error) { return "[]", nil }

func TestTranslateRunsInTheBackgroundWithinLimits(t *testing.T) {
	ai := &blockingAI{started: make(chan struct{}, maxActiveRuns), release: make(chan struct{})}
	gdb, h := newTestServer(t, []Provider{{"a", "slow", ai}}, appdb.Line{Original: "x"})
	for i := 2; i <= maxActiveRuns+1; i++ {
		gdb.Create(&appdb.Track{ID: fmt.Sprintf("t%d", i), Lines: []appdb.Line{{Original: "x"}}})
	}
	const body = `{"target_lang":"id"}`

	ids := map[string]string{}
	for i := 1; i <= maxActiveRuns; i++ {
		track := fmt.Sprintf("t%d", i)
		ids[track] = call[TranslateRunDTO](t, h, "POST", "/api/tracks/"+track+"/translate", body, 202).ID
		<-ai.started
	}
	if run := call[TranslateRunDTO](t, h, "GET", "/api/tracks/t1/translate", "", 200); run.Status != "running" || run.Model != "slow" {
		t.Errorf("unexpected run: %+v", run)
	}
	call[map[string]string](t, h, "POST", "/api/tracks/t1/translate", body, 409)
	last := fmt.Sprintf("/api/tracks/t%d/translate", maxActiveRuns+1)
	call[map[string]string](t, h, "POST", last, body, 429)

	close(ai.release)
	for track, id := range ids {
		waitForRun(t, h, track, id)
	}
	run := call[TranslateRunDTO](t, h, "POST", last, body, 202)
	waitForRun(t, h, fmt.Sprintf("t%d", maxActiveRuns+1), run.ID)
}

func TestTranslateRunIncludesEditsMadeAfterIt(t *testing.T) {
	_, h := newTestServer(t, []Provider{{"a", "m", &fakeAI{}}}, appdb.Line{Original: "x"})
	if run := call[*TranslateRunDTO](t, h, "GET", "/api/tracks/t1/translate", "", 200); run != nil {
		t.Fatalf("unexpected run: %+v", run)
	}
	translate(t, h, `{"target_lang":"id"}`)
	call[LineDTO](t, h, "PUT", "/api/tracks/t1/lines/1", `{"translation":"mine"}`, 200)
	if run := call[TranslateRunDTO](t, h, "GET", "/api/tracks/t1/translate", "", 200); run.Lines[0].Translation != "mine" {
		t.Errorf("the run would undo an edit: %+v", run.Lines)
	}
}

func TestTranslateSurvivesAPanic(t *testing.T) {
	ai := &fakeAI{hook: func() { panic("boom") }}
	_, h := newTestServer(t, []Provider{{"a", "m", ai}}, appdb.Line{Original: "x"})
	if run := translate(t, h, `{"target_lang":"id"}`); len(run.Failed) != 1 || run.Failed[0].Error != "other" {
		t.Errorf("unexpected run: %+v", run)
	}
}
