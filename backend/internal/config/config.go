// Package config loads application configuration from environment variables.
package config

import (
	"log"
	"os"
	"time"
)

// Config holds all runtime configuration for the backend.
type Config struct {
	Port          string
	DBDriver      string // only "sqlite" is wired up, see internal/db
	DBDSN         string // sqlite file path
	LRCLIBBaseURL string
	AllowedOrigin string
	StaticDir     string // if set, backend also serves the built frontend (SPA) from this dir

	// TranslateProvider restricts translation to one AI provider: "localllm"
	// or "gemini". Empty uses every configured provider, local LLM first and
	// Gemini as the fallback — see resolveProviders in cmd/server and
	// docs/decisions.md (ADR-015).
	TranslateProvider string
	// TranslateTimeout caps one translate request. Zero keeps the server's
	// default, which is what a proxied deployment needs.
	TranslateTimeout time.Duration
	GeminiAPIKey     string
	GeminiModel      string

	// LocalLLMURL, if set, points at a self-hosted OpenAI-compatible chat
	// completions server (LM Studio, Ollama's OpenAI shim, etc.) — usually
	// reached over a tunnel (e.g. ngrok) since it isn't publicly routable on
	// its own. See internal/localllm.
	LocalLLMURL    string
	LocalLLMAPIKey string // only needed if the server requires an Authorization: Bearer token (e.g. LM Studio's "require API key" setting)
	LocalLLMModel  string
}

// Load reads configuration from environment variables, applying sane defaults
// for local development. It does not fail on missing optional values.
func Load() Config {
	return Config{
		Port:              getEnv("PORT", "8080"),
		DBDriver:          getEnv("DB_DRIVER", "sqlite"),
		DBDSN:             getEnv("DB_DSN", "data/db.sqlite"),
		LRCLIBBaseURL:     getEnv("LRCLIB_BASE_URL", "https://lrclib.net/api"),
		AllowedOrigin:     getEnv("ALLOWED_ORIGIN", "http://localhost:5173"),
		StaticDir:         getEnv("STATIC_DIR", ""),
		TranslateProvider: getEnv("TRANSLATE_PROVIDER", ""),
		TranslateTimeout:  getDuration("TRANSLATE_TIMEOUT"),
		GeminiAPIKey:      getEnv("GEMINI_API_KEY", ""),
		GeminiModel:       getEnv("GEMINI_MODEL", "gemini-2.5-flash"),
		LocalLLMURL:       getEnv("LOCAL_LLM_URL", ""),
		LocalLLMAPIKey:    getEnv("LOCAL_LLM_API_KEY", ""),
		LocalLLMModel:     getEnv("LOCAL_LLM_MODEL", "Qwen3.6 35B A3B Uncensored HauhauCS Aggressive Q5 K P (modified)"),
	}
}

// getDuration reads a value such as "90s" or "10m". Unset or unusable is zero.
func getDuration(key string) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return 0
	}
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		log.Printf("WARNING: %s=%q is not a duration such as \"90s\" or \"10m\", using the default", key, v)
		return 0
	}
	return d
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
