// Package romanize converts Japanese text (kanji/kana) to romaji.
//
// Kagome tokenizes the text and reports each token's reading and pronunciation
// in katakana (its dictionary is embedded in the binary, no separate file to
// load), and kana.go spells that in Hepburn. See docs/decisions.md, ADR-003
// and ADR-022.
package romanize

import (
	"slices"
	"strings"

	"github.com/ikawaha/kagome-dict/ipa"
	"github.com/ikawaha/kagome/v2/tokenizer"
)

// Romanizer converts Japanese text to romaji. It holds the tokenizer's
// dictionary, so callers should build one Romanizer at startup and reuse it
// (see cmd/server/main.go) rather than constructing one per request.
type Romanizer struct {
	tok *tokenizer.Tokenizer
}

// New builds a Romanizer, loading the embedded IPA dictionary once.
func New() (*Romanizer, error) {
	tok, err := tokenizer.New(ipa.Dict(), tokenizer.OmitBosEos())
	if err != nil {
		return nil, err
	}
	return &Romanizer{tok: tok}, nil
}

// word is one romaji word: the readings of the tokens written together.
type word struct {
	reading string
	space   bool // whether a space goes before it
}

// ToRomaji spells text the way it is sung: particles as pronounced, verb
// endings joined to the verb, and Latin text left as written.
func (r *Romanizer) ToRomaji(text string) string {
	var words []word
	// verbal: the last word can take an ending. plain: it is not Japanese.
	// spaced: the lyric has a space here.
	var verbal, plain, spaced bool

	for _, t := range r.tok.Tokenize(text) {
		if t.Class == tokenizer.DUMMY {
			continue // BOS/EOS marker, shouldn't appear with OmitBosEos but skip defensively
		}
		if strings.TrimSpace(t.Surface) == "" {
			spaced = true
			continue
		}

		reading := pronouncedReading(t)
		isPlain := !HasJapanese(reading)
		pos := append(t.POS(), "", "")

		ending := verbal && isEnding(t.Surface, pos[0], pos[1])
		join := false
		if n := len(words); n > 0 && !spaced {
			switch {
			case ending:
				join = true
			case isPlain:
				join = plain // as written: "don't", "oh,"
			default:
				// っ doubles the next consonant and ー lengthens the last vowel,
				// so both have to be converted together with their neighbor.
				join = !plain && (strings.HasSuffix(toKatakana(words[n-1].reading), "ッ") || strings.HasPrefix(reading, "ー"))
			}
		}

		if join {
			words[len(words)-1].reading += reading
		} else {
			words = append(words, word{reading: reading, space: len(words) > 0})
		}
		// The conditional ば ends the word: a verb after it stands on its own.
		verbal = (join && ending && t.Surface != "ば") || slices.Contains([]string{"動詞", "形容詞", "助動詞"}, pos[0])
		plain, spaced = isPlain, false
	}

	var out strings.Builder
	for _, w := range words {
		romaji := kanaToRomaji(w.reading)
		if romaji == "" {
			continue
		}
		if w.space && out.Len() > 0 {
			out.WriteByte(' ')
		}
		out.WriteString(romaji)
	}
	return out.String()
}

// pronouncedReading is the dictionary reading, with the particles は and へ
// written as pronounced. The full pronunciation is not used: it writes おう
// as a long mark and would lose the "ou". Tokens without a reading (text that
// is already Latin, unknown words) keep their surface form.
func pronouncedReading(t tokenizer.Token) string {
	reading, ok := t.Reading()
	if !ok || reading == "" {
		return t.Surface
	}
	pronunciation, ok := t.Pronunciation()
	if !ok {
		return reading
	}
	spoken := []rune(pronunciation)
	out := []rune(reading)
	for i, c := range out {
		if i < len(spoken) && (c == 'ハ' && spoken[i] == 'ワ' || c == 'ヘ' && spoken[i] == 'エ') {
			out[i] = spoken[i]
		}
	}
	return string(out)
}

// isEnding reports whether a token is written together with the verb,
// adjective, or auxiliary before it.
func isEnding(surface, pos, detail string) bool {
	switch pos {
	case "助動詞":
		return true
	case "動詞":
		return detail == "非自立" || detail == "接尾"
	case "助詞":
		return detail == "接続助詞" && slices.Contains([]string{"て", "で", "ば", "ちゃ"}, surface)
	}
	return false
}
