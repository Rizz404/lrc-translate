// Package gemini is a client for the Google AI Studio (Gemini) generateContent
// API. It only serves the deprecated GEMINI_* settings; new setups reach Gemini
// through internal/openaicompat — see docs/decisions.md (ADR-018).
package gemini

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"strings"
	"time"

	"lrc-translate/backend/internal/aiusage"
	"lrc-translate/backend/internal/llmerr"
	"lrc-translate/backend/internal/llmprompt"
	"lrc-translate/backend/internal/quota"
)

// defaultBaseURL is the real Gemini API host. Overridden by tests (same
// package, unexported field) to point at an httptest server instead.
const defaultBaseURL = "https://generativelanguage.googleapis.com"

// Client talks to the Gemini generateContent API.
type Client struct {
	apiKey  string
	model   string
	http    *http.Client
	baseURL string
}

// New creates a Client. model may be empty to use a sane default.
func New(apiKey, model string) *Client {
	if model == "" {
		model = "gemini-2.5-flash"
	}
	return &Client{
		apiKey:  apiKey,
		model:   model,
		baseURL: defaultBaseURL,
		// One request covers a whole song, so give it real room.
		http: &http.Client{Timeout: 2 * time.Minute, Transport: quota.Transport},
	}
}

// maxAttempts was 3 with a ~1-3s linear backoff — nowhere near enough
// headroom for a bulk caller (e.g. handleGetAIReference translating a whole
// song's worth of lines at once) hammering the free tier's rate limit: a
// burst of concurrent requests exhausts it almost immediately, and 3 short
// retries all land inside that same still-exhausted window.
//
// A much longer backoff (6 attempts, up to ~60s total) was tried and then
// walked back after live testing showed it doesn't actually help: a line
// that's still 429ing after a full minute of waiting isn't recovering from
// a brief per-minute burst, it's hit a harder cap (most likely the free
// tier's per-day request quota) that no amount of in-request backoff can
// wait out — it only made a real failure take a minute to surface instead
// of a few seconds, for the exact same outcome. This is deliberately closer
// to the original: enough backoff to smooth over a genuine brief burst,
// short enough that a harder/longer-lived limit still fails fast so the
// caller (see ai_reference_handler.go's per-line "failed" reporting and its
// "coba lagi baris yang gagal" retry) isn't left hanging.
const maxAttempts = 4

// Translate sends one line of song lyrics through Gemini, retrying with
// backoff on 429 (rate limited) and 5xx responses.
func (c *Client) Translate(ctx context.Context, text, sourceLang, targetLang string) (string, error) {
	prompt := llmprompt.Build(text, sourceLang, targetLang)

	body, err := json.Marshal(map[string]any{
		"contents": []map[string]any{
			{"parts": []map[string]string{{"text": prompt}}},
		},
		"generationConfig": map[string]any{
			"temperature":     0.3,
			"maxOutputTokens": 300,
		},
	})
	if err != nil {
		return "", err
	}

	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		text, retryable, err := c.doRequest(ctx, body)
		if err == nil {
			return strings.Trim(text, "\"“”"), nil
		}
		lastErr = err
		if !retryable || attempt == maxAttempts {
			break
		}

		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(exponentialBackoff(attempt)):
		}
	}
	return "", lastErr
}

// TranslateBatch sends every targeted line of a song in one request, letting
// the model use the whole song as context — see llmprompt.BuildBatch. It asks
// once; the caller decides about retries and other models.
func (c *Client) TranslateBatch(ctx context.Context, lines []string, sourceLang, targetLang string, hints llmprompt.Hints) ([]string, error) {
	if len(lines) == 0 {
		return nil, nil
	}
	answer, err := c.Complete(ctx, llmprompt.BuildBatch(lines, sourceLang, targetLang, hints))
	if err != nil {
		return nil, err
	}
	out, err := llmprompt.ParseBatch(answer, len(lines))
	if err != nil {
		return nil, llmerr.WrapRetryable(llmerr.BadResponse, err)
	}
	return out, nil
}

// Complete sends one prompt about a whole song and returns the answer's text.
// It asks once.
func (c *Client) Complete(ctx context.Context, prompt string) (string, error) {
	body, err := json.Marshal(map[string]any{
		"contents": []map[string]any{
			{"parts": []map[string]string{{"text": prompt}}},
		},
		// No maxOutputTokens: the default is the model's own limit, and a
		// smaller one cuts long songs off (thinking tokens count against it).
		"generationConfig": map[string]any{"temperature": 0.3},
	})
	if err != nil {
		return "", err
	}
	text, _, err := c.doRequest(ctx, body)
	return text, err
}

// exponentialBackoff doubles each attempt (1s, 2s, 4s for attempts 1-3, ~7s
// total across all of maxAttempts=4's retries) plus up to 300ms of jitter so
// a burst of concurrent callers retrying at the same moment doesn't just
// recreate the same burst on the next attempt. See maxAttempts' doc comment
// for why this stays short rather than growing to wait out a much longer
// (e.g. daily) quota window that backoff can't actually shorten.
func exponentialBackoff(attempt int) time.Duration {
	backoff := time.Duration(1<<uint(attempt-1)) * time.Second
	backoff += time.Duration(rand.Intn(300)) * time.Millisecond
	return backoff
}

// doRequest posts body to the generateContent endpoint and returns the
// first candidate's raw text (untrimmed of surrounding quotes — Translate
// and TranslateBatch each handle that differently).
func (c *Client) doRequest(ctx context.Context, body []byte) (text string, retryable bool, err error) {
	url := fmt.Sprintf("%s/v1beta/models/%s:generateContent", c.baseURL, c.model)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", false, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", c.apiKey)

	resp, err := c.http.Do(req)
	if !quota.Refused(err) {
		aiusage.Sent(ctx)
	}
	if err != nil {
		err, retryable = llmerr.FromTransport(fmt.Errorf("gemini: request failed: %w", err))
		return "", retryable, err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		err, retryable = llmerr.FromStatus(resp.StatusCode, fmt.Errorf("gemini: status %d %s", resp.StatusCode, llmerr.ErrorLabel(respBody)))
		return "", retryable, err
	}

	var parsed struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
			FinishReason string `json:"finishReason"`
		} `json:"candidates"`
		Usage struct {
			Prompt     int64 `json:"promptTokenCount"`
			Candidates int64 `json:"candidatesTokenCount"`
			Thoughts   int64 `json:"thoughtsTokenCount"`
		} `json:"usageMetadata"`
	}
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return "", false, llmerr.Wrap(llmerr.BadResponse, fmt.Errorf("gemini: decode response: %w", err))
	}
	aiusage.Received(ctx, parsed.Usage.Prompt, parsed.Usage.Candidates+parsed.Usage.Thoughts, 0)
	if len(parsed.Candidates) > 0 && parsed.Candidates[0].FinishReason == "MAX_TOKENS" {
		// Asking again would be cut off at the same place.
		return "", false, llmerr.Wrap(llmerr.BadResponse, fmt.Errorf("gemini: answer cut off at the output token limit"))
	}
	if len(parsed.Candidates) == 0 || len(parsed.Candidates[0].Content.Parts) == 0 {
		reason := "unknown"
		if len(parsed.Candidates) > 0 {
			reason = parsed.Candidates[0].FinishReason
		}
		return "", false, llmerr.Wrap(llmerr.BadResponse, fmt.Errorf("gemini: no translation returned (finishReason=%s)", reason))
	}
	return strings.TrimSpace(parsed.Candidates[0].Content.Parts[0].Text), false, nil
}
