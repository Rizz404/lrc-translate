package quota

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptrace"
	"sync/atomic"
)

type payerKey struct{}

type payer struct {
	store   *Store
	visitor Visitor
	keep    int
}

// Context returns a context whose AI requests are counted against v.
func (s *Store) Context(ctx context.Context, v Visitor) context.Context {
	return context.WithValue(ctx, payerKey{}, payer{store: s, visitor: v})
}

// Keep returns a context whose requests are refused once only n are left, for
// work that must not use up what the main task still needs.
func Keep(ctx context.Context, n int) context.Context {
	p, ok := ctx.Value(payerKey{}).(payer)
	if !ok {
		return ctx
	}
	p.keep = n
	return context.WithValue(ctx, payerKey{}, p)
}

// Refused reports whether a daily limit stopped a request before it was sent.
func Refused(err error) bool {
	var refusal *Refusal
	return errors.As(err, &refusal)
}

// Transport counts every request whose context came from Store.Context, before
// it is sent, so retries and repeated requests are counted too. An AI client
// uses it for all its requests. A context without one, as in cmd/eval, is not
// limited.
var Transport http.RoundTripper = transport{}

type transport struct{}

func (transport) RoundTrip(req *http.Request) (*http.Response, error) {
	p, ok := req.Context().Value(payerKey{}).(payer)
	if !ok {
		return http.DefaultTransport.RoundTrip(req)
	}
	refund, err := p.store.take(p.visitor, p.keep)
	if err != nil {
		if req.Body != nil {
			req.Body.Close()
		}
		return nil, err
	}
	// A server that was never reached got nothing, so that is not counted.
	var sent atomic.Bool
	ctx := httptrace.WithClientTrace(req.Context(), &httptrace.ClientTrace{
		WroteHeaders: func() { sent.Store(true) },
	})
	resp, err := http.DefaultTransport.RoundTrip(req.WithContext(ctx))
	if err != nil && !sent.Load() {
		refund()
	}
	return resp, err
}
