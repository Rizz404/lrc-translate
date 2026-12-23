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

	// TranslateTimeout caps one translation run. Zero keeps the default.
	TranslateTimeout time.Duration

	// Deprecated: used only when no AI_n_* setting is present, see
	// LoadAIProviders and docs/decisions.md (ADR-018).
	TranslateProvider string
	GeminiAPIKey      string
	GeminiModel       string
	LocalLLMURL       string // without /v1
	LocalLLMAPIKey    string
	LocalLLMModel     string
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
		GeminiModel:       getEnv("GEMINI_MODEL", "gemini-3.5-flash-lite"),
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
