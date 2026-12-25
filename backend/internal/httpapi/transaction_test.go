package httpapi

import (
	"encoding/json"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	appdb "lrc-translate/backend/internal/db"
	"lrc-translate/backend/internal/romanize"
)

// songWithTwoLines has something for every bulk action to change.
func songWithTwoLines(t *testing.T) (*Server, *gorm.DB) {
	t.Helper()
	romanizer, err := romanize.New()
	if err != nil {
		t.Fatal(err)
	}
	s := openTestServer(t, t.TempDir(), []Provider{{"a", "m", &fakeAI{}}})
	s.romanizer = romanizer
	line := func(i int, original string) appdb.Line {
		return appdb.Line{LineIndex: i, Original: original, Translation: "old", Romanized: "lama",
			RomanizedSource: "internal", Method: appdb.MethodAI, NeedsReview: true}
	}
	if err := s.db.Create(&appdb.Track{ID: "t1", Lines: []appdb.Line{line(0, "ひと"), line(1, "ふた")}}).Error; err != nil {
		t.Fatal(err)
	}
	s.db.Create(&appdb.ScrapeSource{TrackID: "t1", RawText: "one\ntwo"})
	return s, s.db
}

func allLines(t *testing.T, gdb *gorm.DB) string {
	t.Helper()
	var lines []appdb.Line
	gdb.Order("id").Find(&lines)
	for i := range lines {
		lines[i].UpdatedAt, lines[i].CreatedAt = lines[0].CreatedAt, lines[0].CreatedAt
	}
	out, _ := json.Marshal(lines)
	return string(out)
}

func TestBulkChangesAreAllOrNothing(t *testing.T) {
	for name, tt := range map[string]struct{ path, body string }{
		"reset":        {"/api/tracks/t1/reset", ""},
		"clear":        {"/api/tracks/t1/translate/clear", ""},
		"romanize":     {"/api/tracks/t1/romanize", ""},
		"align":        {"/api/tracks/t1/align", `{"scrape_source_id":1,"language":"en"}`},
		"ai reference": {"/disabled/t1", `{"target_lang":"id"}`},
	} {
		t.Run(name, func(t *testing.T) {
			s, gdb := songWithTwoLines(t)
			h := NewRouter(s, "", "")
			h.POST("/disabled/:id", gin.HandlerFunc(s.handleGetAIReference)) // see ADR-008
			before := allLines(t, gdb)
			// The second line cannot be written.
			gdb.Exec("CREATE TRIGGER fail BEFORE UPDATE ON lines WHEN OLD.id = 2 BEGIN SELECT RAISE(ABORT, 'boom'); END")

			if rec := request(h, "POST", tt.path, tt.body); rec.Code != 500 {
				t.Fatalf("status %d: %s", rec.Code, rec.Body)
			}
			if after := allLines(t, gdb); after != before {
				t.Errorf("half changed:\n%s", after)
			}
			var source appdb.ScrapeSource
			gdb.First(&source)
			if source.Language != "" {
				t.Errorf("the source was changed: %q", source.Language)
			}
		})
	}
}

func TestDeletingATrackIsAllOrNothing(t *testing.T) {
	s, gdb := songWithTwoLines(t)
	s.SetOwnerKey(testOwnerKey)
	before := allLines(t, gdb)
	gdb.Exec("CREATE TRIGGER fail BEFORE DELETE ON tracks BEGIN SELECT RAISE(ABORT, 'boom'); END")

	rec := request(NewRouter(s, "", ""), "DELETE", "/api/tracks/t1", "", ownerKeyHeader, testOwnerKey)
	if rec.Code != 500 || allLines(t, gdb) != before {
		t.Errorf("status %d, lines %s", rec.Code, allLines(t, gdb))
	}
}

func TestResetAndClearKeepAnEditMadeAfterReading(t *testing.T) {
	const translated = "translation = 'mine', method = 'manual'"
	for name, tt := range map[string]struct{ path, edit string }{
		"reset":             {"/api/tracks/t1/reset", translated},
		"reset, new romaji": {"/api/tracks/t1/reset", "romanized = 'mine', romanized_source = 'manual'"},
		"clear":             {"/api/tracks/t1/translate/clear", translated},
	} {
		t.Run(name, func(t *testing.T) {
			s, gdb := songWithTwoLines(t)
			edited := false
			gdb.Callback().Query().After("gorm:after_query").Register("test:edit", func(tx *gorm.DB) {
				if tx.Statement.Table != "lines" || edited {
					return
				}
				edited = true
				gdb.Exec("UPDATE lines SET " + tt.edit + " WHERE id = 1")
			})

			rec := request(NewRouter(s, "", ""), "POST", tt.path, "")
			var resp struct{ Lines []LineDTO }
			if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || rec.Code != 200 {
				t.Fatalf("status %d: %s", rec.Code, rec.Body)
			}
			var lines []appdb.Line
			gdb.Order("id").Find(&lines)
			if lines[0].Translation != "mine" && lines[0].Romanized != "mine" {
				t.Errorf("edit lost: %+v", lines[0])
			}
			if lines[1].Translation != "" || lines[1].Method != appdb.MethodNone {
				t.Errorf("the other line was not cleared: %+v", lines[1])
			}
			// What is answered is what is stored.
			for _, l := range resp.Lines {
				if l.Translation != lines[l.ID-1].Translation || l.Romanized != lines[l.ID-1].Romanized {
					t.Errorf("answered %+v, stored %+v", l, lines[l.ID-1])
				}
			}
		})
	}
}
