// Package aiusage counts what the AI requests of one job cost. The clients
// report to the Meter carried by their context, if there is one.
package aiusage

import (
	"context"
	"sync"
)

// Meter collects the requests made under one context.
type Meter struct {
	mu                                   sync.Mutex
	sent, received, withTokens, withCost int
	input, output                        int64
	cost                                 float64
}

// Total is what a Meter saw. Tokens and Cost are known only when every answer
// reported them.
type Total struct {
	Sent          int
	TokensKnown   bool
	Input, Output int64
	CostKnown     bool
	Cost          float64
}

type key struct{}

// With returns a context whose requests are counted by the returned Meter.
func With(ctx context.Context) (context.Context, *Meter) {
	m := &Meter{}
	return context.WithValue(ctx, key{}, m), m
}

// Sent notes a request about to be made.
func Sent(ctx context.Context) {
	if m, ok := ctx.Value(key{}).(*Meter); ok {
		m.mu.Lock()
		defer m.mu.Unlock()
		m.sent++
	}
}

// Received notes a successful answer. Zero tokens or cost means the server did
// not say: gateways report a cost of 0 for subscription models.
func Received(ctx context.Context, input, output int64, cost float64) {
	m, ok := ctx.Value(key{}).(*Meter)
	if !ok {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.received++
	if input+output > 0 {
		m.withTokens++
		m.input, m.output = m.input+input, m.output+output
	}
	if cost > 0 {
		m.withCost++
		m.cost += cost
	}
}

// Total sums up the requests so far.
func (m *Meter) Total() Total {
	m.mu.Lock()
	defer m.mu.Unlock()
	t := Total{Sent: m.sent}
	if m.received > 0 && m.withTokens == m.received {
		t.TokensKnown, t.Input, t.Output = true, m.input, m.output
	}
	if m.received > 0 && m.withCost == m.received {
		t.CostKnown, t.Cost = true, m.cost
	}
	return t
}
