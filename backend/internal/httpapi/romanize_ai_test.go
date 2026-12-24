package httpapi

import (
	"net/http"
	"strings"
	"testing"

	appdb "lrc-translate/backend/internal/db"
)

func romanizeAI(t *testing.T, h http.Handler) TranslateRunDTO {
	t.Helper()
	started := call[TranslateRunDTO](t, h, "POST", "/api/tracks/t1/romanize/ai", "", 202)
	for range 1000 {
		run := call[TranslateRunDTO](t, h, "GET", "/api/tracks/t1/romanize/ai", "", 200)
		if run.ID == started.ID && run.Status == "finished" {
			return run
		}
		sleep()
	}
	t.Fatal("the romanization did not finish")
	return TranslateRunDTO{}
}

func romajiLines() []appdb.Line {
	return []appdb.Line{
		{LineIndex: 0, Original: "運命", Romanized: "unmei", RomanizedSource: "internal"},
		{LineIndex: 1, Original: "空", Romanized: "my sora", RomanizedSource: "manual"},
		{LineIndex: 2, Original: ""},
		{LineIndex: 3, Original: "海", Romanized: "their umi", RomanizedSource: "scrape"},
		{LineIndex: 4, Original: "星"},
	}
}

func storedRomaji(t *testing.T, h http.Handler) string {
	t.Helper()
	var out []string
	for _, l := range call[TrackDTO](t, h, "GET", "/api/tracks/t1", "", 200).Lines {
		out = append(out, l.Romanized+"/"+l.RomanizedSource)
	}
	return strings.Join(out, ", ")
}

func TestAIRomanizeKeepsScrapedAndManualRomaji(t *testing.T) {
	ai := &fakeAI{answer: "```json\n[\"sadame\",\"sora\",\"umi\",\"hoshi\"]\n```"}
	gdb, h := newTestServer(t, []Provider{{"a", "m", ai}}, romajiLines()...)
	gdb.Model(&appdb.Track{ID: "t1"}).Update("language", "ja")

	run := romanizeAI(t, h)
	if len(run.Lines) != 2 || len(run.Failed) != 0 || run.SkippedManual != 2 {
		t.Fatalf("unexpected run: %+v", run)
	}
	if got, want := storedRomaji(t, h), "sadame/ai, my sora/manual, /, their umi/scrape, hoshi/ai"; got != want {
		t.Errorf("stored %q, want %q", got, want)
	}
	// The whole song went in one request, protected lines included.
	if ai.calls != 1 || !strings.Contains(ai.prompt, "1. 運命\n2. 空\n3. 海\n4. 星\n") || !strings.Contains(ai.prompt, `Title: "Song"`) {
		t.Errorf("calls=%d prompt:\n%s", ai.calls, ai.prompt)
	}
}

func TestAIRomanizeFailureChangesNothing(t *testing.T) {
	for name, answer := range map[string]string{
		"too few lines":  `["a","b"]`,
		"still Japanese": `["運命","sora","umi","hoshi"]`,
		"an empty line":  `["sadame","sora","umi"," "]`,
	} {
		t.Run(name, func(t *testing.T) {
			defer fastRetries()()
			gdb, h := newTestServer(t, []Provider{{"a", "m", &fakeAI{answer: answer}}}, romajiLines()...)
			gdb.Model(&appdb.Track{ID: "t1"}).Update("language", "ja")
			before := storedRomaji(t, h)

			run := romanizeAI(t, h)
			if len(run.Lines) != 0 || len(run.Failed) != 2 || run.Failed[0].Error != "bad_response" {
				t.Errorf("unexpected run: %+v", run)
			}
			if after := storedRomaji(t, h); after != before {
				t.Errorf("romaji changed: %q, was %q", after, before)
			}
		})
	}
}

func TestAIRomanizeKeepsAnEditMadeMeanwhile(t *testing.T) {
	ai := &fakeAI{answer: `["sadame","sora","umi","hoshi"]`}
	gdb, h := newTestServer(t, []Provider{{"a", "m", ai}}, romajiLines()...)
	gdb.Model(&appdb.Track{ID: "t1"}).Update("language", "ja")
	ai.hook = func() {
		gdb.Model(&appdb.Line{}).Where("original = ?", "星").
			Updates(map[string]any{"romanized": "mine", "romanized_source": "manual"})
	}

	if run := romanizeAI(t, h); len(run.Lines) != 1 || run.SkippedChanged != 1 {
		t.Errorf("unexpected run: %+v", run)
	}
	if got := storedRomaji(t, h); !strings.HasSuffix(got, "mine/manual") {
		t.Errorf("the edit was overwritten: %q", got)
	}
}

func TestAIRomanizeOnlyForJapanese(t *testing.T) {
	ai := &fakeAI{}
	_, h := newTestServer(t, []Provider{{"a", "m", ai}}, appdb.Line{Original: "hello"})
	call[map[string]string](t, h, "POST", "/api/tracks/t1/romanize/ai", "", 400)
	if ai.calls != 0 {
		t.Error("the model was asked")
	}
}

func TestAIRomanizeSpellsTheObjectParticleAsSung(t *testing.T) {
	ai := &fakeAI{answer: `["hon wo yomu wo","wo oh"]`}
	gdb, h := newTestServer(t, []Provider{{"a", "m", ai}},
		appdb.Line{LineIndex: 0, Original: "本を読むを"}, appdb.Line{LineIndex: 1, Original: "wo oh"})
	gdb.Model(&appdb.Track{ID: "t1"}).Update("language", "ja")

	romanizeAI(t, h)
	if got, want := storedRomaji(t, h), "hon o yomu o/ai, wo oh/ai"; got != want {
		t.Errorf("stored %q, want %q", got, want)
	}
}
