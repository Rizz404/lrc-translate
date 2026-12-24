// Package openaicompat is a client for any server with an OpenAI-compatible
// chat completions API: a gateway such as OmniRoute, a self-hosted server such
// as LM Studio or Ollama, or a cloud provider. See docs/decisions.md (ADR-018).
package openaicompat

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"lrc-translate/backend/internal/aiusage"
	"lrc-translate/backend/internal/llmerr"
	"lrc-translate/backend/internal/llmprompt"
	"lrc-translate/backend/internal/quota"
)

// Client talks to one model on one server.
type Client struct {
	baseURL string
	apiKey  string
	model   string
	// noTemperature is set once the model has refused temperature, so later
	// requests leave it out until the server restarts.
	noTemperature atomic.Bool
	http          *http.Client
	// httpBatch is used for TranslateBatch instead of http's 120s timeout.
	// A batch request runs the reasoning-model overhead described below
	// once for the whole song instead of once per line (see TranslateBatch's
	// doc comment), but that one request still has to finish generating
	// every line's worth of content — and hidden reasoning — before
	// returning, which routinely runs past 120s on constrained local
	// hardware. See docs/decisions.md (ADR-009, ADR-012).
	httpBatch *http.Client
}

// New creates a Client. baseURL includes /v1 where the server uses it. apiKey
// may be empty for a server that doesn't require one.
func New(baseURL, apiKey, model string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		apiKey:  apiKey,
		model:   model,
		// Local inference is CPU/GPU-bound on whatever's hosting it — no
		// cloud-scale batching — and a "thinking"/reasoning model (see
		// maxTokens below) can take a good while to work through its hidden
		// reasoning before ever emitting the actual translated line. Give it
		// real room before giving up.
		// Both count against the daily limits, see internal/quota.
		http:      &http.Client{Timeout: 120 * time.Second, Transport: quota.Transport},
		httpBatch: &http.Client{Timeout: 15 * time.Minute, Transport: quota.Transport},
	}
}

const maxAttempts = 3

// maxTokens is deliberately generous: a reasoning model (e.g. the Qwen3
// family) burns an outsized, unpredictable chunk of the completion budget on
// hidden chain-of-thought before it ever writes the actual answer — hand
// testing against LM Studio saw ~220 completion tokens spent translating a
// three-word phrase, almost all of it reasoning. A tight budget risks the
// response getting cut off (finishReason "length") with an empty answer, see
// doTranslate's handling of that case.
const maxTokens = 2048

// Translate sends one line of song lyrics through the local model, retrying
// with backoff on 429 (rate limited), 5xx, and a truncated-empty-answer
// response.
func (c *Client) Translate(ctx context.Context, text, sourceLang, targetLang string) (string, error) {
	prompt := llmprompt.Build(text, sourceLang, targetLang)

	body, err := json.Marshal(map[string]any{
		"model": c.model,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
		"temperature": 0.3,
		"max_tokens":  maxTokens,
	})
	if err != nil {
		return "", err
	}

	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		result, retryable, err := c.doTranslate(ctx, body)
		if err == nil {
			return result, nil
		}
		lastErr = err
		if !retryable || attempt == maxAttempts {
			break
		}

		backoff := time.Duration(attempt) * time.Second
		backoff += time.Duration(rand.Intn(300)) * time.Millisecond // jitter
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(backoff):
		}
	}
	return "", lastErr
}

// TranslateBatch sends every targeted line of a song in one request, letting
// the model use the whole song as context instead of guessing at each line in
// isolation — see llmprompt.BuildBatch. It asks once; the caller decides about
// retries and other models.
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
		return nil, llmerr.WrapRetryable(llmerr.BadResponse, fmt.Errorf("openaicompat: %w", err))
	}
	return out, nil
}

// Complete sends one prompt about a whole song and returns the answer's text.
// It asks once.
func (c *Client) Complete(ctx context.Context, prompt string) (string, error) {
	// No max_tokens: servers reject a value above the model's own limit, and a
	// smaller one cuts long songs off (reasoning counts against it).
	body, err := json.Marshal(map[string]any{
		"model": c.model,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
		"temperature": 0.3,
	})
	if err != nil {
		return "", err
	}

	content, finishReason, _, err := c.doRequest(ctx, c.httpBatch, body)
	if err != nil {
		return "", err
	}
	if finishReason == "length" {
		// Asking again would be cut off at the same place.
		return "", llmerr.Wrap(llmerr.BadResponse, fmt.Errorf("openaicompat: answer cut off at the output token limit"))
	}
	return stripThinking(content), nil
}

