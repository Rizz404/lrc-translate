// Command server runs the lrc-translate backend HTTP API.
package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"

	"lrc-translate/backend/internal/config"
	"lrc-translate/backend/internal/db"
	"lrc-translate/backend/internal/gemini"
	"lrc-translate/backend/internal/httpapi"
	"lrc-translate/backend/internal/lrclib"
	"lrc-translate/backend/internal/observability"
	"lrc-translate/backend/internal/openaicompat"
	"lrc-translate/backend/internal/quota"
	"lrc-translate/backend/internal/retrieval"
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

	// The owner's command, run beside the server: server corrections <command>.
	if len(os.Args) > 1 && os.Args[1] == "corrections" {
		if logDB == nil {
			log.Fatal("the second database is unavailable")
		}
		if err := corrections(gdb, logDB, os.Args[2:], os.Stdout); err != nil {
			log.Fatal(err)
		}
		return
	}

	lrclibClient := lrclib.New(cfg.LRCLIBBaseURL)

	aiProviders, err := config.LoadAIProviders()
	if err != nil {
		log.Fatal(err)
	}
	providers, err := resolveProviders(cfg, aiProviders)
	if err != nil {
		log.Fatal(err)
	}
	if len(providers) == 0 {
		log.Println("WARNING: no AI provider configured, translation is unavailable (set AI_1_URL and AI_1_MODELS)")
	}
	for i, p := range providers {
		log.Printf("translate model %d: %q on %q", i+1, p.Model, p.ID)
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
	server.Quota = quota.New(logDB, cfg.LimitPerVisitor, cfg.LimitPerDay)
	server.ClientAddress = httpapi.ClientAddress{Header: cfg.ClientIPHeader, Hops: cfg.ClientIPHops}
	if !server.SetOwnerKey(cfg.OwnerKey) {
		log.Println("WARNING: OWNER_KEY is shorter than 16 characters, so owner access is off")
	}
	if cfg.ClientIPHeader == "" {
		log.Println("WARNING: CLIENT_IP_HEADER is not set: behind a proxy, all visitors share one AI limit")
	}
	log.Printf("AI requests per day: %d per visitor, %d for the server", cfg.LimitPerVisitor, cfg.LimitPerDay)
	// Retrieval is optional, so a bad setting only turns it off.
	switch embedding, err := config.LoadEmbedding(); {
	case err != nil:
		log.Printf("WARNING: retrieval of corrections is off: %v", err)
	case embedding.Enabled() && logDB != nil:
		server.Examples = retrieval.New(logDB, openaicompat.New(embedding.URL, embedding.APIKey, embedding.Model), embedding.Model)
		log.Printf("retrieval of corrections uses embedding model %q", embedding.Model)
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

// resolveProviders returns every model to try, in order. None is valid: search,
// editing, and export still work without translation.
func resolveProviders(cfg config.Config, ai []config.AIProvider) ([]httpapi.Provider, error) {
	legacy := cfg.LocalLLMURL != "" || cfg.GeminiAPIKey != ""
	if len(ai) == 0 {
		if legacy {
			log.Println("WARNING: LOCAL_LLM_*, GEMINI_*, and TRANSLATE_PROVIDER are deprecated, use AI_1_URL, AI_1_API_KEY, and AI_1_MODELS")
		}
		return legacyProviders(cfg)
	}
	if legacy {
		log.Println("WARNING: LOCAL_LLM_*, GEMINI_*, and TRANSLATE_PROVIDER are ignored because AI_n_* settings are present")
	}
	var providers []httpapi.Provider
	for _, p := range ai {
		for _, model := range p.Models {
			providers = append(providers, httpapi.Provider{
				ID: p.Name, Model: model, Client: openaicompat.New(p.URL, p.APIKey, model),
			})
		}
	}
	return providers, nil
}

func legacyProviders(cfg config.Config) ([]httpapi.Provider, error) {
	var configured []httpapi.Provider
	if cfg.LocalLLMURL != "" {
		url := strings.TrimRight(cfg.LocalLLMURL, "/") + "/v1"
		configured = append(configured, httpapi.Provider{
			ID: "localllm", Model: cfg.LocalLLMModel,
			Client: openaicompat.New(url, cfg.LocalLLMAPIKey, cfg.LocalLLMModel),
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
