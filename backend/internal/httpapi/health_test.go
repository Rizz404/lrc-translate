package httpapi

import (
	"context"
	"database/sql"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	appdb "lrc-translate/backend/internal/db"
)

func TestHealthReadsTheMainDatabase(t *testing.T) {
	s := openTestServer(t, t.TempDir(), []Provider{{"a", "m", &fakeAI{}}})
	h := NewRouter(s, "", "")
	want := `{"status":"ok","translate_model":"m"}`
	if rec := request(h, "GET", "/api/health", ""); rec.Code != http.StatusOK || rec.Body.String() != want {
		t.Errorf("empty database: %d %s", rec.Code, rec.Body)
	}
	// The history database is optional.
	closeDB(s.logs)
	if rec := request(h, "GET", "/api/health", ""); rec.Code != http.StatusOK || rec.Body.String() != want {
		t.Errorf("without history: %d %s", rec.Code, rec.Body)
	}
}

func TestHealthFailsWhenTheMainDatabaseCannotBeRead(t *testing.T) {
	for name, breakIt := range map[string]func(*Server){
		"the table is gone":      func(s *Server) { s.db.Migrator().DropTable(&appdb.Line{}, &appdb.Track{}) },
		"the database is closed": func(s *Server) { closeDB(s.db) },
	} {
		t.Run(name, func(t *testing.T) {
			s := openTestServer(t, t.TempDir(), []Provider{{"a", "private-model", &fakeAI{}}})
			breakIt(s)
			rec := request(NewRouter(s, "", ""), "GET", "/api/health", "")
			// Nothing about the database, the query, or the setup.
			if rec.Code != http.StatusServiceUnavailable || rec.Body.String() != `{"status":"unavailable"}` {
				t.Errorf("%d %s", rec.Code, rec.Body)
			}
		})
	}
}

// lock takes the database away from everyone else, as a commit does.
func lock(t *testing.T, dir string) (release func()) {
	t.Helper()
	other, err := appdb.Open("sqlite", filepath.Join(dir, "test.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { closeDB(other) })
	pool, err := other.DB()
	if err != nil {
		t.Fatal(err)
	}
	var conn *sql.Conn
	if conn, err = pool.Conn(context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	exec := func(statement string) {
		if _, err := conn.ExecContext(context.Background(), statement); err != nil {
			t.Error(err)
		}
	}
	exec("BEGIN EXCLUSIVE")
	return func() { exec("COMMIT") }
}

func TestHealthWaitsOutABriefLock(t *testing.T) {
	dir := t.TempDir()
	h := NewRouter(openTestServer(t, dir, nil), "", "")
	release := lock(t, dir)
	done := make(chan struct{})
	go func() {
		defer close(done)
		time.Sleep(200 * time.Millisecond)
		release()
	}()
	if rec := request(h, "GET", "/api/health", ""); rec.Code != http.StatusOK {
		t.Errorf("%d %s", rec.Code, rec.Body)
	}
	<-done
}

func TestHealthGivesUpOnALockThatStays(t *testing.T) {
	dir := t.TempDir()
	h := NewRouter(openTestServer(t, dir, nil), "", "")
	defer lock(t, dir)()
	start := time.Now()
	rec := request(h, "GET", "/api/health", "")
	// The container's health check waits 3 seconds.
	if took := time.Since(start); rec.Code != http.StatusServiceUnavailable || took >= 3*time.Second {
		t.Errorf("%d after %v", rec.Code, took)
	}
}
