package httpapi

import (
	"strings"
	"testing"

	"lrc-translate/backend/internal/lrc"
)

func TestOnlyJapaneseLyricsAreDetectedAsJapanese(t *testing.T) {
	for name, tt := range map[string]struct {
		lines string
		want  string
	}{
		"japanese":                      {"君の名前を呼んだ\n空は青い", "ja"},
		"lines of kanji alone":          {"東京\n運命\n君に会いたい\n永遠", "ja"},
		"katakana":                      {"サヨナラ", "ja"},
		"half-width katakana":           {"ｻﾖﾅﾗ", "ja"},
		"some japanese in english":      {"hold me tonight\nありがとう\nnever let go", "ja"},
		"chinese":                       {"我爱你\n月亮代表我的心", ""},
		"chinese with a dot and a dash": {"作词：周杰伦・方文山\nー\n我爱你", ""},
		"chinese with one decorative の": {"我の心里只有你没有他\n月亮代表我的心情\n天空是蓝色的\n你问我爱你有多深", ""},
		"english":                       {"hold me tonight", ""},
		"nothing":                       {"", ""},
	} {
		var lines []lrc.Line
		for _, text := range strings.Split(tt.lines, "\n") {
			lines = append(lines, lrc.Line{Text: text})
		}
		if got := detectLanguage(lines); got != tt.want {
			t.Errorf("%s: %q, want %q", name, got, tt.want)
		}
	}
}

func TestImportedChineseLyricsAreNotOfferedRomanization(t *testing.T) {
	_, h := newTestServer(t, nil)
	track := call[TrackDTO](t, h, "POST", "/api/tracks/import-lrc", `{"lrc":"[00:01.00]我爱你\n[00:05.00]月亮代表我的心"}`, 201)
	if track.Language != "" {
		t.Errorf("language = %q", track.Language)
	}
	call[map[string]string](t, h, "POST", "/api/tracks/"+track.ID+"/romanize/ai", "", 400)
}
