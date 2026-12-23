package db

import (
	"bytes"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// testdata/main-schema.sql is the schema of the release before translation
// history was added. The production deploy refuses a release that changes it,
// so change the file only together with a planned database migration.
func TestMainSchemaIsUnchanged(t *testing.T) {
	dsn := filepath.Join(t.TempDir(), "db.sqlite")
	gdb, err := Open("sqlite", dsn)
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := gdb.DB()
	defer sqlDB.Close()

	logs, err := OpenTranslationLogs(dsn)
	if err != nil {
		t.Fatal(err)
	}
	logsDB, _ := logs.DB()
	defer logsDB.Close()

	var statements []string
	gdb.Raw("SELECT sql FROM sqlite_master WHERE name NOT LIKE 'sqlite_%' AND sql IS NOT NULL ORDER BY type, name").Scan(&statements)
	want, err := os.ReadFile("testdata/main-schema.sql")
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(statements, "\n") + "\n"; got != strings.ReplaceAll(string(want), "\r\n", "\n") {
		t.Errorf("main database schema changed:\n%s", got)
	}
	if !logs.Migrator().HasTable(&TranslationLog{}) {
		t.Error("translation logs have no table")
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(dsn), translationLogFile)); err != nil {
		t.Errorf("translation log file is not next to the database: %v", err)
	}
}

func TestFailedQueriesDoNotLogValues(t *testing.T) {
	var out bytes.Buffer
	log.SetOutput(&out)
	defer log.SetOutput(os.Stderr)

	gdb, err := Open("sqlite", filepath.Join(t.TempDir(), "test.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := gdb.DB()
	defer sqlDB.Close()

	gdb.Exec("UPDATE missing_table SET original = ?", "a private lyric")

	if !strings.Contains(out.String(), "missing_table") {
		t.Fatalf("the failure was not logged: %q", out.String())
	}
	if strings.Contains(out.String(), "a private lyric") {
		t.Errorf("log contains the value: %s", out.String())
	}
}
