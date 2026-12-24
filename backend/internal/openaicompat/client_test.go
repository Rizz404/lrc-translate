package openaicompat

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	"lrc-translate/backend/internal/aiusage"
	"lrc-translate/backend/internal/llmerr"
	"lrc-translate/backend/internal/llmprompt"
)

func chatResponse(content, finishReason string) map[string]any {
	return map[string]any{
		"choices": []map[string]any{
			{
				"message":       map[string]string{"role": "assistant", "content": content},
				"finish_reason": finishReason,
			},
		},
	}
}

func TestTranslate_SucceedsFirstTry(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(chatResponse("halo dunia", "stop"))
	}))
	defer srv.Close()

	c := New(srv.URL, "", "test-model")
	got, err := c.Translate(context.Background(), "hello world", "en", "id")
	if err != nil {
		t.Fatalf("Translate returned error: %v", err)
	}
	if got != "halo dunia" {
		t.Errorf("got %q, want %q", got, "halo dunia")
	}
}

func TestTranslate_StripsThinkBlockAndQuotes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(chatResponse("<think>hmm let's see...</think>\"halo dunia\"", "stop"))
	}))
	defer srv.Close()

	c := New(srv.URL, "", "test-model")
	got, err := c.Translate(context.Background(), "hello world", "en", "id")
	if err != nil {
		t.Fatalf("Translate returned error: %v", err)
	}
	if got != "halo dunia" {
		t.Errorf("got %q, want %q", got, "halo dunia")
	}
}

func TestTranslate_SendsBearerTokenWhenAPIKeySet(t *testing.T) {
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		json.NewEncoder(w).Encode(chatResponse("ok", "stop"))
	}))
	defer srv.Close()

	c := New(srv.URL, "sk-secret", "test-model")
	if _, err := c.Translate(context.Background(), "hi", "en", "id"); err != nil {
		t.Fatalf("Translate returned error: %v", err)
	}
	if gotAuth != "Bearer sk-secret" {
		t.Errorf("got Authorization %q, want %q", gotAuth, "Bearer sk-secret")
	}
}

func TestTranslate_OmitsAuthHeaderWhenAPIKeyEmpty(t *testing.T) {
	var gotAuth string
	sawHeader := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		sawHeader = r.Header.Get("Authorization") != ""
		json.NewEncoder(w).Encode(chatResponse("ok", "stop"))
	}))
	defer srv.Close()

	c := New(srv.URL, "", "test-model")
	if _, err := c.Translate(context.Background(), "hi", "en", "id"); err != nil {
		t.Fatalf("Translate returned error: %v", err)
	}
	if sawHeader {
		t.Errorf("expected no Authorization header, got %q", gotAuth)
	}
}

func TestTranslate_RetriesOnEmptyAnswerTruncatedByLength(t *testing.T) {
	var attempts int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&attempts, 1) < 3 {
			json.NewEncoder(w).Encode(chatResponse("", "length"))
			return
		}
		json.NewEncoder(w).Encode(chatResponse("ok", "stop"))
	}))
	defer srv.Close()

	c := New(srv.URL, "", "test-model")
	got, err := c.Translate(context.Background(), "hi", "en", "id")
	if err != nil {
		t.Fatalf("Translate returned error: %v", err)
	}
	if got != "ok" {
		t.Errorf("got %q, want %q", got, "ok")
	}
	if attempts != 3 {
		t.Errorf("expected 3 attempts, got %d", attempts)
	}
}

func TestTranslate_RetriesOn429ThenSucceeds(t *testing.T) {
	var attempts int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&attempts, 1) < 3 {
			w.WriteHeader(http.StatusTooManyRequests)
			w.Write([]byte(`{"error":"rate limited"}`))
			return
		}
		json.NewEncoder(w).Encode(chatResponse("ok", "stop"))
	}))
	defer srv.Close()

	c := New(srv.URL, "", "test-model")
	got, err := c.Translate(context.Background(), "hi", "en", "id")
	if err != nil {
		t.Fatalf("Translate returned error: %v", err)
	}
	if got != "ok" {
		t.Errorf("got %q, want %q", got, "ok")
	}
	if attempts != 3 {
		t.Errorf("expected 3 attempts (2 retries), got %d", attempts)
	}
}

