package httpapi

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	appdb "lrc-translate/backend/internal/db"
)

// maxTranslationLogs is how many runs are kept per track.
const maxTranslationLogs = 20

// GET /api/tracks/:id/translation-logs
// Recent AI translation runs, newest first.
func (s *Server) handleListTranslationLogs(c *gin.Context) {
	var logs []appdb.TranslationLog
	if err := s.db.Where("track_id = ?", c.Param("id")).
		Order("id desc").Limit(maxTranslationLogs).Find(&logs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	out := make([]TranslationLogDTO, len(logs))
	for i, l := range logs {
		out[i] = TranslationLogDTO{
			ID:              l.ID,
			CreatedAt:       l.CreatedAt,
			TargetLang:      l.TargetLang,
			Status:          l.Status,
			Model:           l.Model,
			FallbackFrom:    l.FallbackFrom,
			Reason:          l.Reason,
			LinesTotal:      l.LinesTotal,
			LinesTranslated: l.LinesTranslated,
			LinesFailed:     l.LinesFailed,
			DurationMs:      l.DurationMs,
		}
	}
	c.JSON(http.StatusOK, out)
}

// recordTranslation stores a run and trims old ones. Best effort: the
// translation itself is already saved, so a failure here is only logged.
func (s *Server) recordTranslation(entry appdb.TranslationLog) {
	if err := s.db.Create(&entry).Error; err != nil {
		log.Printf("translate track=%s: failed to record run: %v", entry.TrackID, err)
		return
	}
	var keep []uint
	s.db.Model(&appdb.TranslationLog{}).Where("track_id = ?", entry.TrackID).
		Order("id desc").Limit(maxTranslationLogs).Pluck("id", &keep)
	if len(keep) == maxTranslationLogs {
		s.db.Where("track_id = ? AND id < ?", entry.TrackID, keep[len(keep)-1]).
			Delete(&appdb.TranslationLog{})
	}
}
