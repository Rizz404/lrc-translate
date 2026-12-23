package main

import (
	"testing"

	"lrc-translate/backend/internal/config"
)

func TestResolveProviders(t *testing.T) {
	both := config.Config{LocalLLMURL: "http://llm", GeminiAPIKey: "key"}
	with := func(c config.Config, provider string) config.Config {
		c.TranslateProvider = provider
		return c
	}

	tests := []struct {
		name    string
		cfg     config.Config
		ai      []config.AIProvider
		want    []string
		wantErr bool
	}{
		{"local first, gemini as fallback", both, nil, []string{"localllm", "gemini"}, false},
		{"none configured still starts", config.Config{}, nil, nil, false},
		{"forced provider has no fallback", with(both, "gemini"), nil, []string{"gemini"}, false},
		{"removed provider is ignored", with(both, "libretranslate"), nil, []string{"localllm", "gemini"}, false},
		{"removed provider alone still starts", with(config.Config{}, "libretranslate"), nil, nil, false},
		{"forced provider without its key", with(config.Config{}, "gemini"), nil, nil, true},
		{"every model of the new settings, in order", with(both, "nope"), []config.AIProvider{
			{Name: "omniroute", URL: "http://a/v1", Models: []string{"m1", "m2"}},
			{Name: "ollama", URL: "http://b/v1", Models: []string{"m3"}},
		}, []string{"omniroute", "omniroute", "ollama"}, false},
		{"unknown provider", with(both, "nope"), nil, nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := resolveProviders(tt.cfg, tt.ai)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("got %d providers, want %v", len(got), tt.want)
			}
			for i, id := range tt.want {
				if got[i].ID != id {
					t.Errorf("provider %d = %s, want %s", i, got[i].ID, id)
				}
			}
		})
	}
}
