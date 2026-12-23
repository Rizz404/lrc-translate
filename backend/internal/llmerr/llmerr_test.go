package llmerr

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFromStatus(t *testing.T) {
	tests := []struct {
		status    int
		want      Code
		retryable bool
		server    bool
	}{
		{429, RateLimited, true, false}, {401, Auth, false, true}, {403, Auth, false, false},
		{404, Unavailable, false, false}, {503, Unavailable, true, false}, {400, Rejected, false, false},
	}
	for _, tt := range tests {
		err, retryable := FromStatus(tt.status, errors.New("x"))
		if CodeOf(fmt.Errorf("outer: %w", err)) != tt.want || retryable != tt.retryable {
			t.Errorf("status %d: got %s retryable=%v", tt.status, CodeOf(err), retryable)
		}
		if Retryable(err) != tt.retryable || ServerFailed(err) != tt.server {
			t.Errorf("status %d: Retryable=%v ServerFailed=%v", tt.status, Retryable(err), ServerFailed(err))
		}
	}
}

func TestFromTransport(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
	defer srv.Close()
	defer close(release)

	client := http.Client{Timeout: 50 * time.Millisecond}
	_, err := client.Get(srv.URL)
	if coded, retryable := FromTransport(err); CodeOf(coded) != Timeout || retryable || ServerFailed(coded) {
		t.Errorf("timeout: got %s retryable=%v", CodeOf(coded), retryable)
	}

	_, err = http.Get("http://127.0.0.1:1")
	if coded, retryable := FromTransport(err); CodeOf(coded) != Unavailable || !retryable || !ServerFailed(coded) {
		t.Errorf("refused: got %s retryable=%v", CodeOf(coded), retryable)
	}

	if got := CodeOf(Wrap(Unavailable, context.Canceled)); got != Canceled {
		t.Errorf("canceled: got %s", got)
	}
	if got := CodeOf(context.DeadlineExceeded); got != Timeout {
		t.Errorf("deadline: got %s", got)
	}
}

func TestErrorLabelKeepsOnlyTheCode(t *testing.T) {
	cases := map[string]string{
		`{"error":{"code":400,"status":"INVALID_ARGUMENT","message":"a lyric"}}`:      "INVALID_ARGUMENT",
		`{"error":{"code":"model_not_found","type":"invalid_request_error"}}`:         "model_not_found",
		`{"error":{"code":"Input was: a private lyric","message":"a private lyric"}}`: "",
		`{"error":"a private lyric"}`: "",
		`a private lyric`:             "",
	}
	for body, want := range cases {
		if got := ErrorLabel([]byte(body)); got != want {
			t.Errorf("ErrorLabel(%s) = %q, want %q", body, got, want)
		}
	}
}