func TestTranslate_RetriesOn5xxThenSucceeds(t *testing.T) {
	var attempts int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&attempts, 1) < 2 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		json.NewEncoder(w).Encode(chatResponse("ok", "stop"))
	}))
	defer srv.Close()

	c := New(srv.URL, "", "test-model")
	got, err := c.Translate(context.Background(), "hi", "en", "id")
	if err != nil {
		t.Fatalf("Translate returned error: %v", err)
	}
	if got != "ok" {
		t.Errorf("got %q, want %q", got, "ok")
	}
}

func TestTranslate_DoesNotRetryOn400(t *testing.T) {
	var attempts int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&attempts, 1)
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":{"message":"model not found"}}`))
	}))
	defer srv.Close()

	c := New(srv.URL, "", "test-model")
	_, err := c.Translate(context.Background(), "hi", "en", "id")
	if err == nil {
		t.Fatal("expected an error for 400 response, got nil")
	}
	if attempts != 1 {
		t.Errorf("expected exactly 1 attempt (no retry on 400), got %d", attempts)
	}
}

func TestTranslateBatch_ErrorLeavesOutTheResponseBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":{"message":"bad input: a private lyric","code":"model_not_found"}}`))
	}))
	defer srv.Close()

	_, err := New(srv.URL, "", "test-model").TranslateBatch(context.Background(), []string{"a private lyric"}, "en", "id", llmprompt.Hints{})
	if err == nil || !strings.Contains(err.Error(), "model_not_found") || strings.Contains(err.Error(), "a private lyric") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestTranslateBatch_AsksOnceAndLeavesTheLimitToTheModel(t *testing.T) {
	cases := []struct {
		name, content, finish string
		want                  []string
		retryable             bool
	}{
		{"answer", "<think>x</think>[\"satu\",\"dua\"]", "stop", []string{"satu", "dua"}, false},
		{"wrong count", "[\"satu\"]", "stop", nil, true},
		{"cut off", "[\"satu\",", "length", nil, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			var path string
			var sent map[string]any
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				path = r.URL.Path
				json.NewDecoder(r.Body).Decode(&sent)
				json.NewEncoder(w).Encode(chatResponse(tc.content, tc.finish))
			}))
			defer srv.Close()

			got, err := New(srv.URL+"/v1/", "", "test-model").TranslateBatch(context.Background(), []string{"one", "two"}, "en", "id", llmprompt.Hints{})
			if strings.Join(got, "|") != strings.Join(tc.want, "|") || (err == nil) != (tc.want != nil) {
				t.Fatalf("got %v, %v", got, err)
			}
			if err != nil && (llmerr.CodeOf(err) != llmerr.BadResponse || llmerr.Retryable(err) != tc.retryable) {
				t.Errorf("code %s, retryable %v", llmerr.CodeOf(err), llmerr.Retryable(err))
			}
			if calls != 1 || path != "/v1/chat/completions" || sent["model"] != "test-model" {
				t.Errorf("calls=%d path=%s model=%v", calls, path, sent["model"])
			}
			if _, capped := sent["max_tokens"]; capped {
				t.Error("max_tokens should be left to the model")
			}
		})
	}
}

