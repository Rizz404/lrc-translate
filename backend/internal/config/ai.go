package config

import (
	"fmt"
	"net/url"
	"os"
	"strings"
)

// maxAIProviders is how many AI_n_* groups are read.
const maxAIProviders = 5

// AIProvider is one OpenAI-compatible server and the models to try on it, in
// order — see docs/decisions.md (ADR-018).
type AIProvider struct {
	Name   string // label for the server log, unique
	URL    string // base URL including /v1 where the server uses it
	APIKey string // optional
	Models []string
}

// LoadAIProviders reads AI_1_* to AI_5_*. Unused numbers are skipped; a group
// that is only partly filled in is an error. Errors never contain the values,
// which can hold credentials.
func LoadAIProviders() ([]AIProvider, error) {
	var providers []AIProvider
	names := map[string]bool{}
	for n := 1; n <= maxAIProviders; n++ {
		env := func(field string) string {
			return strings.TrimSpace(os.Getenv(fmt.Sprintf("AI_%d_%s", n, field)))
		}
		p := AIProvider{Name: env("NAME"), URL: strings.TrimRight(env("URL"), "/"), APIKey: env("API_KEY")}
		for _, model := range strings.Split(env("MODELS"), ",") {
			if model = strings.TrimSpace(model); model != "" {
				p.Models = append(p.Models, model)
			}
		}
		if p.Name == "" && p.URL == "" && p.APIKey == "" && len(p.Models) == 0 {
			continue
		}

		if p.URL == "" {
			return nil, fmt.Errorf("AI_%d_URL is not set, but other AI_%d_ settings are", n, n)
		}
		if u, err := url.Parse(p.URL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return nil, fmt.Errorf("AI_%d_URL is not a valid http(s) URL", n)
		}
		if len(p.Models) == 0 {
			return nil, fmt.Errorf("AI_%d_MODELS is not set, but other AI_%d_ settings are", n, n)
		}
		if p.Name == "" {
			p.Name = fmt.Sprintf("ai-%d", n)
		}
		if names[p.Name] {
			return nil, fmt.Errorf("AI_%d_NAME is already used by another provider", n)
		}
		names[p.Name] = true
		providers = append(providers, p)
	}
	return providers, nil
}
