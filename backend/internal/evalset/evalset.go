// Package evalset holds the fixed songs that translation quality is measured
// on. Their lyrics are original text written for this purpose.
package evalset

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
)

//go:embed songs/*.json
var files embed.FS

// Song is one song with a reference translation per line.
type Song struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Artist string `json:"artist"`
	Source string `json:"source_lang"`
	Target string `json:"target_lang"`
	// ReferenceStatus is "draft" until a person has approved the references,
	// then "approved".
	ReferenceStatus string `json:"reference_status"`
	Lines           []Line `json:"lines"`
}

// Line is one lyric line and how it should come out.
type Line struct {
	Text      string `json:"text"`
	Reference string `json:"reference"`
	// Mistake is a deliberately wrong translation, used to measure the AI
	// reviewer. Empty on most lines.
	Mistake string `json:"mistake,omitempty"`
}

// Load returns every song, ordered by file name.
func Load() ([]Song, error) {
	names, err := fs.Glob(files, "songs/*.json")
	if err != nil {
		return nil, err
	}
	songs := make([]Song, len(names))
	for i, name := range names {
		raw, err := files.ReadFile(name)
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(raw, &songs[i]); err != nil {
			return nil, fmt.Errorf("evalset: %s: %w", name, err)
		}
	}
	return songs, nil
}
