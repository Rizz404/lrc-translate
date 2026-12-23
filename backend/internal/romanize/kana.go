package romanize

import (
	"strings"
	"unicode"
)

// moras maps katakana to Hepburn romaji (docs/decisions.md, ADR-022). Pairs
// with a small kana are looked up before single ones.
var moras = map[string]string{}

func init() {
	table := `
ア a イ i ウ u エ e オ o ァ a ィ i ゥ u ェ e ォ o
カ ka キ ki ク ku ケ ke コ ko ガ ga ギ gi グ gu ゲ ge ゴ go
サ sa シ shi ス su セ se ソ so ザ za ジ ji ズ zu ゼ ze ゾ zo
タ ta チ chi ツ tsu テ te ト to ダ da ヂ ji ヅ zu デ de ド do
ナ na ニ ni ヌ nu ネ ne ノ no
ハ ha ヒ hi フ fu ヘ he ホ ho バ ba ビ bi ブ bu ベ be ボ bo パ pa ピ pi プ pu ペ pe ポ po
マ ma ミ mi ム mu メ me モ mo
ヤ ya ユ yu ヨ yo ャ ya ュ yu ョ yo
ラ ra リ ri ル ru レ re ロ ro
ワ wa ヮ wa ヰ i ヱ e ヲ o ヴ vu ヵ ka ヶ ke
ファ fa フィ fi フェ fe フォ fo フュ fyu
ティ ti ディ di トゥ tu ドゥ du テュ tyu デュ dyu
ウィ wi ウェ we ウォ wo イェ ye
ヴァ va ヴィ vi ヴェ ve ヴォ vo ヴュ vyu
シェ she ジェ je チェ che
ツァ tsa ツィ tsi ツェ tse ツォ tso
クァ kwa クィ kwi クェ kwe クォ kwo グァ gwa`
	fields := strings.Fields(table)
	for i := 0; i < len(fields); i += 2 {
		moras[fields[i]] = fields[i+1]
	}
	// キャ kya, シャ sha, チュ chu, ジョ jo
	for _, k := range strings.Split("キギシジチヂニヒビピミリ", "") {
		stem := strings.TrimSuffix(moras[k], "i")
		if stem != "sh" && stem != "ch" && stem != "j" {
			stem += "y"
		}
		for small, vowel := range map[string]string{"ャ": "a", "ュ": "u", "ョ": "o"} {
			moras[k+small] = stem + vowel
		}
	}
}

func toKatakana(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'ぁ' && r <= 'ゖ' {
			return r + 'ァ' - 'ぁ'
		}
		return r
	}, s)
}

// HasJapanese reports whether s still holds kana or kanji.
func HasJapanese(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool {
		return r == 'ー' || unicode.In(r, unicode.Hiragana, unicode.Katakana, unicode.Han)
	})
}

// kanaToRomaji converts one word. Anything that is not kana stays as it is.
func kanaToRomaji(word string) string {
	runes := []rune(toKatakana(word))
	var out strings.Builder
	var sokuon, syllabicN bool
	var vowel byte // of the last kana written, repeated by ー
	for i := 0; i < len(runes); i++ {
		switch runes[i] {
		case 'ッ':
			sokuon = true
			continue
		case 'ン':
			if syllabicN {
				out.WriteByte('n')
			}
			syllabicN, sokuon, vowel = true, false, 0
			continue
		case 'ー':
			if vowel != 0 {
				out.WriteByte(vowel)
			}
			continue
		}

		var romaji string
		if i+1 < len(runes) {
			if pair, ok := moras[string(runes[i:i+2])]; ok {
				romaji, i = pair, i+1
			}
		}
		if romaji == "" {
			romaji = moras[string(runes[i])]
		}

		if syllabicN {
			out.WriteByte('n')
			if romaji != "" && strings.IndexByte("aiueoy", romaji[0]) >= 0 {
				out.WriteByte('\'')
			}
			syllabicN = false
		}
		if romaji == "" {
			out.WriteRune(runes[i])
			sokuon, vowel = false, 0
			continue
		}
		// A っ with no consonant to double is dropped.
		if sokuon && strings.IndexByte("aiueo", romaji[0]) < 0 {
			if strings.HasPrefix(romaji, "ch") {
				out.WriteByte('t')
			} else {
				out.WriteByte(romaji[0])
			}
		}
		sokuon, vowel = false, romaji[len(romaji)-1]
		out.WriteString(romaji)
	}
	if syllabicN {
		out.WriteByte('n')
	}
	return out.String()
}
