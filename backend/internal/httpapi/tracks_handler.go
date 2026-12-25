package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"

	appdb "lrc-translate/backend/internal/db"
	"lrc-translate/backend/internal/lrc"
)

// POST /api/tracks/import { lrclib_id }
// Fetches the track + synced lyrics from LRCLIB, parses the LRC, and
// persists a new Track with its Lines.
func (s *Server) handleImportTrack(c *gin.Context) {
	var req ImportTrackRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	remote, err := s.lrclib.GetByID(c.Request.Context(), req.LrclibID)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to fetch track from LRCLIB: " + err.Error()})
		return
	}
	if remote.SyncedLyrics == "" {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "this track has no synced (timestamped) lyrics on LRCLIB"})
		return
	}

	parsedLines, err := lrc.Parse(remote.SyncedLyrics)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "failed to parse synced lyrics: " + err.Error()})
		return
	}

	s.createTrack(c, appdb.Track{
		LrclibID:     strconv.FormatInt(remote.ID, 10),
		Title:        remote.TrackName,
		Artist:       remote.ArtistName,
		Album:        remote.AlbumName,
		DurationMs:   int64(remote.Duration * 1000),
		Source:       appdb.SourceLRCLIB,
		RawSyncedLrc: remote.SyncedLyrics,
	}, parsedLines)
}

const (
	maxLRCBytes = 200 << 10
	// maxLRCLines keeps a whole song within one AI response.
	maxLRCLines = 500
)

// untitled stands in for a title nobody gave.
const untitled = "Untitled"

// POST /api/tracks/import-lrc { lrc, title?, artist? }
// Creates a track from LRC text the user already has.
func (s *Server) handleImportLRC(c *gin.Context) {
	// Twice the text limit, because JSON escaping makes the body larger.
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 2*maxLRCBytes)
	var req ImportLRCRequest
	err := c.ShouldBindJSON(&req)
	var bodyTooLarge *http.MaxBytesError
	if errors.As(err, &bodyTooLarge) || len(req.LRC) > maxLRCBytes {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "the LRC text is too large (limit 200 KB)"})
		return
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	parsedLines, err := lrc.Parse(req.LRC)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "failed to parse LRC: " + err.Error()})
		return
	}
	if len(parsedLines) == 0 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "no timestamped lines found, expected lines like [00:12.34]text"})
		return
	}
	if len(parsedLines) > maxLRCLines {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "too many lines (limit 500)"})
		return
	}

	meta := lrc.ParseMeta(req.LRC)
	track := appdb.Track{
		Title:        strings.TrimSpace(req.Title),
		Artist:       strings.TrimSpace(req.Artist),
		Album:        meta.Album,
		Source:       appdb.SourceManual,
		RawSyncedLrc: req.LRC,
	}
	if track.Title == "" {
		track.Title = meta.Title
	}
	if track.Title == "" {
		track.Title = untitled
	}
	if track.Artist == "" {
		track.Artist = meta.Artist
	}
	s.createTrack(c, track, parsedLines)
}

// createTrack saves track with a new ID and the given lines, and responds
// with the result.
func (s *Server) createTrack(c *gin.Context, track appdb.Track, parsedLines []lrc.Line) {
	track.ID = uuid.NewString()
	track.Language = detectLanguage(parsedLines)
	track.Lines = make([]appdb.Line, len(parsedLines))
	for i, pl := range parsedLines {
		track.Lines[i] = appdb.Line{
			TrackID:   track.ID,
			LineIndex: i,
			TimeMs:    pl.TimeMs,
			Timestamp: pl.Timestamp,
			Original:  pl.Text,
			Method:    appdb.MethodNone,
		}
	}

	if err := s.db.Create(&track).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save track: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, toTrackDTO(track))
}

// GET /api/tracks
func (s *Server) handleListTracks(c *gin.Context) {
	var tracks []appdb.Track
	if err := s.db.Order("created_at desc").Find(&tracks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	out := make([]TrackSummaryDTO, len(tracks))
	for i, t := range tracks {
		out[i] = TrackSummaryDTO{
			ID:         t.ID,
			Title:      t.Title,
			Artist:     t.Artist,
			Album:      t.Album,
			DurationMs: t.DurationMs,
			Language:   t.Language,
			Source:     string(t.Source),
		}
	}
	c.JSON(http.StatusOK, out)
}

// GET /api/tracks/:id
func (s *Server) handleGetTrack(c *gin.Context) {
	track, err := s.loadTrack(c.Param("id"))
	if err != nil {
		respondTrackLookupError(c, err)
		return
	}
	dto := toTrackDTO(*track)
	s.attachReviews(track.ID, dto.Lines)
	c.JSON(http.StatusOK, dto)
}

// PUT /api/tracks/:id
func (s *Server) handleUpdateTrack(c *gin.Context) {
	track, err := s.loadTrack(c.Param("id"))
	if err != nil {
		respondTrackLookupError(c, err)
		return
	}

	var req UpdateTrackRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Title != nil {
		track.Title = *req.Title
	}
	if req.Artist != nil {
		track.Artist = *req.Artist
	}
	if req.Album != nil {
		track.Album = *req.Album
	}
	if req.Language != nil {
		track.Language = *req.Language
	}

	if err := s.db.Save(track).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, toTrackDTO(*track))
}

// DELETE /api/tracks/:id
func (s *Server) handleDeleteTrack(c *gin.Context) {
	track, err := s.loadTrack(c.Param("id"))
	if err != nil {
		respondTrackLookupError(c, err)
		return
	}
	if err := s.db.Select("Lines").Delete(track).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	s.deleteTranslationLogs(track.ID)
	c.Status(http.StatusNoContent)
}

