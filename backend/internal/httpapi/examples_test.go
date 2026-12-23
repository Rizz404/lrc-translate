package httpapi

import (
	"context"
	"errors"
	"testing"

	appdb "lrc-translate/backend/internal/db"
	"lrc-translate/backend/internal/llmprompt"
)

type fakeFinder struct {
	found []llmprompt.Example
	err   error
	pair  string
}

func (f *fakeFinder) Examples(_ context.Context, source, target string, _ []string) ([]llmprompt.Example, error) {
	f.pair = source + ">" + target
	return f.found, f.err
}

func (f *fakeFinder) Model() string { return "embed" }

func TestTranslateUsesExamplesAndWorksWithoutThem(t *testing.T) {
	for name, finder := range map[string]*fakeFinder{
		"found":   {found: []llmprompt.Example{{Original: "o", Translation: "t"}}},
		"nothing": {},
		"failing": {err: errors.New("embeddings are down")},
	} {
		t.Run(name, func(t *testing.T) {
			ai := &fakeAI{}
			s := openTestServer(t, t.TempDir(), []Provider{{"a", "m", ai}})
			s.Examples = finder
			s.db.Create(&appdb.Track{ID: "t1", Language: "ja", Lines: []appdb.Line{{Original: "x"}}})

			run := translate(t, NewRouter(s, "", ""), `{"target_lang":"id"}`)
			if len(run.Lines) != 1 || run.Lines[0].Translation != "AI x" || len(run.Failed) != 0 {
				t.Errorf("unexpected run: %+v", run)
			}
			if finder.pair != "ja>id" || len(ai.hints.Examples) != len(finder.found) {
				t.Errorf("pair=%q examples=%v", finder.pair, ai.hints.Examples)
			}
		})
	}
}
