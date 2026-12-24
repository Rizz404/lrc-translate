package retrieval

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	appdb "lrc-translate/backend/internal/db"
	"lrc-translate/backend/internal/evalset"
)

// words embeds a text as which of a few words it holds.
type words struct {
	calls  int
	inputs []string
	err    error
}

func (w *words) Embed(_ context.Context, inputs []string) ([][]float32, error) {
	w.calls++
	w.inputs = inputs
	if w.err != nil {
		return nil, w.err
	}
	out := make([][]float32, len(inputs))
	for i, in := range inputs {
		for _, word := range []string{"rain", "sea", "night", "bus"} {
			v := float32(0)
			if strings.Contains(in, word) {
				v = 1
			}
			out[i] = append(out[i], v)
		}
	}
	return out, nil
}

func corrections(t *testing.T, rows ...appdb.ApprovedCorrection) (*Retriever, *words) {
	t.Helper()
	logs, err := appdb.OpenTranslationLogs(filepath.Join(t.TempDir(), "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := logs.DB()
	t.Cleanup(func() { sqlDB.Close() })
	for i := range rows {
		rows[i].LineID = uint(i + 1)
		if err := logs.Create(&rows[i]).Error; err != nil {
			t.Fatal(err)
		}
	}
	w := &words{}
	return New(logs, w, "model-1"), w
}

func pair(original, translation string) appdb.ApprovedCorrection {
	return appdb.ApprovedCorrection{SourceLang: "en", TargetLang: "id", Original: original, Translation: translation}
}

func examples(t *testing.T, r *Retriever, source, target string, lines ...string) []string {
	t.Helper()
	got, err := r.Examples(context.Background(), source, target, lines)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range got {
		out = append(out, e.Translation)
	}
	return out
}

func TestExamplesAreSimilarLinesOfTheSamePair(t *testing.T) {
	other := pair("rain again", "other pair")
	other.TargetLang = "ja"
	r, w := corrections(t, pair("the rain", "hujan"), pair("the sea at night", "laut malam"), pair("a bus", "bis"), other)

	if got := examples(t, r, "en", "id", "rain on me", "night sea"); !slices.Equal(got, []string{"laut malam", "hujan"}) && !slices.Equal(got, []string{"hujan", "laut malam"}) {
		t.Errorf("got %v", got)
	}
	// The three of this pair were embedded along with the lines, once.
	if w.calls != 1 || len(w.inputs) != 5 {
		t.Errorf("calls=%d inputs=%v", w.calls, w.inputs)
	}
	examples(t, r, "en", "id", "rain")
	if len(w.inputs) != 1 {
		t.Errorf("vectors were not stored: %v", w.inputs)
	}
	// A new model embeds them again instead of comparing across models.
	r.model = "model-2"
	examples(t, r, "en", "id", "rain")
	if len(w.inputs) != 4 {
		t.Errorf("inputs after a model change = %v", w.inputs)
	}
}

func TestExamplesNeedNoRequestWithoutCorrections(t *testing.T) {
	r, w := corrections(t, pair("the rain", "hujan"))
	if got := examples(t, r, "ja", "id", "rain"); got != nil || w.calls != 0 {
		t.Errorf("got %v after %d calls", got, w.calls)
	}
}

func TestExamplesNeverComeFromTheEvaluationSongs(t *testing.T) {
	songs, err := evalset.Load()
	if err != nil {
		t.Fatal(err)
	}
	r, w := corrections(t, pair(songs[0].Lines[0].Text, "copied"))
	if got := examples(t, r, "en", "id", songs[0].Lines[0].Text); got != nil || w.calls != 0 {
		t.Errorf("got %v", got)
	}
}

func TestExamplesReportAFailure(t *testing.T) {
	r, w := corrections(t, pair("the rain", "hujan"))
	w.err = errors.New("down")
	if _, err := r.Examples(context.Background(), "en", "id", []string{"rain"}); err == nil {
		t.Error("no error")
	}
}
