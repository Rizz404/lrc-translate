package localllm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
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

	_, err := New(srv.URL, "", "test-model").TranslateBatch(context.Background(), []string{"a private lyric"}, "en", "id", "")
	if err == nil || !strings.Contains(err.Error(), "model_not_found") || strings.Contains(err.Error(), "a private lyric") {
		t.Errorf("unexpected error: %v", err)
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
