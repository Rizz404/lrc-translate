// Package llmerr classifies AI provider failures into short, stable codes.
// The code is safe to store and show to users; the wrapped error can contain
// server URLs or response bodies and belongs in the server log only.
package llmerr

import (
	"context"
	"errors"
	"net"
	"net/http"
)

// Code is mirrored by FailureReason in frontend/src/api/types.ts.
type Code string

const (
	NotConfigured Code = "not_configured"
	Unavailable   Code = "unavailable"
	Timeout       Code = "timeout"
	RateLimited   Code = "rate_limited"
	Auth          Code = "auth"
	Rejected      Code = "rejected"
	BadResponse   Code = "bad_response"
	Canceled      Code = "canceled"
	Other         Code = "other"
)

type codedError struct {
	code Code
	err  error
}

func (e *codedError) Error() string { return e.err.Error() }
func (e *codedError) Unwrap() error { return e.err }

// Wrap attaches code to err.
func Wrap(code Code, err error) error { return &codedError{code, err} }

// CodeOf returns the code attached to err, or a best guess.
func CodeOf(err error) Code {
	if errors.Is(err, context.Canceled) {
		return Canceled
	}
	var coded *codedError
	if errors.As(err, &coded) {
		return coded.code
	}
	return Other
}

// FromTransport classifies an error from http.Client.Do. A timeout is not
// worth retrying: the provider already had its full time budget.
func FromTransport(err error) (coded error, retryable bool) {
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return Wrap(Timeout, err), false
	}
	return Wrap(Unavailable, err), true
}

// FromStatus classifies a non-200 response.
func FromStatus(status int, err error) (coded error, retryable bool) {
	switch {
	case status == http.StatusTooManyRequests:
		return Wrap(RateLimited, err), true
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		return Wrap(Auth, err), false
	case status == http.StatusNotFound:
		// Unknown model, or a tunnel (e.g. ngrok) whose server is offline.
		return Wrap(Unavailable, err), false
	case status >= 500:
		return Wrap(Unavailable, err), true
	default:
		return Wrap(Rejected, err), false
	}
}
