package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	appdb "lrc-translate/backend/internal/db"
)

// POST /api/tracks/:id/reset
// Wipes Translation/Romanized/Method (plus the manual-edit
// SuggestedTranslation/SuggestedMethod snapshot and NeedsReview flag) on
// every line back to pristine — i.e. undoes all translation, romanization,
// scrape-alignment, and manual-edit progress in one shot. Original text and
// Timestamp/TimeMs are left untouched: this resets *translation progress*,
// not the synced lyrics themselves (there's no separate endpoint to reset
// those — re-import the track for that).
func (s *Server) handleResetTrack(c *gin.Context) {
	track, err := s.loadTrack(c.Param("id"))
	if err != nil {
		respondTrackLookupError(c, err)
		return
	}

	// All or nothing. A line edited since it was read keeps the edit.
	err = s.db.Transaction(func(tx *gorm.DB) error {
		for _, line := range track.Lines {
			read := line
			line.Translation = ""
			line.TranslationLang = ""
			line.Romanized = ""
			line.RomanizedSource = ""
			line.Method = appdb.MethodNone
			line.SuggestedTranslation = ""
			line.SuggestedMethod = ""
			line.SuggestedTranslationLang = ""
			line.NeedsReview = false

			if err := tx.Select("translation", "translation_lang", "romanized", "romanized_source", "method",
				"suggested_translation", "suggested_method", "suggested_translation_lang", "needs_review").
				Where("COALESCE(translation, '') = ? AND COALESCE(method, '') = ? AND COALESCE(romanized, '') = ?",
					read.Translation, read.Method, read.Romanized).
				Updates(&line).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Read again, so a line that kept its edit is reported as it is.
	track, err = s.loadTrack(track.ID)
	if err != nil {
		respondTrackLookupError(c, err)
		return
	}
	resp := ResetTrackResponse{Lines: make([]LineDTO, len(track.Lines))}
	for i, line := range track.Lines {
		resp.Lines[i] = toLineDTO(line)
	}

	c.JSON(http.StatusOK, resp)
}
