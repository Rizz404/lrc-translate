package main

import (
	"path/filepath"
	"strings"
	"testing"

	appdb "lrc-translate/backend/internal/db"
)

func TestCorrectionsAreApprovedOnlyByCommand(t *testing.T) {
	dsn := filepath.Join(t.TempDir(), "db.sqlite")
	gdb, err := appdb.Open("sqlite", dsn)
	if err != nil {
		t.Fatal(err)
	}
	logs, err := appdb.OpenTranslationLogs(dsn)
	if err != nil {
		t.Fatal(err)
	}
	for _, db := range []interface{ Close() error }{must(gdb.DB()), must(logs.DB())} {
		t.Cleanup(func() { db.Close() })
	}

	gdb.Create(&appdb.Track{ID: "t1", Language: "ja", Lines: []appdb.Line{
		{ID: 1, Original: "one", Translation: "mine", Method: appdb.MethodManual, SuggestedTranslation: "ai", SuggestedMethod: appdb.MethodAI},
		{ID: 2, Original: "two", Translation: "ai", Method: appdb.MethodAI},
		{ID: 3, Original: "three", Translation: "same", Method: appdb.MethodManual, SuggestedTranslation: "same", SuggestedMethod: appdb.MethodAI},
		{ID: 4, Original: "four", Translation: "mine", Method: appdb.MethodManual, SuggestedTranslation: "web", SuggestedMethod: appdb.MethodScrape},
	}})
	logs.Create(&appdb.TranslationLog{TrackID: "t1", TargetLang: "id", LinesTranslated: 4})

	run := func(args ...string) (string, error) {
		var out strings.Builder
		err := corrections(gdb, logs, args, &out)
		return out.String(), err
	}
	count := func() (n int64) { logs.Model(&appdb.ApprovedCorrection{}).Count(&n); return n }

	out, err := run("list")
	if err != nil || !strings.Contains(out, "1  ja>id") || !strings.Contains(out, "1 waiting") || count() != 0 {
		t.Fatalf("list: %q %v, approved %d", out, err, count())
	}
	for _, id := range []string{"2", "3", "4", "x"} {
		if _, err := run("approve", id); err == nil {
			t.Errorf("approved line %s", id)
		}
	}
	if _, err := run("approve", "1"); err != nil || count() != 1 {
		t.Fatalf("approve: %v, approved %d", err, count())
	}

	// A later edit by a visitor does not change what was approved.
	gdb.Model(&appdb.Line{ID: 1}).Update("translation", "vandalised")
	if out, _ := run("approved"); !strings.Contains(out, `"mine"`) || strings.Contains(out, "vandalised") {
		t.Errorf("approved: %q", out)
	}
	if out, _ := run("list"); !strings.Contains(out, "0 waiting") {
		t.Errorf("list after approving: %q", out)
	}
	if _, err := run("remove", "1"); err != nil || count() != 0 {
		t.Errorf("remove: %v, approved %d", err, count())
	}

	// With two languages in the history, the owner says which.
	logs.Create(&appdb.TranslationLog{TrackID: "t1", TargetLang: "en", LinesTranslated: 4})
	if _, err := run("approve", "1"); err == nil {
		t.Error("guessed the language")
	}
	if _, err := run("approve", "-target", "en", "1"); err != nil || count() != 1 {
		t.Errorf("approve with -target: %v", err)
	}
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func TestApprovingSeveralCorrectionsIsAllOrNothing(t *testing.T) {
	dsn := filepath.Join(t.TempDir(), "db.sqlite")
	gdb, err := appdb.Open("sqlite", dsn)
	if err != nil {
		t.Fatal(err)
	}
	logs, err := appdb.OpenTranslationLogs(dsn)
	if err != nil {
		t.Fatal(err)
	}
	for _, db := range []interface{ Close() error }{must(gdb.DB()), must(logs.DB())} {
		t.Cleanup(func() { db.Close() })
	}
	gdb.Create(&appdb.Track{ID: "t1", Lines: []appdb.Line{
		{ID: 1, Original: "one", Translation: "mine", Method: appdb.MethodManual, SuggestedTranslation: "ai", SuggestedMethod: appdb.MethodAI},
	}})

	var out strings.Builder
	// The second line is not a correction, so the first one is not approved either.
	err = corrections(gdb, logs, []string{"approve", "-target", "id", "1", "99"}, &out)
	var count int64
	logs.Model(&appdb.ApprovedCorrection{}).Count(&count)
	if err == nil || count != 0 || strings.Contains(out.String(), "approved") {
		t.Errorf("err=%v approved=%d output=%q", err, count, out.String())
	}
}
