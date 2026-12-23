package db

import (
	"bytes"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
