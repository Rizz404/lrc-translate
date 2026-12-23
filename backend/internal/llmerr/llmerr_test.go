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
	}{
		{429, RateLimited, true}, {401, Auth, false}, {403, Auth, false},
		{404, Unavailable, false}, {503, Unavailable, true}, {400, Rejected, false},
	}
	for _, tt := range tests {
		err, retryable := FromStatus(tt.status, errors.New("x"))
		if CodeOf(fmt.Errorf("outer: %w", err)) != tt.want || retryable != tt.retryable {
			t.Errorf("status %d: got %s retryable=%v", tt.status, CodeOf(err), retryable)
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
	if coded, retryable := FromTransport(err); CodeOf(coded) != Timeout || retryable {
		t.Errorf("timeout: got %s retryable=%v", CodeOf(coded), retryable)
	}

	_, err = http.Get("http://127.0.0.1:1")
	if coded, retryable := FromTransport(err); CodeOf(coded) != Unavailable || !retryable {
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
