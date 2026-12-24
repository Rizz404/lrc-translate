package httpapi

import (
	"encoding/json"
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
	// An unreadable history is shown as an empty one: it must not get in the
	// way of the editor.
	var logs []appdb.TranslationLog
	if s.logs != nil {
		if err := s.logs.Where("track_id = ?", c.Param("id")).
			Order("id desc").Limit(maxTranslationLogs).Find(&logs).Error; err != nil {
			log.Printf("translate track=%q: failed to read history: %v", c.Param("id"), err)
			logs = nil
		}
	}

	out := make([]TranslationLogDTO, len(logs))
	for i, l := range logs {
		out[i] = TranslationLogDTO{
			ID:              l.ID,
			CreatedAt:       l.CreatedAt,
			TargetLang:      l.TargetLang,
			Status:          l.Status,
			Model:           l.Model,
			Attempts:        failedAttempts(l),
			LinesTotal:      l.LinesTotal,
			LinesTranslated: l.LinesTranslated,
			LinesFailed:     l.LinesFailed,
			DurationMs:      l.DurationMs,
			Review:          l.Review,
			Doubts:          l.Doubts,
		}
	}
	c.JSON(http.StatusOK, out)
}

// failedAttempts also covers runs recorded before every attempt was stored.
func failedAttempts(l appdb.TranslationLog) []TranslationAttempt {
	var attempts []TranslationAttempt
	if json.Unmarshal([]byte(l.Attempts), &attempts) == nil {
		return attempts
	}
	switch {
	case l.FallbackFrom != "":
		return []TranslationAttempt{{Model: l.FallbackFrom, Reason: l.Reason}}
	case l.Reason != "":
		return []TranslationAttempt{{Model: l.Model, Reason: l.Reason}}
	}
	return nil
}

// recordTranslation stores a run and trims old ones. Best effort: the
// translation itself is already saved, so a failure here is only logged.
// It returns the ID of the entry, or 0 when there is none.
func (s *Server) recordTranslation(entry appdb.TranslationLog) uint {
	if s.logs == nil {
		return 0
	}
	if err := s.logs.Create(&entry).Error; err != nil {
		log.Printf("translate track=%s: failed to record run: %v", entry.TrackID, err)
		return 0
	}
	var keep []uint
	s.logs.Model(&appdb.TranslationLog{}).Where("track_id = ?", entry.TrackID).
		Order("id desc").Limit(maxTranslationLogs).Pluck("id", &keep)
	if len(keep) == maxTranslationLogs {
		s.logs.Where("track_id = ? AND id < ?", entry.TrackID, keep[len(keep)-1]).
			Delete(&appdb.TranslationLog{})
	}
	return entry.ID
}

// deleteTranslationLogs removes the history of a deleted track, best effort.
func (s *Server) deleteTranslationLogs(trackID string) {
	if s.logs == nil {
		return
	}
	for _, model := range []any{&appdb.TranslationLog{}, &appdb.LineReview{}} {
		if err := s.logs.Where("track_id = ?", trackID).Delete(model).Error; err != nil {
			log.Printf("delete track=%s: failed to remove history: %v", trackID, err)
		}
	}
}