func TestTranslateBatch_DropsATemperatureTheModelRejects(t *testing.T) {
	for _, tc := range []struct {
		name          string
		alwaysRejects bool
		wantCalls     int
	}{
		{"accepted without it", false, 2},
		{"rejected either way", true, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var sent []map[string]any
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var payload map[string]any
				json.NewDecoder(r.Body).Decode(&payload)
				sent = append(sent, payload)
				if _, has := payload["temperature"]; has || tc.alwaysRejects {
					w.WriteHeader(http.StatusBadRequest)
					w.Write([]byte(`{"error":{"message":"temperature is not supported by this model"}}`))
					return
				}
				json.NewEncoder(w).Encode(chatResponse(`["satu"]`, "stop"))
			}))
			defer srv.Close()

			got, err := New(srv.URL, "", "test-model").TranslateBatch(context.Background(), []string{"one"}, "en", "id", llmprompt.Hints{})
			if len(sent) != tc.wantCalls {
				t.Fatalf("asked %d times, want %d", len(sent), tc.wantCalls)
			}
			if tc.alwaysRejects {
				if llmerr.CodeOf(err) != llmerr.Rejected {
					t.Errorf("unexpected error: %v", err)
				}
				return
			}
			if err != nil || len(got) != 1 || got[0] != "satu" {
				t.Fatalf("got %v, %v", got, err)
			}
			if sent[1]["model"] != "test-model" || !reflect.DeepEqual(sent[0]["messages"], sent[1]["messages"]) {
				t.Errorf("the second request differs in more than the temperature: %v", sent[1])
			}
		})
	}
}

func TestRemembersWhichModelRejectsTemperature(t *testing.T) {
	for _, tc := range []struct {
		name  string
		then  int    // status of the request without temperature
		later string // what the next call sends
	}{
		{"it was the temperature", http.StatusOK, "without"},
		{"the repeat failed for a passing reason", http.StatusTooManyRequests, "without"},
		{"it was something else", http.StatusBadRequest, "with,without"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var sent []string // "with" or "without" temperature, of model "old"
			other := 0
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var payload map[string]any
				json.NewDecoder(r.Body).Decode(&payload)
				_, has := payload["temperature"]
				if payload["model"] != "old" {
					if has {
						other++
					}
				} else if has {
					sent = append(sent, "with")
					w.WriteHeader(http.StatusBadRequest)
					w.Write([]byte(`{"error":{"message":"temperature is not supported"}}`))
					return
				} else {
					sent = append(sent, "without")
					if tc.then != http.StatusOK {
						w.WriteHeader(tc.then)
						return
					}
				}
				json.NewEncoder(w).Encode(chatResponse("ok", "stop"))
			}))
			defer srv.Close()

			old := New(srv.URL, "", "old")
			old.Complete(context.Background(), "hi")
			sent = nil
			old.Complete(context.Background(), "hi")
			if got := strings.Join(sent, ","); got != tc.later {
				t.Errorf("the second call sent %q, want %q", got, tc.later)
			}
			if _, err := New(srv.URL, "", "new").Complete(context.Background(), "hi"); err != nil || other != 1 {
				t.Errorf("another model lost its temperature: %d, %v", other, err)
			}
		})
	}
}

func TestTranslate_GivesUpAfterMaxAttempts(t *testing.T) {
	var attempts int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&attempts, 1)
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()

	c := New(srv.URL, "", "test-model")
	_, err := c.Translate(context.Background(), "hi", "en", "id")
	if err == nil {
		t.Fatal("expected an error after exhausting retries, got nil")
	}
	if attempts != maxAttempts {
		t.Errorf("expected %d attempts, got %d", maxAttempts, attempts)
	}
}

func TestReportsUsageAndCost(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Omniroute-Response-Cost", "0.0025000000")
		w.Write([]byte(`{"choices":[{"message":{"content":"[\"a\"]"}}],"usage":{"prompt_tokens":7,"completion_tokens":3}}`))
	}))
	defer srv.Close()

	ctx, meter := aiusage.With(context.Background())
	if _, err := New(srv.URL, "", "m").TranslateBatch(ctx, []string{"x"}, "en", "id", llmprompt.Hints{}); err != nil {
		t.Fatal(err)
	}
	if got := meter.Total(); got != (aiusage.Total{Sent: 1, TokensKnown: true, Input: 7, Output: 3, CostKnown: true, Cost: 0.0025}) {
		t.Errorf("total = %+v", got)
	}
}
