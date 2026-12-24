package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	appdb "lrc-translate/backend/internal/db"
	"lrc-translate/backend/internal/llmprompt"
	"lrc-translate/backend/internal/openaicompat"
	"lrc-translate/backend/internal/quota"
)

// usageByModel is what the public figures say, without the durations.
func usageByModel(t *testing.T, h http.Handler) map[string]UsageDTO {
	t.Helper()
	out := map[string]UsageDTO{}
	for _, m := range call[AIStatsResponse](t, h, "GET", "/api/ai-stats", "", 200).Models {
		m.DurationMs = 0
		out[m.Model] = m
	}
	return out
}

func TestARefusedReviewIsNotAModelFailure(t *testing.T) {
	_, h, _ := limited(t, 1, 20, "good")
	translate(t, h, `{"target_lang":"id"}`)
	if got := usageByModel(t, h); len(got) != 1 || got["good"].Requests != 1 || got["good"].Failures != 0 {
		t.Errorf("figures = %+v", got)
	}
}

func TestARefusedRetryIsNotAModelFailure(t *testing.T) {
	defer fastRetries()()
	_, h, _ := limited(t, 2, 20, "broken")
	translate(t, h, `{"target_lang":"id"}`)
	// Two requests failed at the model; the third was never sent.
	if got := usageByModel(t, h)["broken"]; got.Requests != 2 || got.Failures != 2 {
		t.Errorf("figures = %+v", got)
	}
}

func TestARevisionCutByTheLimitCountsWhatWasSent(t *testing.T) {
	h, _ := revising(t, 3, "good")
	revise_(t, h)
	got := usageByModel(t, h)["good"]
	want := UsageDTO{Model: "good", Requests: 1, TokenRequests: 1, InputTokens: 300, OutputTokens: 30}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// embedding asks the real client for the vectors of many lines, which takes
// more than one request.
type embedding struct {
	client *openaicompat.Client
	lines  int
}

func (e embedding) Examples(ctx context.Context, _, _ string, _ []string) ([]llmprompt.Example, error) {
	_, err := e.client.Embed(ctx, make([]string, e.lines))
	return nil, err
}

func (embedding) Model() string { return "embed" }

func TestARefusedEmbeddingIsNeitherARequestNorAFailure(t *testing.T) {
	vectors := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Input []string `json:"input"`
		}
		raw, _ := io.ReadAll(r.Body)
		json.Unmarshal(raw, &body)
		data := make([]map[string]any, len(body.Input))
		for i := range data {
			data[i] = map[string]any{"index": i, "embedding": []float32{1}}
		}
		json.NewEncoder(w).Encode(map[string]any{"data": data})
	}))
	defer vectors.Close()

	for name, tt := range map[string]struct {
		perVisitor int
		embedded   int64
	}{
		// The last request is kept for the translation, so none is sent.
		"before the first request": {1, 0},
		// One of two requests goes out, the other is refused.
		"between two requests": {2, 1},
	} {
		t.Run(name, func(t *testing.T) {
			s := openTestServer(t, t.TempDir(), []Provider{{"a", "m", &fakeAI{}}})
			s.Quota = quota.New(s.logs, tt.perVisitor, 20)
			s.Examples = embedding{openaicompat.New(vectors.URL, "", "embed"), 200}
			s.db.Create(&appdb.Track{ID: "t1", Lines: []appdb.Line{{Original: "x"}}})
			h := NewRouter(s, "", "")
			translate(t, h, `{"target_lang":"id"}`)

			got := usageByModel(t, h)["embed"]
			if got.Requests != tt.embedded || got.Failures != 0 {
				t.Errorf("figures = %+v", got)
			}
		})
	}
}
