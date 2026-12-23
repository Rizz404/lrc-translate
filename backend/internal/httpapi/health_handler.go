package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// handleHealth also reports the first model that will be tried, so the frontend
// knows whether translation is set up. It is empty when it is not.
func (s *Server) handleHealth(c *gin.Context) {
	model := ""
	if len(s.providers) > 0 {
		model = s.providers[0].Model
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok", "translate_model": model})
}
