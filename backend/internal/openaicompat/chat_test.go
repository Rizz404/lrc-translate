package openaicompat

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"lrc-translate/backend/internal/revise"
)

func TestChatSendsToolsAndReadsCalls(t *testing.T) {
	var sent string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		sent = string(b)
		w.Write([]byte(`{"choices":[{"message":{"role":"assistant","extra":1,"tool_calls":[{"id":"c1","type":"function","function":{"name":"read_lines","arguments":"{}"}}]},"finish_reason":"tool_calls"}],"usage":{"total_tokens":12}}`))
	}))
	defer srv.Close()

	got, err := New(srv.URL, "", "m").Chat(context.Background(),
		[]json.RawMessage{json.RawMessage(`{"role":"user","content":"hi"}`)},
		[]revise.Tool{{Name: "read_lines", Parameters: map[string]any{"type": "object"}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.ToolCalls) != 1 || got.ToolCalls[0] != (revise.ToolCall{ID: "c1", Name: "read_lines", Arguments: "{}"}) || got.Tokens != 12 {
		t.Errorf("got %+v", got)
	}
	// The message is kept whole for the next turn.
	if !strings.Contains(string(got.Message), `"extra":1`) {
		t.Errorf("message = %s", got.Message)
	}
	for _, want := range []string{`"tools":[{`, `"name":"read_lines"`, `"max_tokens":8192`} {
		if !strings.Contains(sent, want) {
			t.Errorf("request is missing %s: %s", want, sent)
		}
	}
}
