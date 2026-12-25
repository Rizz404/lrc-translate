package db

import (
	"gorm.io/gorm"

	"lrc-translate/backend/internal/lrc"
)

// repairLineTimes brings time_ms back in step with timestamp, which is what a
// person sees and edits (docs/decisions.md, ADR-031). A timestamp that cannot
// be read is left alone and counted. It changes nothing the second time.
func repairLineTimes(gdb *gorm.DB) (repaired, unreadable int, err error) {
	var lines []Line
	if err := gdb.Select("id", "time_ms", "timestamp").Find(&lines).Error; err != nil {
		return 0, 0, err
	}
	err = gdb.Transaction(func(tx *gorm.DB) error {
		for _, l := range lines {
			timestamp, timeMs, ok := lrc.ParseTimestamp(l.Timestamp)
			if !ok {
				unreadable++
				continue
			}
			if timestamp == l.Timestamp && timeMs == l.TimeMs {
				continue
			}
			// Only if not edited since it was read. UpdateColumns leaves
			// updated_at, which says when a person last touched the line.
			res := tx.Model(&Line{}).Where("id = ? AND timestamp = ?", l.ID, l.Timestamp).
				UpdateColumns(map[string]any{"timestamp": timestamp, "time_ms": timeMs})
			if res.Error != nil {
				return res.Error
			}
			repaired += int(res.RowsAffected)
		}
		return nil
	})
	if err != nil {
		return 0, unreadable, err
	}
	return repaired, unreadable, nil
}
