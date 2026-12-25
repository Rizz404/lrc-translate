// Package httpapi wires Gin routes to the app's handlers.
package httpapi

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"lrc-translate/backend/internal/llmprompt"
	"lrc-translate/backend/internal/lrclib"
	"lrc-translate/backend/internal/observability"
	"lrc-translate/backend/internal/quota"
	"lrc-translate/backend/internal/romanize"
)

// Translator is one AI model (internal/openaicompat, internal/gemini).
type Translator interface {
	// Translate translates one line in isolation — only used by the disabled
	// handleGetAIReference.
	Translate(ctx context.Context, text, sourceLang, targetLang string) (string, error)
	// TranslateBatch translates every line together in one call, in order, so
	// the model can use the whole song as context (see llmprompt.BuildBatch).
	// It must return exactly one result per line, and asks the model only once.
	TranslateBatch(ctx context.Context, lines []string, sourceLang, targetLang string, hints llmprompt.Hints) ([]string, error)
	// Complete sends one prompt and returns the answer's text, asking once.
	Complete(ctx context.Context, prompt string) (string, error)
}

// Provider is one model to try. Several models can share a server.
type Provider struct {
	ID     string // label of the server, only for the log
	Model  string // actual model id, shown to users instead of ID
	Client Translator
}

// ExampleFinder returns approved corrections of similar lines
// (internal/retrieval).
type ExampleFinder interface {
	Examples(ctx context.Context, sourceLang, targetLang string, lines []string) ([]llmprompt.Example, error)
	// Model names the embedding model, for monitoring.
	Model() string
}

// Server holds the dependencies shared by all HTTP handlers.
type Server struct {
	db *gorm.DB
	// logs holds the translation history in its own database. Nil when it
	// could not be opened; translating works without it.
	logs   *gorm.DB
	lrclib *lrclib.Client
	// providers are tried in order until one succeeds. May be empty.
	providers []Provider
	romanizer *romanize.Romanizer
	// Examples is nil when retrieval is off.
	Examples ExampleFinder
	// TranslateTimeout caps one translation run as a whole.
	TranslateTimeout time.Duration
	// Quota limits AI requests per day, and ClientAddress says how visitors
	// are told apart for it.
	Quota         *quota.Store
	ClientAddress ClientAddress
	owner         ownerAccess

	runsMu sync.Mutex
	runs   map[string]*translateRun // latest run of each kind by track, see translateRun.key
	// reviews is how many AI reviews are running, guarded by runsMu.
	reviews int
}

// DefaultTranslateTimeout leaves a slow model room without letting a stuck one
// block the track for long, see docs/decisions.md (ADR-021).
const DefaultTranslateTimeout = 10 * time.Minute

// NewServer builds a Server with its dependencies.
func NewServer(db, logs *gorm.DB, lrclibClient *lrclib.Client, providers []Provider, romanizer *romanize.Romanizer) *Server {
	closeStaleReviews(logs)
	return &Server{
		db: db, logs: logs, lrclib: lrclibClient, providers: providers, romanizer: romanizer,
		TranslateTimeout: DefaultTranslateTimeout,
		Quota:            quota.New(logs, quota.DefaultPerVisitor, quota.DefaultPerDay),
		runs:             map[string]*translateRun{},
	}
}

