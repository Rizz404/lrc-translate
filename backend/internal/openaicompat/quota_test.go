package openaicompat

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"lrc-translate/backend/internal/aiusage"
	"lrc-translate/backend/internal/llmprompt"
	"lrc-translate/backend/internal/quota"
)

// Every kind of request this client sends goes through the daily limits.
func TestEveryRequestIsLimited(t *testing.T) {
	var received atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { received.Add(1) }))
	defer srv.Close()

	store := quota.New(nil, 1, 0) // nothing left
	ctx, meter := aiusage.With(store.Context(context.Background(), quota.Visitor{}))
	c := New(srv.URL, "", "m")
	for name, send := range map[string]func() error{
		"single line": func() error { _, err := c.Translate(ctx, "x", "en", "id"); return err },
		"batch": func() error {
			_, err := c.TranslateBatch(ctx, []string{"x"}, "en", "id", llmprompt.Hints{})
			return err
		},
		"completion": func() error { _, err := c.Complete(ctx, "x"); return err },
		"embedding":  func() error { _, err := c.Embed(ctx, []string{"x"}); return err },
		"tool call":  func() error { _, err := c.Chat(ctx, nil, nil); return err },
	} {
		var refused *quota.Refusal
		if err := send(); !errors.As(err, &refused) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if received.Load() != 0 {
		t.Errorf("%d requests reached the server", received.Load())
	}
	// Nor does the monitoring see them as sent.
	if got := meter.Total().Sent; got != 0 {
		t.Errorf("%d refused requests counted as sent", got)
	}
}
