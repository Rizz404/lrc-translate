package aiusage

import (
	"context"
	"testing"
)

func TestTotalsAreKnownOnlyWhenEveryAnswerReportsThem(t *testing.T) {
	ctx, m := With(context.Background())
	if got := m.Total(); got != (Total{}) {
		t.Errorf("empty = %+v", got)
	}
	Sent(ctx)
	Received(ctx, 10, 5, 0.5)
	Sent(ctx)
	Received(ctx, 1, 1, 0.25)
	if got := m.Total(); got != (Total{Sent: 2, TokensKnown: true, Input: 11, Output: 6, CostKnown: true, Cost: 0.75}) {
		t.Errorf("complete = %+v", got)
	}
	// One answer without usage or cost makes both totals unknown.
	Sent(ctx)
	Received(ctx, 0, 0, 0)
	if got := m.Total(); got != (Total{Sent: 3}) {
		t.Errorf("incomplete = %+v", got)
	}
}

func TestNoMeterNoCounting(t *testing.T) {
	Sent(context.Background())
	Received(context.Background(), 1, 1, 1)
}
