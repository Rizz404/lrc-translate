package config

import (
	"errors"
	"net/url"
	"os"
	"strings"
)

// Embedding is the optional server that turns lines into vectors, used to find
// approved corrections of similar lines (docs/decisions.md, ADR-023).
type Embedding struct {
	URL    string // base URL including /v1 where the server uses it
	APIKey string // optional
	Model  string
}

// Enabled reports whether retrieval can run.
func (e Embedding) Enabled() bool { return e.URL != "" }

// LoadEmbedding reads EMBED_*. All empty is valid and leaves retrieval off.
// Errors never contain the values, which can hold credentials.
func LoadEmbedding() (Embedding, error) {
	env := func(key string) string { return strings.TrimSpace(os.Getenv(key)) }
	e := Embedding{URL: strings.TrimRight(env("EMBED_URL"), "/"), APIKey: env("EMBED_API_KEY"), Model: env("EMBED_MODEL")}
	if e == (Embedding{}) {
		return e, nil
	}
	if e.URL == "" || e.Model == "" {
		return Embedding{}, errors.New("EMBED_URL and EMBED_MODEL must both be set")
	}
	if u, err := url.Parse(e.URL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return Embedding{}, errors.New("EMBED_URL is not a valid http(s) URL")
	}
	return e, nil
}
