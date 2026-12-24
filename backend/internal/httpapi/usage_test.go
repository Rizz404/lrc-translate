package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"lrc-translate/backend/internal/aiusage"
	appdb "lrc-translate/backend/internal/db"
	"lrc-translate/backend/internal/llmerr"
	"lrc-translate/backend/internal/llmprompt"
)

// meteredAI reports usage the way the real clients do.
type meteredAI struct {
	fakeAI
	input, output int64
	cost          float64
}

func (f *meteredAI) TranslateBatch(ctx context.Context, lines []string, from, to string, hints llmprompt.Hints) ([]string, error) {
	aiusage.Sent(ctx)
	aiusage.Received(ctx, f.input, f.output, f.cost)
	return f.fakeAI.TranslateBatch(ctx, lines, from, to, hints)
}

func TestAIStatsCountRunsAndUnknowns(t *testing.T) {
	secret := "https://private-tunnel.example"
	gone := llmerr.Wrap(llmerr.Unavailable, errors.New("dial "+secret))
	down := &fakeAI{err: gone, reviewErr: gone}
	up := &meteredAI{input: 100, output: 20, cost: 0.5}
	_, h := newTestServer(t, []Provider{{"private-provider", "down-model", down}, {"other", "up-model", up}},
		appdb.Line{Original: "a secret lyric"})

	translate(t, h, `{"target_lang":"id","instructions":"private note"}`)
	up.input, up.output, up.cost = 0, 0, 0 // the next answer says nothing
	translate(t, h, `{"target_lang":"id"}`)

	stats := call[AIStatsResponse](t, h, "GET", "/api/ai-stats", "", 200)
	if len(stats.Models) != 2 || len(stats.Days) != 2 {
		t.Fatalf("stats = %+v", stats)
	}
	byModel := map[string]UsageDTO{}
	for _, m := range stats.Models {
		byModel[m.Model] = m
	}
	got := byModel["up-model"]
	got.DurationMs = 0
	// Each translation is followed by a review request; only the two
	// translations reported usage, and one of them reported nothing.
	if got != (UsageDTO{Model: "up-model", Requests: 4, Fallbacks: 4, TokenRequests: 1, InputTokens: 100, OutputTokens: 20, CostRequests: 1, Cost: 0.5}) {
		t.Errorf("up = %+v", got)
	}
	if d := byModel["down-model"]; d.Requests != 4 || d.Failures != 4 || d.TokenRequests != 0 || d.CostRequests != 0 {
		t.Errorf("down = %+v", d)
	}

	// Totals only: nothing about the song, the user, or the server.
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/ai-stats?days=all", nil))
	for _, private := range []string{"t1", "Song", "secret lyric", "private note", "private-tunnel", "private-provider", "dial "} {
		if strings.Contains(rec.Body.String(), private) {
			t.Errorf("the public figures contain %q: %s", private, rec.Body)
		}
	}
}

func TestAIStatsPeriods(t *testing.T) {
	s := openTestServer(t, t.TempDir(), nil)
	s.logs.Create(&appdb.AIUsage{Day: "2000-01-01", Model: "old", Requests: 1})
	h := NewRouter(s, "", "")
	for query, want := range map[string]int{"": 0, "?days=7": 0, "?days=30": 0, "?days=all": 1} {
		if got := call[AIStatsResponse](t, h, "GET", "/api/ai-stats"+query, "", 200); len(got.Models) != want {
			t.Errorf("%q: %+v", query, got)
		}
	}
	call[map[string]string](t, h, "GET", "/api/ai-stats?days=1", "", 400)
}
