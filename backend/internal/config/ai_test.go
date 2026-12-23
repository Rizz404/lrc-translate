package config

import (
	"reflect"
	"strings"
	"testing"
)

func TestLoadAIProviders(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		want    []AIProvider
		wantErr string
	}{
		{name: "none"},
		{
			name: "ordered, with gaps and a default name",
			env: map[string]string{
				"AI_1_NAME": "omniroute", "AI_1_URL": "https://omni.example/v1/", "AI_1_API_KEY": "k", "AI_1_MODELS": " main , backup,",
				"AI_3_URL": "http://llm:1234/v1", "AI_3_MODELS": "Qwen3.6 35B (modified)",
			},
			want: []AIProvider{
				{Name: "omniroute", URL: "https://omni.example/v1", APIKey: "k", Models: []string{"main", "backup"}},
				{Name: "ai-3", URL: "http://llm:1234/v1", Models: []string{"Qwen3.6 35B (modified)"}},
			},
		},
		{name: "no url", env: map[string]string{"AI_2_API_KEY": "secret"}, wantErr: "AI_2_URL"},
		{name: "no models", env: map[string]string{"AI_1_URL": "https://a.example", "AI_1_MODELS": " , "}, wantErr: "AI_1_MODELS"},
		{name: "bad url", env: map[string]string{"AI_1_URL": "secret.example/v1", "AI_1_MODELS": "m"}, wantErr: "AI_1_URL"},
		{
			name: "same name twice",
			env: map[string]string{
				"AI_1_NAME": "a", "AI_1_URL": "https://a.example", "AI_1_MODELS": "m",
				"AI_2_NAME": "a", "AI_2_URL": "https://b.example", "AI_2_MODELS": "m",
			},
			wantErr: "AI_2_NAME",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for key, value := range tt.env {
				t.Setenv(key, value)
			}
			got, err := LoadAIProviders()
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) || strings.Contains(err.Error(), "secret") {
					t.Fatalf("err = %v, want one naming %s without its value", err, tt.wantErr)
				}
				return
			}
			if err != nil || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v, %v; want %+v", got, err, tt.want)
			}
		})
	}
}
