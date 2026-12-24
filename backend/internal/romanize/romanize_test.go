package romanize

import (
	"strings"
	"testing"
)

func TestToRomaji_Basic(t *testing.T) {
	r, err := New()
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	got := r.ToRomaji("食べる")
	want := "taberu"
	if got != want {
		t.Errorf("ToRomaji(食べる) = %q, want %q", got, want)
	}
}

func TestToRomaji_AlreadyLatinPassesThrough(t *testing.T) {
	r, err := New()
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	got := r.ToRomaji("hello")
	if got == "" {
		t.Errorf("ToRomaji(hello) returned empty string")
	}
}

// Regression test: a sokuon (っ) landing on a token boundary used to leave a
// garbled placeholder instead of doubling the next consonant (e.g. "知って"
// -> "shi<U+FFFD> te" instead of "shitte") because each token's reading was
// romanized in isolation. See the sokuonSuffix grouping in ToRomaji.
func TestToRomaji_SokuonAcrossTokenBoundary(t *testing.T) {
	r, err := New()
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	cases := map[string]string{
		"知ってる":   "shitteru",
		"劣ってるのは": "ototteru no wa",
		"解ってるよ":  "wakatteru yo",
	}
	for input, want := range cases {
		got := r.ToRomaji(input)
		if got != want {
			t.Errorf("ToRomaji(%q) = %q, want %q", input, got, want)
		}
		if strings.ContainsRune(got, '�') {
			t.Errorf("ToRomaji(%q) = %q contains a replacement character (U+FFFD)", input, got)
		}
	}
}

// The examples of docs/roadmap.md RM-35 and ADR-022.
func TestToRomaji_Spelling(t *testing.T) {
	r, err := New()
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	cases := map[string]string{
		"さぁ": "saa", "あぁ": "aa",
		"こんな": "konna", "こんにちは": "konnichiwa",
		"ニュース": "nyuusu", "コーヒー": "koohii",
		"八方塞がり": "happoufusagari",
		"小遣い":   "kozukai", "行き詰まり": "ikizumari",
		"私は": "watashi wa", "本当は": "hontouwa",
		"東京へ": "toukyou e", "愛を": "ai o",
		"あっ":    "a",
		"居なければ": "inakereba", "見ていた": "miteita", "許されなくて": "yurusarenakute",
		// the conditional ば ends the word, also before a dependent verb
		"拗らせてしまえばしまうほど": "nejiraseteshimaeba shimau hodo",
		"行かなければならない":    "ikanakereba naranai",
		"見ればみるほど":       "mireba miru hodo",
		"さぁ 出発だ":        "saa shuppatsu da",
		// small vowels, ん before a vowel or y, and っ before ch
		"ファンタジー": "fantajii", "パーティー": "paatii", "ウィンドウ": "windou", "ヴァイオリン": "vaiorin",
		"今夜": "kon'ya", "恋愛": "ren'ai", "まっちゃ": "matcha",
		"きっと": "kitto", "泣かないで": "nakanaide",
		// Latin text stays as written
		"oh, don't stop": "oh, don't stop",
		"愛してる baby":      "aishiteru baby",
		"あっ 君":           "a kimi",
	}
	for input, want := range cases {
		if got := r.ToRomaji(input); got != want {
			t.Errorf("ToRomaji(%q) = %q, want %q", input, got, want)
		}
	}
}
