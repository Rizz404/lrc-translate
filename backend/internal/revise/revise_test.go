package revise

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"testing"

	"lrc-translate/backend/internal/llmerr"
)

// script answers each turn with the next reply, repeating the last one.
type script struct {
	replies  []Reply
	turns    int
	messages []json.RawMessage
}

func (s *script) Chat(_ context.Context, messages []json.RawMessage, _ []Tool) (Reply, error) {
	s.messages = messages
	r := s.replies[min(s.turns, len(s.replies)-1)]
	s.turns++
	return r, nil
}

func calls(list ...ToolCall) Reply {
	return Reply{Message: json.RawMessage(`{"role":"assistant"}`), ToolCalls: list, Tokens: 10}
}

func propose(line int, translation string) ToolCall {
	args, _ := json.Marshal(map[string]any{"line": line, "translation": translation, "reason": "why"})
	return ToolCall{ID: strconv.Itoa(line), Name: "propose_change", Arguments: string(args)}
}

var song = Request{Instruction: "more poetic", Lines: []Line{
	{ID: 11, Number: 1, Original: "rain", Translation: "hujan"},
	{ID: 12, Number: 2, Original: "sea", Translation: "laut"},
	{ID: 13, Number: 3, Original: "untranslated"},
}}

func TestRunCollectsValidProposalsOnly(t *testing.T) {
	model := &script{replies: []Reply{
		calls(ToolCall{ID: "r", Name: "read_lines"}, ToolCall{ID: "s", Name: "search_lines", Arguments: `{"text":"HUJAN"}`}),
		calls(
			propose(2, "samudra"), propose(1, "first"), propose(1, "  rintik\nhujan "),
			propose(9, "no such line"), propose(3, "not translated"), propose(2, ""),
			ToolCall{ID: "x", Name: "save_line"}, ToolCall{ID: "y", Name: "propose_change", Arguments: "{"},
		),
		{Message: json.RawMessage(`{"role":"assistant","content":"done"}`)},
	}}

	got, err := Run(context.Background(), model, song)
	if err != nil || got.Cut || len(got.Proposals) != 2 {
		t.Fatalf("got %+v, %v", got, err)
	}
	if p := got.Proposals[0]; p.LineID != 11 || p.Translation != "rintik hujan" {
		t.Errorf("first = %+v", p)
	}
	if got.Proposals[1].Translation != "samudra" {
		t.Errorf("second = %+v", got.Proposals[1])
	}
	var said strings.Builder
	for _, m := range model.messages {
		said.Write(m)
	}
	for _, want := range []string{`\"original\":\"sea\"`, "no line with that number", "no translation to revise", "unknown tool", "not valid JSON"} {
		if !strings.Contains(said.String(), want) {
			t.Errorf("the model was not told %q", want)
		}
	}
}

// Some models escape the quotes in their arguments twice.
func TestRunRemovesEscapedQuotes(t *testing.T) {
	model := &script{replies: []Reply{{ToolCalls: []ToolCall{
		{Name: "propose_change", Arguments: `{"line":1,"translation":"kata \\\"ya\\\"","reason":"\\\"ya\\\" lebih santai"}`},
	}}, {}}}
	got, err := Run(context.Background(), model, song)
	if err != nil || len(got.Proposals) != 1 || got.Proposals[0].Translation != `kata "ya"` || got.Proposals[0].Reason != `"ya" lebih santai` {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestRunProposingTheCurrentTextWithdraws(t *testing.T) {
	model := &script{replies: []Reply{calls(propose(1, "other")), calls(propose(1, "hujan")), {}}}
	got, err := Run(context.Background(), model, song)
	if err != nil || len(got.Proposals) != 0 {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestRunRejectsAModelThatUsesNoTool(t *testing.T) {
	_, err := Run(context.Background(), &script{replies: []Reply{{}}}, song)
	if llmerr.CodeOf(err) != llmerr.BadResponse {
		t.Errorf("err = %v", err)
	}
}

func TestRunStopsAtItsLimits(t *testing.T) {
	model := &script{replies: []Reply{calls(propose(1, "x"))}}
	got, err := Run(context.Background(), model, song)
	if err != nil || !got.Cut || model.turns != maxSteps || len(got.Proposals) != 1 {
		t.Errorf("steps: turns=%d %+v %v", model.turns, got, err)
	}

	big := calls(ToolCall{Name: "read_lines"})
	big.Tokens = maxTokens
	model = &script{replies: []Reply{big}}
	if got, err := Run(context.Background(), model, song); err != nil || !got.Cut || model.turns != 1 {
		t.Errorf("tokens: turns=%d %+v %v", model.turns, got, err)
	}
}

type failing struct{}

func (failing) Chat(context.Context, []json.RawMessage, []Tool) (Reply, error) {
	return Reply{}, errors.New("down")
}

func TestRunReturnsWhatWasProposedBeforeAFailure(t *testing.T) {
	model := &failsLater{script: script{replies: []Reply{{ToolCalls: []ToolCall{
		{Name: "propose_change", Arguments: `{"line":1,"translation":"baru","reason":"r"}`},
	}}}}}
	got, err := Run(context.Background(), model, song)
	if err == nil || !got.Cut || len(got.Proposals) != 1 || got.Proposals[0].Translation != "baru" {
		t.Errorf("got %+v, %v", got, err)
	}
}

// failsLater answers from its script once, then fails.
type failsLater struct {
	script
	asked bool
}

func (f *failsLater) Chat(ctx context.Context, messages []json.RawMessage, tools []Tool) (Reply, error) {
	if f.asked {
		return Reply{}, errors.New("gone")
	}
	f.asked = true
	return f.script.Chat(ctx, messages, tools)
}

func TestRunReportsAFailure(t *testing.T) {
	if _, err := Run(context.Background(), failing{}, song); err == nil {
		t.Error("no error")
	}
}