// NewRouter builds the Gin engine with CORS (restricted to allowedOrigin) and
// all routes registered. When staticDir is non-empty, it also serves the
// built frontend (SPA) from that directory, falling back to index.html for
// any unmatched non-/api route so that client-side routing works on refresh
// — this is what lets a single container serve both the API and the UI.
func NewRouter(s *Server, allowedOrigin, staticDir string) *gin.Engine {
	r := gin.New()
	// Forwarding headers are read only as ClientAddress says (ADR-028).
	_ = r.SetTrustedProxies(nil)
	r.Use(gin.LoggerWithFormatter(accessLog))
	r.Use(observability.Middleware())
	// Gin's own recovery can log the request's headers, which hold the
	// visitor's address and the owner key.
	r.Use(gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, err any) {
		log.Printf("panic: %v\n%s", err, debug.Stack())
		c.AbortWithStatus(http.StatusInternalServerError)
	}))

	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", allowedOrigin)
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, "+ownerKeyHeader)
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	api := r.Group("/api")
	{
		api.GET("/health", s.handleHealth)
		api.GET("/limits", s.handleLimits)
		api.GET("/search", s.handleSearch)
		api.GET("/ai-stats", s.handleAIStats)

		api.GET("/tracks", s.requireOwner, s.handleListTracks)
		api.POST("/tracks/import", s.handleImportTrack)
		api.POST("/tracks/import-lrc", s.handleImportLRC)
		api.GET("/tracks/:id", s.handleGetTrack)
		api.PUT("/tracks/:id", s.handleUpdateTrack)
		api.DELETE("/tracks/:id", s.requireOwner, s.handleDeleteTrack)

		api.PUT("/tracks/:id/lines/:lineId", s.handleUpdateLine)
		api.POST("/tracks/:id/lines/:lineId/revert", s.handleRevertLine)
		api.POST("/tracks/:id/reset", s.handleResetTrack)

		api.POST("/tracks/:id/translate", s.handleTranslateTrack)
		api.GET("/tracks/:id/translate", s.handleGetTranslateRun)
		api.POST("/tracks/:id/translate/clear", s.handleClearTranslation)
		api.GET("/tracks/:id/translation-logs", s.handleListTranslationLogs)
		api.POST("/tracks/:id/revise", s.handleStartRevision)
		api.GET("/tracks/:id/revise", s.handleGetRevision)
		api.POST("/tracks/:id/revise/:lineId/accept", s.handleAcceptProposal)
		api.POST("/tracks/:id/revise/:lineId/reject", s.handleRejectProposal)
		api.POST("/tracks/:id/romanize", s.handleRomanizeTrack)
		api.POST("/tracks/:id/romanize/ai", s.handleStartAIRomanize)
		api.GET("/tracks/:id/romanize/ai", s.handleGetAIRomanizeRun)

		api.POST("/tracks/:id/scrape", s.handleScrapeTrack)
		api.POST("/tracks/:id/align", s.handleAlignTrack)
		// KISS 2026-08-26: route disabled, not deleted — see
		// docs/decisions.md (ADR-008) and ai_reference_handler.go for what
		// this endpoint does. With AI translation preferred over scraping, and the frontend's
		// "Bandingkan dengan AI" trigger commented out (EditorPage.tsx),
		// this handler (ai_reference_handler.go, left intact) has no caller
		// left; keeping it registered would leave a dead-but-reachable API
		// surface. Uncomment this line to re-enable.
		// api.POST("/tracks/:id/ai-reference", s.handleGetAIReference)
	}

	if staticDir != "" {
		fileServer := http.FileServer(http.Dir(staticDir))
		r.NoRoute(func(c *gin.Context) {
			reqPath := c.Request.URL.Path
			if strings.HasPrefix(reqPath, "/api/") {
				c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
				return
			}
			// Serve the file directly if it exists (JS/CSS/assets/etc.),
			// otherwise fall back to index.html so react-router can handle
			// the route client-side.
			fullPath := filepath.Join(staticDir, filepath.Clean(reqPath))
			if info, err := os.Stat(fullPath); err == nil && !info.IsDir() {
				fileServer.ServeHTTP(c.Writer, c.Request)
				return
			}
			c.File(filepath.Join(staticDir, "index.html"))
		})
	}

	return r
}

// accessLog is Gin's log line without the visitor's address (ADR-028).
func accessLog(p gin.LogFormatterParams) string {
	return fmt.Sprintf("[GIN] %s | %3d | %13v | %-7s %q\n",
		p.TimeStamp.Format("2006/01/02 - 15:04:05"), p.StatusCode, p.Latency, p.Method, p.Path)
}
