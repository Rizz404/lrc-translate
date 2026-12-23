// Command server runs the lrc-translate backend HTTP API.
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"

	"lrc-translate/backend/internal/config"
	"lrc-translate/backend/internal/db"
	"lrc-translate/backend/internal/gemini"
	"lrc-translate/backend/internal/httpapi"
	"lrc-translate/backend/internal/localllm"
	"lrc-translate/backend/internal/lrclib"
	"lrc-translate/backend/internal/observability"
	"lrc-translate/backend/internal/romanize"
)

func main() {
	// Load backend/.env into the process environment for local dev (see
	// .env.example) — config.Load() only ever reads real environment
	// variables. godotenv.Load() never overrides a variable that's already
	// set, and a missing .env — the normal case in production/Docker — is not
	// an error worth failing startup over, so its return value is ignored.
	_ = godotenv.Load()

	cfg := config.Load()

	gdb, err := db.Open(cfg.DBDriver, cfg.DBDSN)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}

	// Only the history of translation runs, so the app starts without it.
	logDB, err := db.OpenTranslationLogs(cfg.DBDSN)
	if err != nil {
		log.Printf("WARNING: translation history is unavailable: %v", err)
	}

	lrclibClient := lrclib.New(cfg.LRCLIBBaseURL)

	providers, err := resolveProviders(cfg)
	if err != nil {
		log.Fatal(err)
	}
	if len(providers) == 0 {
		log.Println("WARNING: no AI provider configured, translation is unavailable (set LOCAL_LLM_URL or GEMINI_API_KEY)")
	}
	for i, p := range providers {
		log.Printf("translate provider %d: %s (%s)", i+1, p.ID, p.Model)
	}

	log.Println("loading Japanese romanization dictionary…")
	romanizer, err := romanize.New()
	if err != nil {
		log.Fatalf("failed to init romanizer: %v", err)
	}

	server := httpapi.NewServer(gdb, logDB, lrclibClient, providers, romanizer)
	if cfg.TranslateTimeout > 0 {
		server.TranslateTimeout = cfg.TranslateTimeout
	}
	router := httpapi.NewRouter(server, cfg.AllowedOrigin, cfg.StaticDir)

	if err := observability.Start(os.Getenv("METRICS_ADDR")); err != nil {
		log.Fatalf("metrics startup failed: %v", err)
	}

	log.Printf("listening on :%s (db driver=%s)", cfg.Port, cfg.DBDriver)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}

// resolveProviders returns the AI providers to try, in order. No provider is
// valid: search, editing, and export still work without translation.
func resolveProviders(cfg config.Config) ([]httpapi.Provider, error) {
	var configured []httpapi.Provider
	if cfg.LocalLLMURL != "" {
		configured = append(configured, httpapi.Provider{
			ID: "localllm", Model: cfg.LocalLLMModel,
			Client: localllm.New(cfg.LocalLLMURL, cfg.LocalLLMAPIKey, cfg.LocalLLMModel),
		})
	}
	if cfg.GeminiAPIKey != "" {
		configured = append(configured, httpapi.Provider{
			ID: "gemini", Model: cfg.GeminiModel,
			Client: gemini.New(cfg.GeminiAPIKey, cfg.GeminiModel),
		})
	}

	switch cfg.TranslateProvider {
	case "":
		return configured, nil
	case "libretranslate":
		// Removed provider. An environment that still names it must keep
		// starting, otherwise upgrading would take the app down.
		log.Println("WARNING: TRANSLATE_PROVIDER=libretranslate is no longer supported and is ignored")
		return configured, nil
	case "localllm", "gemini":
		for _, p := range configured {
			if p.ID == cfg.TranslateProvider {
				return []httpapi.Provider{p}, nil
			}
		}
		return nil, fmt.Errorf("TRANSLATE_PROVIDER=%s but its URL or API key is not set", cfg.TranslateProvider)
	default:
		return nil, fmt.Errorf("unknown TRANSLATE_PROVIDER %q (expected \"localllm\" or \"gemini\")", cfg.TranslateProvider)
	}
}
