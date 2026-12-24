package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	appdb "lrc-translate/backend/internal/db"
	"lrc-translate/backend/internal/openaicompat"
	"lrc-translate/backend/internal/quota"
)

// proposingServer proposes one more line each turn and never stops by itself.
// The model named "flaky" fails from its second turn on.
func proposingServer(t *testing.T) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var received atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received.Add(1)
		var body struct {
			Model    string `json:"model"`
			Messages []struct {
				Role string `json:"role"`
			} `json:"messages"`
		}
		json.NewDecoder(r.Body).Decode(&body)
		turn := 1
		for _, m := range body.Messages {
			if m.Role == "assistant" {
				turn++
			}
		}
		if body.Model == "flaky" && turn > 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		args := fmt.Sprintf(`{"line":%d,"translation":"new %d","reason":"r"}`, turn, turn)
		json.NewEncoder(w).Encode(map[string]any{"choices": []map[string]any{{"message": map[string]any{
			"role": "assistant",
			"tool_calls": []map[string]any{{"id": "c", "type": "function",
				"function": map[string]string{"name": "propose_change", "arguments": args}}},
		}}}, "usage": map[string]int{"prompt_tokens": 100, "completion_tokens": 10}})
	}))
	t.Cleanup(srv.Close)
	return srv, &received
}

func revising(t *testing.T, perVisitor int, models ...string) (http.Handler, *atomic.Int32) {
	t.Helper()
	ai, received := proposingServer(t)
	var providers []Provider
	for _, m := range models {
		providers = append(providers, Provider{"a", m, openaicompat.New(ai.URL, "", m)})
	}
	s := openTestServer(t, t.TempDir(), providers)
	s.Quota = quota.New(s.logs, perVisitor, 20)
	if err := s.db.Create(&appdb.Track{ID: "t1", Lines: revisionLines()}).Error; err != nil {
		t.Fatal(err)
	}
	return NewRouter(s, "", ""), received
}

func TestARevisionStoppedByTheLimitKeepsItsProposals(t *testing.T) {
	for name, tt := range map[string]struct {
		perVisitor int
		models     []string
		proposals  int
	}{
		"between two turns": {3, []string{"good"}, 3},
		// The first model's proposal stays when no other one may be asked.
		"after a failed model": {2, []string{"flaky", "good"}, 1},
	} {
		t.Run(name, func(t *testing.T) {
			defer fastRetries()()
			h, received := revising(t, tt.perVisitor, tt.models...)
			before := stored(t, h)

			run := revise_(t, h)
			if len(run.Proposals) != tt.proposals || !run.Cut || run.RetryAt == nil || run.Error != "" {
				t.Fatalf("unexpected run: %+v", run)
			}
			if int(received.Load()) != tt.perVisitor || limits(t, h).Server.Used != tt.perVisitor {
				t.Errorf("received %d, want every turn counted up to %d", received.Load(), tt.perVisitor)
			}
			if after := stored(t, h); fmt.Sprint(after) != fmt.Sprint(before) {
				t.Errorf("proposing saved something: %v", after)
			}
			// What was proposed can still be accepted.
			path := fmt.Sprintf("/api/tracks/t1/revise/%d/accept", run.Proposals[0].LineID)
			if got := call[LineDTO](t, h, "POST", path, fmt.Sprintf(`{"run_id":%q}`, run.ID), 200); got.Translation != "new 1" {
				t.Errorf("accepted line = %+v", got)
			}
		})
	}
}

func TestARevisionPastTheLimitIsRefused(t *testing.T) {
	h, received := revising(t, 1, "good")
	revise_(t, h)

	rec := request(h, "POST", "/api/tracks/t1/revise", `{"instruction":"again"}`)
	var body struct {
		Reason  string `json:"reason"`
		RetryAt string `json:"retry_at"`
	}
	json.Unmarshal(rec.Body.Bytes(), &body)
	if rec.Code != 429 || body.Reason != "visitor_limit" || body.RetryAt == "" || received.Load() != 1 {
		t.Errorf("%d %s, received %d", rec.Code, rec.Body, received.Load())
	}
}
