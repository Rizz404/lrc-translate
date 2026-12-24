package openaicompat

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"lrc-translate/backend/internal/aiusage"
	"lrc-translate/backend/internal/llmerr"
	"lrc-translate/backend/internal/quota"
)

// embedBatch is how many inputs one request carries; some servers reject more.
const embedBatch = 96

// Embed returns one vector per input, in order, from the model of the client.
func (c *Client) Embed(ctx context.Context, inputs []string) ([][]float32, error) {
	out := make([][]float32, 0, len(inputs))
	for start := 0; start < len(inputs); start += embedBatch {
		batch := inputs[start:min(start+embedBatch, len(inputs))]
		vectors, err := c.embedOnce(ctx, batch)
		if err != nil {
			return nil, err
		}
		out = append(out, vectors...)
	}
	return out, nil
}

func (c *Client) embedOnce(ctx context.Context, inputs []string) ([][]float32, error) {
	body, err := json.Marshal(map[string]any{"model": c.model, "input": inputs, "encoding_format": "float"})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/embeddings", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	resp, err := c.http.Do(req)
	if !quota.Refused(err) {
		aiusage.Sent(ctx)
	}
	if err != nil {
		err, _ = llmerr.FromTransport(fmt.Errorf("openaicompat: embeddings request failed: %w", err))
		return nil, err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		// Only the error code: a server can echo the lyrics back.
		err, _ = llmerr.FromStatus(resp.StatusCode, fmt.Errorf("openaicompat: embeddings status %d %s", resp.StatusCode, llmerr.ErrorLabel(respBody)))
		return nil, err
	}

	reportUsage(ctx, resp.Header, respBody)
	var parsed struct {
		Data []struct {
			Index     int       `json:"index"`
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
	}
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return nil, llmerr.Wrap(llmerr.BadResponse, fmt.Errorf("openaicompat: decode embeddings: %w", err))
	}
	out := make([][]float32, len(inputs))
	for _, d := range parsed.Data {
		if d.Index >= 0 && d.Index < len(out) {
			out[d.Index] = d.Embedding
		}
	}
	for _, v := range out {
		if len(v) == 0 {
			return nil, llmerr.Wrap(llmerr.BadResponse, fmt.Errorf("openaicompat: an embedding is missing"))
		}
	}
	return out, nil
}
