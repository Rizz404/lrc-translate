package db

import (
	"fmt"
	"log"
	"path/filepath"
	"strings"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Open connects to the database using the driver named by cfgDriver and
// returns a ready-to-use *gorm.DB with the schema migrated.
//
// Only "sqlite" is wired up today (via the pure-Go glebarez/sqlite driver,
// which needs no C compiler). Switching to Postgres/MySQL later means adding
// a case here for gorm.io/driver/postgres or gorm.io/driver/mysql — models
// and query code elsewhere do not change.
func Open(cfgDriver, dsn string) (*gorm.DB, error) {
	var dialector gorm.Dialector

	switch cfgDriver {
	case "sqlite", "":
		dialector = sqlite.Open(dsn)
	default:
		return nil, fmt.Errorf("unsupported DB_DRIVER %q (only \"sqlite\" is wired up so far)", cfgDriver)
	}

	gdb, err := open(dialector)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	if err := gdb.AutoMigrate(
		&Track{},
		&Line{},
		&TranslationCache{},
		&ScrapeSource{},
	); err != nil {
		return nil, fmt.Errorf("automigrate: %w", err)
	}

	// The app still works with the old times, so a failure does not stop it.
	// Only counts are logged, never the lines.
	switch repaired, unreadable, err := repairLineTimes(gdb); {
	case err != nil:
		log.Printf("WARNING: line times could not be checked: %v", err)
	case repaired > 0 || unreadable > 0:
		log.Printf("line times: %d repaired, %d with a timestamp that cannot be read", repaired, unreadable)
	}

	return gdb, nil
}

// translationLogFile sits next to the main database.
const translationLogFile = "translation-logs.sqlite"

// OpenTranslationLogs opens the second database: the run history and other data
// about AI results. It has its own file so the schema of the main database
// stays as it is, see docs/decisions.md (ADR-020).
func OpenTranslationLogs(dsn string) (*gorm.DB, error) {
	path, _, _ := strings.Cut(strings.TrimPrefix(dsn, "file:"), "?")
	gdb, err := open(sqlite.Open(filepath.Join(filepath.Dir(path), translationLogFile)))
	if err != nil {
		return nil, fmt.Errorf("open translation logs: %w", err)
	}
	// Runs finish side by side; one connection makes their writes queue up
	// instead of failing with "database is locked".
	if sqlDB, err := gdb.DB(); err == nil {
		sqlDB.SetMaxOpenConns(1)
	}
	if err := gdb.AutoMigrate(&TranslationLog{}, &LineReview{}, &ApprovedCorrection{}, &AIUsage{}, &AIQuota{}, &AIQuotaSalt{}); err != nil {
		if sqlDB, dbErr := gdb.DB(); dbErr == nil {
			sqlDB.Close()
		}
		return nil, fmt.Errorf("automigrate translation logs: %w", err)
	}
	return gdb, nil
}

func open(dialector gorm.Dialector) (*gorm.DB, error) {
	return gorm.Open(dialector, &gorm.Config{
		// Parameterized: a slow or failed query must not log lyrics.
		Logger: logger.New(log.Default(), logger.Config{
			SlowThreshold:        200 * time.Millisecond,
			LogLevel:             logger.Warn,
			ParameterizedQueries: true,
		}),
	})
}
