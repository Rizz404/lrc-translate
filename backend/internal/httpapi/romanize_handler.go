package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	appdb "lrc-translate/backend/internal/db"
)

// POST /api/tracks/:id/romanize
// Runs the kagome+gojp/kana pipeline over every non-empty line and persists
// the result. Cheap enough (and idempotent) to just always recompute for all
// lines rather than tracking which ones already have a romanization — except
// lines whose Romanized already came from a scrape source (e.g. utatime.com,
// see handleAlignTrack) or a manual edit (see handleUpdateLine): both are
// trusted over this pipeline, so they're left untouched and counted in
// SkippedCount instead.
func (s *Server) handleRomanizeTrack(c *gin.Context) {
	track, err := s.loadTrack(c.Param("id"))
	if err != nil {
		respondTrackLookupError(c, err)
		return
	}

	resp := RomanizeResponse{Lines: []LineDTO{}}
	// Worked out before the transaction, which should only be open to write.
	var lines []appdb.Line
	var previousSources []string
	for _, line := range track.Lines {
		if line.Original == "" {
			continue
		}
		if line.RomanizedSource == "scrape" || line.RomanizedSource == "manual" {
			resp.SkippedCount++
			continue
		}
		previousSources = append(previousSources, line.RomanizedSource)
		line.Romanized = s.romanizer.ToRomaji(line.Original)
		line.RomanizedSource = "internal"
		lines = append(lines, line)
	}

	err = s.db.Transaction(func(tx *gorm.DB) error {
		for i, line := range lines {
			res := tx.Select("romanized", "romanized_source").
				Where("original = ? AND COALESCE(romanized_source, '') = ?", line.Original, previousSources[i]).
				Updates(&line)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				continue // edited meanwhile, the edit wins
			}
			resp.Lines = append(resp.Lines, toLineDTO(line))
		}
		return nil
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}
