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
		want    []string
		wantErr bool
	}{
		{"local first, gemini as fallback", both, []string{"localllm", "gemini"}, false},
		{"none configured still starts", config.Config{}, nil, false},
		{"forced provider has no fallback", with(both, "gemini"), []string{"gemini"}, false},
		{"removed provider is ignored", with(both, "libretranslate"), []string{"localllm", "gemini"}, false},
		{"removed provider alone still starts", with(config.Config{}, "libretranslate"), nil, false},
		{"forced provider without its key", with(config.Config{}, "gemini"), nil, true},
		{"unknown provider", with(both, "nope"), nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := resolveProviders(tt.cfg)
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
