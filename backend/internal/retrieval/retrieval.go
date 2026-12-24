// Package retrieval finds approved corrections of lines like the ones about to
// be translated (docs/decisions.md, ADR-023). The corpus is small, so it
// compares every vector in memory.
package retrieval

import (
	"context"
	"encoding/binary"
	"math"
	"slices"
	"strings"

	"gorm.io/gorm"

	appdb "lrc-translate/backend/internal/db"
	"lrc-translate/backend/internal/evalset"
	"lrc-translate/backend/internal/llmprompt"
)

const (
	maxExamples = 5
	// minSimilarity drops corrections of lines that are not alike.
	// shortcut: one value for every embedding model; make it a setting if a
	// model turns out to score far higher or lower.
	minSimilarity = 0.6
	// maxNewVectors bounds what one translation embeds after a model change.
	maxNewVectors = 200
)

// Embedder turns texts into vectors, one each, in order.
type Embedder interface {
	Embed(ctx context.Context, inputs []string) ([][]float32, error)
}

// Retriever searches the approved corrections.
type Retriever struct {
	db    *gorm.DB
	embed Embedder
	model string
}

// New returns a Retriever over the second database file.
func New(db *gorm.DB, embed Embedder, model string) *Retriever {
	return &Retriever{db: db, embed: embed, model: model}
}

// Model is the embedding model in use.
func (r *Retriever) Model() string { return r.model }

// EvaluationLines are the lyrics of the evaluation songs. They are never used
// as examples, or the evaluation would measure copying.
func EvaluationLines() (map[string]bool, error) {
	songs, err := evalset.Load()
	if err != nil {
		return nil, err
	}
	lines := map[string]bool{}
	for _, song := range songs {
		for _, l := range song.Lines {
			lines[strings.TrimSpace(l.Text)] = true
		}
	}
	return lines, nil
}

// Examples returns the approved corrections most like the lines, for this
// language pair, best first. It asks for no vectors when there are none.
func (r *Retriever) Examples(ctx context.Context, sourceLang, targetLang string, lines []string) ([]llmprompt.Example, error) {
	var all []appdb.ApprovedCorrection
	if err := r.db.Where("source_lang = ? AND target_lang = ?", sourceLang, targetLang).
		Order("id desc").Find(&all).Error; err != nil {
		return nil, err
	}
	excluded, err := EvaluationLines()
	if err != nil {
		return nil, err
	}
	all = slices.DeleteFunc(all, func(c appdb.ApprovedCorrection) bool { return excluded[strings.TrimSpace(c.Original)] })
	if len(all) == 0 || len(lines) == 0 {
		return nil, nil
	}

	// Corrections without a vector of this model are embedded along the way.
	var missing []int
	var inputs []string
	for i, c := range all {
		if c.EmbedModel != r.model && len(missing) < maxNewVectors {
			missing = append(missing, i)
			inputs = append(inputs, c.Original)
		}
	}
	vectors, err := r.embed.Embed(ctx, append(inputs, lines...))
	if err != nil {
		return nil, err
	}
	for n, i := range missing {
		all[i].EmbedModel, all[i].Vector = r.model, encode(vectors[n])
		if err := r.db.Model(&appdb.ApprovedCorrection{}).Where("id = ?", all[i].ID).
			Updates(map[string]any{"embed_model": r.model, "vector": all[i].Vector}).Error; err != nil {
			return nil, err
		}
	}
	lineVectors := vectors[len(missing):]

	type scored struct {
		c     appdb.ApprovedCorrection
		score float64
	}
	var found []scored
	for _, c := range all {
		if c.EmbedModel != r.model {
			continue // vectors of different models are never compared
		}
		vector := decode(c.Vector)
		best := 0.0
		for _, v := range lineVectors {
			best = max(best, cosine(vector, v))
		}
		if best >= minSimilarity {
			found = append(found, scored{c, best})
		}
	}
	slices.SortStableFunc(found, func(a, b scored) int {
		switch {
		case a.score > b.score:
			return -1
		case a.score < b.score:
			return 1
		}
		return 0
	})

	var out []llmprompt.Example
	seen := map[string]bool{}
	for _, f := range found {
		if seen[f.c.Original] || len(out) == maxExamples {
			continue // the newest correction of a repeated line wins
		}
		seen[f.c.Original] = true
		out = append(out, llmprompt.Example{Original: f.c.Original, Translation: f.c.Translation})
	}
	return out, nil
}

func encode(v []float32) []byte {
	out := make([]byte, 4*len(v))
	for i, f := range v {
		binary.LittleEndian.PutUint32(out[4*i:], math.Float32bits(f))
	}
	return out
}

func decode(b []byte) []float32 {
	out := make([]float32, len(b)/4)
	for i := range out {
		out[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[4*i:]))
	}
	return out
}

// cosine is 0 for vectors that cannot be compared.
func cosine(a, b []float32) float64 {
	if len(a) != len(b) {
		return 0
	}
	var dot, na, nb float64
	for i := range a {
		x, y := float64(a[i]), float64(b[i])
		dot, na, nb = dot+x*y, na+x*x, nb+y*y
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / math.Sqrt(na*nb)
}
