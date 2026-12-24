package httpapi

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"lrc-translate/backend/internal/aiusage"
	appdb "lrc-translate/backend/internal/db"
)

const dayFormat = "2006-01-02"

// recordUsage adds one request to today's totals of the model. Best effort:
// monitoring must not get in the way of the job.
func (s *Server) recordUsage(model string, failed, fallback bool, took time.Duration, total aiusage.Total) {
	if s.logs == nil {
		return
	}
	row := appdb.AIUsage{Day: time.Now().UTC().Format(dayFormat), Model: model, Requests: 1, DurationMs: took.Milliseconds()}
	if failed {
		row.Failures = 1
	}
	if fallback {
		row.Fallbacks = 1
	}
	if total.TokensKnown {
		row.TokenRequests, row.InputTokens, row.OutputTokens = 1, total.Input, total.Output
	}
	if total.CostKnown {
		row.CostRequests, row.Cost = 1, total.Cost
	}

	sums := map[string]any{}
	for _, column := range []string{"requests", "failures", "fallbacks", "duration_ms",
		"token_requests", "input_tokens", "output_tokens", "cost_requests", "cost"} {
		sums[column] = gorm.Expr(column + " + excluded." + column)
	}
	if err := s.logs.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "day"}, {Name: "model"}},
		DoUpdates: clause.Assignments(sums),
	}).Create(&row).Error; err != nil {
		log.Printf("ai usage: failed to record: %v", err)
	}
}

// GET /api/ai-stats?days=7|30|all
// Public totals per model and per day, and nothing about any song (ADR-024).
func (s *Server) handleAIStats(c *gin.Context) {
	since := ""
	switch c.DefaultQuery("days", "30") {
	case "7":
		since = time.Now().UTC().AddDate(0, 0, -6).Format(dayFormat)
	case "30":
		since = time.Now().UTC().AddDate(0, 0, -29).Format(dayFormat)
	case "all":
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "days must be 7, 30, or all"})
		return
	}

	var rows []appdb.AIUsage
	if s.logs != nil {
		if err := s.logs.Where("day >= ?", since).Order("day desc, model asc").Find(&rows).Error; err != nil {
			log.Printf("ai usage: failed to read: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "the figures can't be read"})
			return
		}
	}

	resp := AIStatsResponse{Models: []UsageDTO{}, Days: []UsageDTO{}}
	index := map[string]int{}
	for _, r := range rows {
		day := toUsageDTO(r)
		resp.Days = append(resp.Days, day)
		i, ok := index[r.Model]
		if !ok {
			i = len(resp.Models)
			index[r.Model] = i
			resp.Models = append(resp.Models, UsageDTO{Model: r.Model})
		}
		resp.Models[i].add(day)
	}
	c.JSON(http.StatusOK, resp)
}

func toUsageDTO(r appdb.AIUsage) UsageDTO {
	return UsageDTO{
		Day: r.Day, Model: r.Model, Requests: r.Requests, Failures: r.Failures, Fallbacks: r.Fallbacks,
		DurationMs: r.DurationMs, TokenRequests: r.TokenRequests, InputTokens: r.InputTokens,
		OutputTokens: r.OutputTokens, CostRequests: r.CostRequests, Cost: r.Cost,
	}
}

func (u *UsageDTO) add(o UsageDTO) {
	u.Requests += o.Requests
	u.Failures += o.Failures
	u.Fallbacks += o.Fallbacks
	u.DurationMs += o.DurationMs
	u.TokenRequests += o.TokenRequests
	u.InputTokens += o.InputTokens
	u.OutputTokens += o.OutputTokens
	u.CostRequests += o.CostRequests
	u.Cost += o.Cost
}
