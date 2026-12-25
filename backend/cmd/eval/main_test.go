package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"lrc-translate/backend/internal/config"
	"lrc-translate/backend/internal/evalset"
	"lrc-translate/backend/internal/llmprompt"
)

func TestSongsAreComplete(t *testing.T) {
	songs, err := evalset.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(songs) < 3 {
		t.Fatalf("got %d songs", len(songs))
	}
	ids := map[string]bool{}
	for _, s := range songs {
		if s.ID == "" || ids[s.ID] || s.Source == "" || s.Target == "" || s.Source == s.Target || len(s.Lines) == 0 {
			t.Errorf("incomplete or repeated song %q", s.ID)
		}
		ids[s.ID] = true
		if s.ReferenceStatus != "draft" && s.ReferenceStatus != "approved" {
			t.Errorf("%s: reference_status %q", s.ID, s.ReferenceStatus)
		}
		for i, l := range s.Lines {
			if l.Text == "" || l.Reference == "" {
				t.Errorf("%s: line %d is incomplete", s.ID, i+1)
			}
		}
	}
}

func TestChrF(t *testing.T) {
	same := []string{"Aku menunggumu", "Hei"}
	if got := chrF(same, same); got != 100 {
		t.Errorf("identical = %v", got)
	}
	if got := chrF([]string{"zzzz"}, []string{"aaaa"}); got != 0 {
		t.Errorf("nothing in common = %v", got)
	}
	near := chrF([]string{"aku menunggumu di sini"}, []string{"aku menunggumu di situ"})
	far := chrF([]string{"dia pergi"}, []string{"aku menunggumu di situ"})
	if near <= far || near >= 100 {
		t.Errorf("near = %v, far = %v", near, far)
	}
}

// fakeServer translates every line as its number, and judges every line 4. The
// model "down" always fails.
func fakeServer(t *testing.T) []config.AIProvider {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Model    string
			Messages []struct{ Content string }
		}
		json.NewDecoder(r.Body).Decode(&req)
		if req.Model == "down" {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		prompt := req.Messages[0].Content
		n := strings.Count(prompt, "| reference:")
		var answer []any
		if strings.HasPrefix(prompt, "You REVIEW") {
			// Marks the second line, one of the mistakes in ja-station, and the first.
			answer = []any{map[string]any{"line": 1, "reason": "x"}, map[string]any{"line": 2, "reason": "y"}}
		} else if n > 0 {
			for range n {
				answer = append(answer, 4)
			}
		} else {
			_, lines, _ := strings.Cut(prompt, "Lines:\n")
			for range strings.Count(lines, "\n") {
				answer = append(answer, "terjemahan")
			}
		}
		content, _ := json.Marshal(answer)
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{
			"message": map[string]string{"content": string(content)}, "finish_reason": "stop"}}})
	}))
	t.Cleanup(srv.Close)
	return []config.AIProvider{{Name: "fake", URL: srv.URL, Models: []string{"good"}}}
}

func TestRunComparesModelsAndEarlierRuns(t *testing.T) {
	providers := fakeServer(t)
	dir := t.TempDir()
	first := filepath.Join(dir, "first.json")
	var out strings.Builder
	o := options{models: "good,down", judge: "judge", songs: "ja-station", out: first, timeout: time.Minute}
	if err := run(context.Background(), o, providers, &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"A: model good", "B: model down", "4.0", "unavailable", "0 of 1 songs failed", "1 of 1 songs failed"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("report is missing %q:\n%s", want, out.String())
		}
	}

	out.Reset()
	o = options{compare: first, songs: "ja-station", out: filepath.Join(dir, "second.json"), timeout: time.Minute}
	if err := run(context.Background(), o, providers, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "C: model good") || !strings.Contains(out.String(), "(+0.0)") {
		t.Errorf("no comparison with the earlier run:\n%s", out.String())
	}
}

func TestReportWarnsAboutDraftReferences(t *testing.T) {
	for status, warned := range map[string]bool{"draft": true, "approved": false} {
		var out strings.Builder
		printReport(&out, []Run{{Model: "m", Songs: []Result{{Song: "s", ReferenceStatus: status}}}})
		if got := strings.Contains(out.String(), "drafts"); got != warned {
			t.Errorf("%s: warned=%v:\n%s", status, got, out.String())
		}
	}
}

func TestRunRejectsAnUnknownSong(t *testing.T) {
	if err := run(context.Background(), options{songs: "nope"}, fakeServer(t), io.Discard); err == nil {
		t.Error("no error")
	}
}

func TestRunMeasuresTheReviewer(t *testing.T) {
	var out strings.Builder
	o := options{review: "good", songs: "ja-station", timeout: time.Minute}
	if err := run(context.Background(), o, fakeServer(t), &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"1 of 4", "1 of 7"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("report is missing %q:\n%s", want, out.String())
		}
	}
}

type oneExample struct{}

func (oneExample) Examples(context.Context, string, string, []string) ([]llmprompt.Example, error) {
	return []llmprompt.Example{{Original: "o", Translation: "t"}}, nil
}

func TestRunComparesWithAndWithoutRetrieval(t *testing.T) {
	providers := fakeServer(t)
	without := filepath.Join(t.TempDir(), "without.json")
	o := options{songs: "ja-station", out: without, timeout: time.Minute}
	if err := run(context.Background(), o, providers, io.Discard); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	o = options{songs: "ja-station", compare: without, out: without + ".2", timeout: time.Minute, examples: oneExample{}, embedModel: "embed-1"}
	if err := run(context.Background(), o, providers, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "retrieval embed-1 (1 examples sent)") {
		t.Errorf("unexpected report:\n%s", out.String())
	}
}
