package httpapi

import (
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	appdb "lrc-translate/backend/internal/db"
)

// healthTimeout stays below the 3 seconds a health check waits.
const healthTimeout = 2 * time.Second

// handleHealth reads the main database, and reports the first model that will
// be tried, so the frontend knows whether translation is set up. It is empty
// when it is not. The history database is optional and not checked.
func (s *Server) handleHealth(c *gin.Context) {
	if err := s.readTracks(); err != nil {
		log.Printf("health: the main database cannot be read: %v", err)
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable"})
		return
	}
	model := ""
	if len(s.providers) > 0 {
		model = s.providers[0].Model
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok", "translate_model": model})
}

// readTracks asks for one track and gives up after healthTimeout. The read is
// left to finish by itself: the driver waits out a lock for 5 seconds, also
// when a context ends. So a brief lock is not reported.
func (s *Server) readTracks() error {
	done := make(chan error, 1)
	go func() {
		var ids []string
		done <- s.db.Model(&appdb.Track{}).Limit(1).Pluck("id", &ids).Error
	}()
	select {
	case err := <-done:
		return err
	case <-time.After(healthTimeout):
		return errors.New("no answer in time")
	}
}