func (c *Client) doTranslate(ctx context.Context, body []byte) (result string, retryable bool, err error) {
	content, finishReason, retryable, err := c.doRequest(ctx, c.http, body)
	if err != nil {
		return "", retryable, err
	}

	translated := stripThinking(content)
	translated = strings.Trim(translated, "\"“”")
	if translated == "" {
		// Most likely maxTokens was exhausted by hidden reasoning before
		// any answer was written (see maxTokens' doc comment) — retrying
		// gives the model (temperature > 0, so not fully deterministic)
		// another shot at a shorter chain-of-thought.
		return "", true, fmt.Errorf("openaicompat: empty answer (finishReason=%s), likely truncated by max_tokens before the model finished reasoning", finishReason)
	}
	return translated, false, nil
}

// doRequest posts body to the chat completions endpoint and returns the first
// choice's raw message content and finish reason.
func (c *Client) doRequest(ctx context.Context, httpClient *http.Client, body []byte) (content, finishReason string, retryable bool, err error) {
	respBody, retryable, err := c.post(ctx, httpClient, body)
	if err != nil {
		return "", "", retryable, err
	}
	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return "", "", false, llmerr.Wrap(llmerr.BadResponse, fmt.Errorf("openaicompat: decode response: %w", err))
	}
	if len(parsed.Choices) == 0 {
		return "", "", false, llmerr.Wrap(llmerr.BadResponse, fmt.Errorf("openaicompat: no choices returned"))
	}
	return parsed.Choices[0].Message.Content, parsed.Choices[0].FinishReason, false, nil
}

// post sends body and returns the body of a successful answer. Some models only
// accept their own temperature; for those it asks again without one, and leaves
// it out from then on.
func (c *Client) post(ctx context.Context, httpClient *http.Client, body []byte) (respBody []byte, retryable bool, err error) {
	if c.noTemperature.Load() {
		if without, ok := withoutTemperature(body); ok {
			body = without
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	resp, err := httpClient.Do(req)
	if !quota.Refused(err) {
		aiusage.Sent(ctx)
	}
	if err != nil {
		err, retryable = llmerr.FromTransport(fmt.Errorf("openaicompat: request failed: %w", err))
		return nil, retryable, err
	}
	defer resp.Body.Close()

	respBody, _ = io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusBadRequest && bytes.Contains(respBody, []byte("temperature")) {
			if without, ok := withoutTemperature(body); ok {
				respBody, retryable, err = c.post(ctx, httpClient, without)
				// Refused without it as well: temperature was not the problem.
				if llmerr.CodeOf(err) != llmerr.Rejected {
					c.noTemperature.Store(true)
				}
				return respBody, retryable, err
			}
		}
		err, retryable = llmerr.FromStatus(resp.StatusCode, fmt.Errorf("openaicompat: status %d %s", resp.StatusCode, llmerr.ErrorLabel(respBody)))
		return nil, retryable, err
	}
	reportUsage(ctx, resp.Header, respBody)
	return respBody, false, nil
}

// reportUsage reads the token counts, and the cost where a gateway gives one
// (OmniRoute in a header, OpenRouter in the usage).
func reportUsage(ctx context.Context, header http.Header, body []byte) {
	var parsed struct {
		Usage struct {
			PromptTokens     int64   `json:"prompt_tokens"`
			CompletionTokens int64   `json:"completion_tokens"`
			Cost             float64 `json:"cost"`
		} `json:"usage"`
	}
	// An unreadable usage counts as not reported.
	_ = json.Unmarshal(body, &parsed)
	cost := parsed.Usage.Cost
	if v, err := strconv.ParseFloat(header.Get("X-Omniroute-Response-Cost"), 64); err == nil && v > 0 {
		cost = v
	}
	aiusage.Received(ctx, parsed.Usage.PromptTokens, parsed.Usage.CompletionTokens, cost)
}

// withoutTemperature reports false when body has no temperature to remove.
func withoutTemperature(body []byte) ([]byte, bool) {
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, false
	}
	if _, ok := payload["temperature"]; !ok {
		return nil, false
	}
	delete(payload, "temperature")
	without, err := json.Marshal(payload)
	return without, err == nil
}

// stripThinking removes a leading <think>...</think> block from a reasoning
// model's answer. The LM Studio setup this was built against returns
// reasoning separately (message.reasoning_content, ignored above since it's
// never the translated line), but some other OpenAI-compatible backends or
// chat templates inline it into message.content instead — this is a
// defensive no-op against the former and a real fix against the latter.
func stripThinking(s string) string {
	for {
		start := strings.Index(s, "<think>")
		if start < 0 {
			break
		}
		rest := s[start+len("<think>"):]
		end := strings.Index(rest, "</think>")
		if end < 0 {
			// Unterminated block (truncated mid-thought) — drop everything
			// from the tag onward, there's no answer left to salvage.
			s = s[:start]
			break
		}
		s = s[:start] + rest[end+len("</think>"):]
	}
	return strings.TrimSpace(s)
}
