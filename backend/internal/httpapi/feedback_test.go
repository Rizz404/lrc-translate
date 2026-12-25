package httpapi

import (
	"testing"

	appdb "lrc-translate/backend/internal/db"
)

func TestRevertingToAnEmptyLineAsksForNoReview(t *testing.T) {
	_, h := newTestServer(t, nil,
		appdb.Line{LineIndex: 0, Original: "a"},
		appdb.Line{LineIndex: 1, Original: "b", Translation: "ai", Method: appdb.MethodAI})

	for id, want := range map[string]struct {
		translation string
		method      string
		needsReview bool
	}{
		"1": {"", "none", false},
		// Machine text that comes back is unchecked again (ADR-011).
		"2": {"ai", "ai", true},
	} {
		path := "/api/tracks/t1/lines/" + id
		call[LineDTO](t, h, "PUT", path, `{"translation":"mine"}`, 200)
		got := call[LineDTO](t, h, "POST", path+"/revert", "", 200)
		if got.Translation != want.translation || got.Method != want.method || got.NeedsReview != want.needsReview {
			t.Errorf("line %s: %+v", id, got)
		}
	}
}

func TestAFailedAutomaticSearchSaysSo(t *testing.T) {
	gdb, h := newTestServer(t, nil, appdb.Line{Original: "a"})
	// Without a title or artist there is nothing to search for, so no site is asked.
	gdb.Create(&appdb.Track{ID: "t2"})

	got := call[map[string]string](t, h, "POST", "/api/tracks/t2/scrape", "", 404)
	if got["reason"] != "no_page_found" {
		t.Errorf("the editor would say the song was deleted: %v", got)
	}
	// A track that really is gone is still reported as that.
	if got := call[map[string]string](t, h, "POST", "/api/tracks/gone/scrape", "", 404); got["reason"] != "" {
		t.Errorf("missing track: %v", got)
	}
}
