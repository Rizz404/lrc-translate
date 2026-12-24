package openaicompat

import (
	"context"
	"encoding/json"
	"fmt"

	"lrc-translate/backend/internal/llmerr"
	"lrc-translate/backend/internal/revise"
)

// maxTurnTokens stops one turn of a tool conversation from running away.
const maxTurnTokens = 8192

// Chat sends a conversation with tools the model may call. It asks once.
func (c *Client) Chat(ctx context.Context, messages []json.RawMessage, tools []revise.Tool) (revise.Reply, error) {
	list := make([]map[string]any, len(tools))
	for i, t := range tools {
		list[i] = map[string]any{"type": "function", "function": map[string]any{
			"name": t.Name, "description": t.Description, "parameters": t.Parameters,
		}}
	}
	body, err := json.Marshal(map[string]any{
		"model": c.model, "messages": messages, "tools": list, "max_tokens": maxTurnTokens,
	})
	if err != nil {
		return revise.Reply{}, err
	}
	respBody, _, err := c.post(ctx, c.httpBatch, body)
	if err != nil {
		return revise.Reply{}, err
	}

	var parsed struct {
		Choices []struct {
			Message      json.RawMessage `json:"message"`
			FinishReason string          `json:"finish_reason"`
		} `json:"choices"`
		Usage struct {
			TotalTokens int `json:"total_tokens"`
		} `json:"usage"`
	}
	var message struct {
		ToolCalls []struct {
			ID       string `json:"id"`
			Function struct {
				Name      string `json:"name"`
				Arguments string `json:"arguments"`
			} `json:"function"`
		} `json:"tool_calls"`
	}
	if err := json.Unmarshal(respBody, &parsed); err != nil || len(parsed.Choices) == 0 {
		return revise.Reply{}, llmerr.Wrap(llmerr.BadResponse, fmt.Errorf("openaicompat: unreadable chat answer"))
	}
	if parsed.Choices[0].FinishReason == "length" {
		return revise.Reply{}, llmerr.Wrap(llmerr.BadResponse, fmt.Errorf("openaicompat: answer cut off at the output token limit"))
	}
	if err := json.Unmarshal(parsed.Choices[0].Message, &message); err != nil {
		return revise.Reply{}, llmerr.Wrap(llmerr.BadResponse, fmt.Errorf("openaicompat: decode message: %w", err))
	}

	reply := revise.Reply{Message: parsed.Choices[0].Message, Tokens: parsed.Usage.TotalTokens}
	for _, call := range message.ToolCalls {
		reply.ToolCalls = append(reply.ToolCalls, revise.ToolCall{ID: call.ID, Name: call.Function.Name, Arguments: call.Function.Arguments})
	}
	return reply, nil
}
