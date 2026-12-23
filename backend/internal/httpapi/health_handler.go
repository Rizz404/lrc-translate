package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// handleHealth also reports the first AI provider and its model so the
// frontend can set expectations while translating: a self-hosted LLM can run
// for minutes. Both are empty when no provider is configured.
func (s *Server) handleHealth(c *gin.Context) {
	var primary Provider
	if len(s.providers) > 0 {
		primary = s.providers[0]
	}
	c.JSON(http.StatusOK, gin.H{
		"status":             "ok",
		"translate_provider": primary.ID,
		"translate_model":    primary.Model,
	})
}