// PUT /api/tracks/:id/lines/:lineId
// Manual edits to a line. Editing the translation also takes the suggested_*
// snapshot and sets method to "manual", see UpdateLineRequest.
func (s *Server) handleUpdateLine(c *gin.Context) {
	trackID := c.Param("id")

	var line appdb.Line
	if err := s.db.Where("id = ? AND track_id = ?", c.Param("lineId"), trackID).First(&line).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "line not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var req UpdateLineRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var timestamp string
	var timeMs int64
	if req.Timestamp != nil {
		var ok bool
		if timestamp, timeMs, ok = lrc.ParseTimestamp(*req.Timestamp); !ok {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":  "the timestamp must look like [01:23.45]",
				"reason": "invalid_timestamp",
			})
			return
		}
	}

	// Only the columns this request changes are written, so a translation that
	// finishes at the same moment is not overwritten with the older copy.
	var changed []string
	if req.Original != nil {
		line.Original = *req.Original
		changed = append(changed, "original")
	}
	if req.Romanized != nil {
		line.Romanized = *req.Romanized
		line.RomanizedSource = "manual"
		changed = append(changed, "romanized", "romanized_source")
	}
	if req.Timestamp != nil {
		line.Timestamp, line.TimeMs = timestamp, timeMs
		changed = append(changed, "timestamp", "time_ms")
	}
	if req.Translation != nil {
		// Snapshot the last auto-generated suggestion before overwriting it,
		// so the user can revert. Only snapshot once: if the line is already
		// "manual", the existing Suggested* still points at the original
		// mt/scrape/ai suggestion and must not be clobbered by this edit.
		if line.Method != appdb.MethodManual {
			line.SuggestedTranslation = line.Translation
			line.SuggestedMethod = line.Method
			line.SuggestedTranslationLang = line.TranslationLang
		}
		line.Translation = *req.Translation
		line.Method = appdb.MethodManual
		line.TranslationLang = "" // no longer attributable to a scrape source
		// A human just looked at and fixed this line, which is exactly what
		// needs_review was asking for — see handleTranslateTrack and
		// handleAlignTrack for where it gets set true.
		line.NeedsReview = false
		changed = append(changed, "translation", "method", "translation_lang", "needs_review",
			"suggested_translation", "suggested_method", "suggested_translation_lang")
	}
	if req.NeedsReview != nil {
		line.NeedsReview = *req.NeedsReview
		changed = append(changed, "needs_review")
	}

	if len(changed) > 0 {
		if err := s.db.Select(changed).Updates(&line).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}
	var saved appdb.Line
	if err := s.db.First(&saved, line.ID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, toLineDTO(saved))
}

func (s *Server) loadTrack(id string) (*appdb.Track, error) {
	var track appdb.Track
	err := s.db.Preload("Lines", func(db *gorm.DB) *gorm.DB {
		return db.Order("line_index asc")
	}).First(&track, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &track, nil
}

func respondTrackLookupError(c *gin.Context, err error) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "track not found"})
		return
	}
	c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
}

func toTrackDTO(t appdb.Track) TrackDTO {
	lines := make([]LineDTO, len(t.Lines))
	for i, l := range t.Lines {
		lines[i] = toLineDTO(l)
	}
	return TrackDTO{
		ID:         t.ID,
		LrclibID:   t.LrclibID,
		Title:      t.Title,
		Artist:     t.Artist,
		Album:      t.Album,
		DurationMs: t.DurationMs,
		Language:   t.Language,
		Source:     string(t.Source),
		Lines:      lines,
	}
}

func toLineDTO(l appdb.Line) LineDTO {
	dto := LineDTO{
		ID:              l.ID,
		LineIndex:       l.LineIndex,
		TimeMs:          l.TimeMs,
		Timestamp:       l.Timestamp,
		Original:        l.Original,
		Romanized:       l.Romanized,
		RomanizedSource: l.RomanizedSource,
		Translation:     l.Translation,
		TranslationLang: l.TranslationLang,
		Method:          string(l.Method),
		NeedsReview:     l.NeedsReview,
	}
	if l.ScrapeContext != "" {
		var ctx LineScrapeContextsDTO
		// A decode failure here means stored JSON we can no longer parse
		// (shouldn't happen — this app is the only writer) — surfacing it
		// as a missing context is harmless (same as never having one), so
		// it's ignored rather than failing the whole line/track fetch over
		// what's purely a "nice to have" review aid.
		if err := json.Unmarshal([]byte(l.ScrapeContext), &ctx); err == nil {
			dto.ScrapeContext = &ctx
		}
	}
	return dto
}

// minKanaShare is the part of the kana and Han characters that must be kana.
// Japanese writes far more; Chinese lyrics have at most a decorative few.
const minKanaShare = 0.1

// detectLanguage makes a best-effort guess ("ja" or "") from the whole song,
// so lines of kanji alone are recognised with the rest. Han characters are also
// Chinese, so only kana count as Japanese. It decides whether to offer
// "Romanize" — it is not a general-purpose language detector.
func detectLanguage(lines []lrc.Line) string {
	kana, han := 0, 0
	for _, l := range lines {
		for _, r := range l.Text {
			switch {
			// The scripts leave out "・" and "ー", which Chinese text uses too.
			case unicode.In(r, unicode.Hiragana, unicode.Katakana):
				kana++
			case unicode.Is(unicode.Han, r):
				han++
			}
		}
	}
	if kana > 0 && float64(kana) >= minKanaShare*float64(kana+han) {
		return "ja"
	}
	return ""
}
