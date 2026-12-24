package gemini

import (
	"context"
	"testing"

	"lrc-translate/backend/internal/aiusage"
	"lrc-translate/backend/internal/quota"
)

func TestARefusedRequestIsNotCountedAsSent(t *testing.T) {
	store := quota.New(nil, 1, 0) // nothing left
	ctx, meter := aiusage.With(store.Context(context.Background(), quota.Visitor{}))
	if _, err := New("k", "m").Complete(ctx, "x"); !quota.Refused(err) {
		t.Fatalf("err = %v", err)
	}
	if got := meter.Total().Sent; got != 0 {
		t.Errorf("counted %d as sent", got)
	}
}
