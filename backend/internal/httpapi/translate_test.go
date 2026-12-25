package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	appdb "lrc-translate/backend/internal/db"
	"lrc-translate/backend/internal/llmerr"
	"lrc-translate/backend/internal/llmprompt"
	"lrc-translate/backend/internal/romanize"
)

type fakeAI struct {
	err          error
	hook         func()
	calls        int
	gotLines     []string
	hints        llmprompt.Hints
	answer       string // what Complete returns
	prompt       string // what Complete was asked
	reviews      int
	reviewAnswer string
	reviewPrompt string
	reviewErr    error
	reviewHook   func()
	timeLeft     time.Duration // 0 when the call had no deadline
}

func (f *fakeAI) Translate(context.Context, string, string, string) (string, error) {
	return "AI", f.err
}

func (f *fakeAI) TranslateBatch(ctx context.Context, lines []string, _, _ string, hints llmprompt.Hints) ([]string, error) {
	f.calls++
	f.gotLines, f.hints = lines, hints
	if deadline, ok := ctx.Deadline(); ok {
		f.timeLeft = time.Until(deadline)
	}
	if f.hook != nil {
		f.hook()
	}
	if f.err != nil {
		return nil, f.err
	}
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = "AI " + l
	}
	return out, nil
}

func (f *fakeAI) Complete(_ context.Context, prompt string) (string, error) {
	if strings.Contains(prompt, "You REVIEW") {
		f.reviews++
		f.reviewPrompt = prompt
		if f.reviewHook != nil {
			f.reviewHook()
		}
		if f.reviewAnswer == "" {
			return "[]", f.reviewErr
		}
		return f.reviewAnswer, f.reviewErr
	}
	f.calls++
	f.prompt = prompt
	if f.hook != nil {
		f.hook()
	}
	return f.answer, f.err
}

func sleep() { time.Sleep(5 * time.Millisecond) }

// fastRetries shortens the wait between attempts and returns the undo.
func fastRetries() func() {
	d := retryDelay
	retryDelay = time.Millisecond
	return func() { retryDelay = d }
}

func newTestServer(t *testing.T, providers []Provider, lines ...appdb.Line) (*gorm.DB, http.Handler) {
	t.Helper()
	s := openTestServer(t, t.TempDir(), providers)
	if err := s.db.Create(&appdb.Track{ID: "t1", Title: "Song", Lines: lines}).Error; err != nil {
		t.Fatal(err)
	}
	return s.db, NewRouter(s, "", "")
}

// openTestServer opens both databases in dir, the way the app does at startup.
func openTestServer(t *testing.T, dir string, providers []Provider) *Server {
	t.Helper()
	gin.SetMode(gin.TestMode)
	dsn := filepath.Join(dir, "test.sqlite")
	gdb, err := appdb.Open("sqlite", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { closeDB(gdb) }) // Windows cannot remove an open file
	logs, err := appdb.OpenTranslationLogs(dsn)
	if err != nil {
		t.Log(err)
	} else {
		t.Cleanup(func() { closeDB(logs) })
	}
	return NewServer(gdb, logs, nil, providers, nil)
}

func closeDB(gdb *gorm.DB) {
	if sqlDB, err := gdb.DB(); err == nil {
		sqlDB.Close()
	}
}

func call[T any](t *testing.T, h http.Handler, method, path, body string, wantStatus int) T {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	if rec.Code != wantStatus {
		t.Fatalf("%s %s: status %d, want %d: %s", method, path, rec.Code, wantStatus, rec.Body)
	}
	var out T
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode %s: %v", rec.Body, err)
	}
	return out
}

// translate starts a translation of t1 and waits for it to finish.
func translate(t *testing.T, h http.Handler, body string) TranslateRunDTO {
	t.Helper()
	started := call[TranslateRunDTO](t, h, "POST", "/api/tracks/t1/translate", body, 202)
	return waitForRun(t, h, "t1", started.ID)
}

func waitForRun(t *testing.T, h http.Handler, trackID, runID string) TranslateRunDTO {
	t.Helper()
	for range 1000 {
		run := call[TranslateRunDTO](t, h, "GET", "/api/tracks/"+trackID+"/translate", "", 200)
		if run.ID != runID {
			t.Fatalf("got run %q, want %q", run.ID, runID)
		}
		if run.Status == "finished" && run.Review != reviewRunning {
			return run
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("the translation did not finish")
	return TranslateRunDTO{}
}

func TestTranslateFallsBackAndLogsTheRun(t *testing.T) {
	secret := "https://private-tunnel.example"
	local := &fakeAI{err: llmerr.Wrap(llmerr.Unavailable, errors.New("dial "+secret))}
	cloud := &fakeAI{}
	_, h := newTestServer(t, []Provider{{"local", "qwen", local}, {"gemini", "flash", cloud}},
		appdb.Line{Original: "hello"})

	resp := translate(t, h, `{"target_lang":"id","instructions":" more  poetic "}`)
	if len(resp.Lines) != 1 || resp.Lines[0].Translation != "AI hello" || resp.Lines[0].Method != "ai" || !resp.Lines[0].NeedsReview {
		t.Fatalf("unexpected response: %+v", resp)
	}
	if want := (llmprompt.Hints{Title: "Song", Instructions: "more poetic"}); !reflect.DeepEqual(cloud.hints, want) {
		t.Errorf("hints = %+v, want %+v", cloud.hints, want)
	}
	if local.timeLeft > DefaultTranslateTimeout/2 || cloud.timeLeft <= DefaultTranslateTimeout/2 {
		t.Errorf("the first provider gets half the time, the last all that is left: %v, %v", local.timeLeft, cloud.timeLeft)
	}

	logs := call[[]TranslationLogDTO](t, h, "GET", "/api/tracks/t1/translation-logs", "", 200)
	if len(logs) != 1 {
		t.Fatalf("got %d logs", len(logs))
	}
	l := logs[0]
	if l.Status != "success" || l.Model != "flash" || l.LinesTranslated != 1 || !slices.Equal(l.Attempts, []TranslationAttempt{{"qwen", "unavailable"}}) {
		t.Errorf("unexpected log: %+v", l)
	}
}

// onlyFails rejects the batch that contains text.
type onlyFails struct {
	fakeAI
	text string
}

func (f *onlyFails) TranslateBatch(ctx context.Context, lines []string, from, to string, hints llmprompt.Hints) ([]string, error) {
	if lines[0] == f.text {
		return nil, llmerr.Wrap(llmerr.BadResponse, errors.New("no"))
	}
	return f.fakeAI.TranslateBatch(ctx, lines, from, to, hints)
}

// Lines in two languages are two requests; the fallback used by one of them
// must show in the run, whichever request happens to go last.
func TestTranslationLogKeepsTheFallbackAcrossGroups(t *testing.T) {
	gdb, h := newTestServer(t,
		[]Provider{{"local", "qwen", &onlyFails{text: "scraped"}}, {"gemini", "flash", &fakeAI{}}},
		appdb.Line{LineIndex: 0, Original: "a", Translation: "scraped", TranslationLang: "en", Method: appdb.MethodScrape},
		appdb.Line{LineIndex: 1, Original: "b"})

	for range 8 { // group order is random
		gdb.Model(&appdb.Line{}).Where("id = 1").Updates(map[string]any{"translation": "scraped", "translation_lang": "en", "method": appdb.MethodScrape})
		translate(t, h, `{"target_lang":"id","source":"scrape"}`)
		logs := call[[]TranslationLogDTO](t, h, "GET", "/api/tracks/t1/translation-logs", "", 200)
		if l := logs[0]; l.Model != "flash" || len(l.Attempts) != 1 || l.Attempts[0].Model != "qwen" || l.Status != "success" {
			t.Fatalf("unexpected log: %+v", l)
		}
	}
}

func TestTranslateFailureIsReportedWithoutLeakingDetails(t *testing.T) {
	secret := "https://private-tunnel.example"
	ai := &fakeAI{err: llmerr.Wrap(llmerr.Auth, errors.New("401 from "+secret))}
	_, h := newTestServer(t, []Provider{{"local", "qwen", ai}}, appdb.Line{Original: "hello"})

	translate(t, h, `{"target_lang":"id"}`)
	raw := call[json.RawMessage](t, h, "GET", "/api/tracks/t1/translate", "", 200)
	rawLogs := call[json.RawMessage](t, h, "GET", "/api/tracks/t1/translation-logs", "", 200)
	for _, body := range []string{string(raw), string(rawLogs)} {
		if strings.Contains(body, secret) {
			t.Errorf("response leaks provider details: %s", body)
		}
		if !strings.Contains(body, `"auth"`) {
			t.Errorf("reason missing: %s", body)
		}
	}
	if !strings.Contains(string(rawLogs), `"status":"failed"`) {
		t.Errorf("run not logged as failed: %s", rawLogs)
	}
}

func TestTranslateWithoutProvider(t *testing.T) {
	_, h := newTestServer(t, nil, appdb.Line{Original: "hello"})
	resp := translate(t, h, `{"target_lang":"id"}`)
	if len(resp.Failed) != 1 || resp.Failed[0].Error != "not_configured" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestTranslateSkipsManualLines(t *testing.T) {
	ai := &fakeAI{}
	gdb, h := newTestServer(t, []Provider{{"gemini", "flash", ai}},
		appdb.Line{LineIndex: 0, Original: "a", Translation: "mine", Method: appdb.MethodManual},
		appdb.Line{LineIndex: 1, Original: "b", Method: appdb.MethodNone})

	resp := translate(t, h, `{"target_lang":"id"}`)
	if resp.SkippedManual != 1 || len(resp.Lines) != 1 || len(ai.gotLines) != 1 {
		t.Fatalf("unexpected response: %+v", resp)
	}
	var line appdb.Line
	gdb.First(&line, 1)
	if line.Translation != "mine" || line.Method != appdb.MethodManual {
		t.Errorf("manual line changed: %+v", line)
	}
}

func TestTranslateKeepsEditsMadeWhileRunning(t *testing.T) {
	ai := &fakeAI{}
	gdb, h := newTestServer(t, []Provider{{"gemini", "flash", ai}},
		appdb.Line{LineIndex: 0, Original: "typo"}, appdb.Line{LineIndex: 1, Original: "b", Timestamp: "[00:01.00]"})
	ai.hook = func() {
		call[LineDTO](t, h, "PUT", "/api/tracks/t1/lines/1", `{"original":"fixed","translation":"mine"}`, 200)
		call[LineDTO](t, h, "PUT", "/api/tracks/t1/lines/2", `{"timestamp":"[00:09.00]"}`, 200)
	}

	resp := translate(t, h, `{"target_lang":"id"}`)
	if resp.SkippedChanged != 1 || len(resp.Lines) != 1 {
		t.Fatalf("unexpected response: %+v", resp)
	}
	var edited, other appdb.Line
	gdb.First(&edited, 1)
	gdb.First(&other, 2)
	if edited.Original != "fixed" || edited.Translation != "mine" || edited.Method != appdb.MethodManual {
		t.Errorf("edit lost: %+v", edited)
	}
	if other.Timestamp != "[00:09.00]" || other.Translation != "AI b" {
		t.Errorf("unrelated edit lost: %+v", other)
	}
}

// Every handler that writes a line must leave alone what changed after it
// read that line.
func TestHandlersKeepEditsMadeAfterReading(t *testing.T) {
	romanizer, err := romanize.New()
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct{ name, method, path, body string }{
		{"update", "PUT", "/api/tracks/t1/lines/1", `{"needs_review":false}`},
		{"revert", "POST", "/api/tracks/t1/lines/1/revert", ""},
		{"reset", "POST", "/api/tracks/t1/reset", ""},
		{"clear", "POST", "/api/tracks/t1/translate/clear", ""},
		{"romanize", "POST", "/api/tracks/t1/romanize", ""},
		{"align", "POST", "/api/tracks/t1/align", `{"scrape_source_id":1}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gdb, _ := newTestServer(t, nil, appdb.Line{
				Original: "a", Translation: "old", Method: appdb.MethodAI, SuggestedMethod: appdb.MethodAI,
			})
			gdb.Create(&appdb.ScrapeSource{TrackID: "t1", RawText: "one"})
			edited := false
			gdb.Callback().Query().After("gorm:after_query").Register("test:edit", func(tx *gorm.DB) {
				if tx.Statement.Table != "lines" || edited {
					return
				}
				edited = true
				gdb.Exec("UPDATE lines SET timestamp = '[00:09.00]' WHERE id = 1")
			})

			h := NewRouter(NewServer(gdb, nil, nil, nil, romanizer), "", "")
			call[json.RawMessage](t, h, tc.method, tc.path, tc.body, 200)

			var line appdb.Line
			gdb.First(&line, 1)
			if !edited || line.Timestamp != "[00:09.00]" {
				t.Errorf("edit lost: %+v", line)
			}
			if (tc.name == "reset" || tc.name == "clear") &&
				(line.Translation != "" || line.Method != appdb.MethodNone || line.SuggestedMethod != "") {
				t.Errorf("not cleared: %+v", line)
			}
		})
	}
}

func TestTranslationLogsAreTrimmed(t *testing.T) {
	s := openTestServer(t, t.TempDir(), []Provider{{"gemini", "flash", &fakeAI{}}})
	s.db.Create(&appdb.Track{ID: "t1", Lines: []appdb.Line{{Original: "a"}}})
	h := NewRouter(s, "", "")
	for range maxTranslationLogs + 3 {
		translate(t, h, `{"target_lang":"id"}`)
	}
	var count int64
	s.logs.Model(&appdb.TranslationLog{}).Count(&count)
	if count != maxTranslationLogs {
		t.Errorf("kept %d logs, want %d", count, maxTranslationLogs)
	}
}

func TestTranslationLogsSurviveARestartAndGoWithTheTrack(t *testing.T) {
	dir := t.TempDir()
	providers := []Provider{{"gemini", "flash", &fakeAI{}}}
	first := openTestServer(t, dir, providers)
	first.db.Create(&appdb.Track{ID: "t1", Lines: []appdb.Line{{Original: "a"}}})
	translate(t, NewRouter(first, "", ""), `{"target_lang":"id"}`)
	closeDB(first.db)
	closeDB(first.logs)

	second := openTestServer(t, dir, providers)
	second.SetOwnerKey(testOwnerKey)
	h := NewRouter(second, "", "")
	if logs := call[[]TranslationLogDTO](t, h, "GET", "/api/tracks/t1/translation-logs", "", 200); len(logs) != 1 {
		t.Fatalf("got %d logs after reopening", len(logs))
	}
	rec := httptest.NewRecorder()
	del := httptest.NewRequest("DELETE", "/api/tracks/t1", nil)
	del.Header.Set(ownerKeyHeader, testOwnerKey)
	h.ServeHTTP(rec, del)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete: %d %s", rec.Code, rec.Body)
	}
	if logs := call[[]TranslationLogDTO](t, h, "GET", "/api/tracks/t1/translation-logs", "", 200); len(logs) != 0 {
		t.Errorf("history outlived its track: %+v", logs)
	}
}

func TestTranslateWorksWithoutHistory(t *testing.T) {
	broken := map[string]func(t *testing.T) *Server{
		"cannot be opened": func(t *testing.T) *Server {
			dir := t.TempDir()
			if err := os.Mkdir(filepath.Join(dir, "translation-logs.sqlite"), 0o755); err != nil {
				t.Fatal(err)
			}
			s := openTestServer(t, dir, []Provider{{"gemini", "flash", &fakeAI{}}})
			if s.logs != nil {
				t.Fatal("expected the history to be unavailable")
			}
			return s
		},
		"cannot be written": func(t *testing.T) *Server {
			s := openTestServer(t, t.TempDir(), []Provider{{"gemini", "flash", &fakeAI{}}})
			closeDB(s.logs)
			return s
		},
	}
	for name, open := range broken {
		t.Run(name, func(t *testing.T) {
			s := open(t)
			s.db.Create(&appdb.Track{ID: "t1", Lines: []appdb.Line{{Original: "a"}}})
			h := NewRouter(s, "", "")
			if resp := translate(t, h, `{"target_lang":"id"}`); len(resp.Lines) != 1 {
				t.Fatalf("unexpected response: %+v", resp)
			}
			if logs := call[[]TranslationLogDTO](t, h, "GET", "/api/tracks/t1/translation-logs", "", 200); len(logs) != 0 {
				t.Errorf("unexpected logs: %+v", logs)
			}
		})
	}
}

// hangingAI answers only when its time is up, with an unrelated reason code,
// as a client cut off while reading a response would.
type hangingAI struct{ fakeAI }

func (f *hangingAI) TranslateBatch(ctx context.Context, _ []string, _, _ string, _ llmprompt.Hints) ([]string, error) {
	<-ctx.Done()
	return nil, llmerr.Wrap(llmerr.BadResponse, ctx.Err())
}

func TestTranslateStopsAtTheRequestTimeLimit(t *testing.T) {
	cases := []struct {
		name       string
		providers  []Provider
		status     string
		translated int
	}{
		{"every provider hangs", []Provider{{"local", "qwen", &hangingAI{}}, {"gemini", "flash", &hangingAI{}}}, "failed", 0},
		{"the fallback answers", []Provider{{"local", "qwen", &hangingAI{}}, {"gemini", "flash", &fakeAI{}}}, "success", 2},
		{"one provider", []Provider{{"gemini", "flash", &hangingAI{}}}, "failed", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := openTestServer(t, t.TempDir(), tc.providers)
			// Room for a slow CI machine: the fallback gets only part of this.
			s.TranslateTimeout = 2 * time.Second
			// Two source languages, so two requests to the provider.
			s.db.Create(&appdb.Track{ID: "t1", Lines: []appdb.Line{
				{LineIndex: 0, Original: "a", Translation: "scraped", TranslationLang: "en", Method: appdb.MethodScrape},
				{LineIndex: 1, Original: "b"},
			}})
			h := NewRouter(s, "", "")

			start := time.Now()
			resp := translate(t, h, `{"target_lang":"id","source":"scrape"}`)
			if took := time.Since(start); took > 2*s.TranslateTimeout {
				t.Errorf("took %v", took)
			}
			if len(resp.Lines) != tc.translated || len(resp.Failed) != 2-tc.translated {
				t.Fatalf("unexpected response: %+v", resp)
			}
			for _, f := range resp.Failed {
				if f.Error != "timeout" {
					t.Errorf("reason = %q", f.Error)
				}
			}
			logs := call[[]TranslationLogDTO](t, h, "GET", "/api/tracks/t1/translation-logs", "", 200)
			if len(logs) != 1 || logs[0].Status != tc.status || logs[0].Attempts[0].Reason != "timeout" {
				t.Errorf("unexpected log: %+v", logs)
			}
		})
	}
}

func TestAlignSkipsManualLines(t *testing.T) {
	gdb, h := newTestServer(t, nil,
		appdb.Line{LineIndex: 0, Original: "a", Translation: "mine", Method: appdb.MethodManual},
		appdb.Line{LineIndex: 1, Original: "b"})
	gdb.Create(&appdb.ScrapeSource{TrackID: "t1", RawText: "one\ntwo"})

	resp := call[AlignTrackResponse](t, h, "POST", "/api/tracks/t1/align", `{"scrape_source_id":1}`, 200)
	if resp.SkippedManual != 1 || len(resp.Lines) != 1 || resp.Lines[0].Translation != "two" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestImportLRC(t *testing.T) {
	_, h := newTestServer(t, nil)
	track := call[TrackDTO](t, h, "POST", "/api/tracks/import-lrc",
		`{"lrc":"[ti:夜の歌]\n[ar:Someone]\n[00:01.00]こんにちは\n[00:02.50]world"}`, 201)
	if track.Title != "夜の歌" || track.Artist != "Someone" || track.Source != "manual" || track.Language != "ja" || len(track.Lines) != 2 {
		t.Fatalf("unexpected track: %+v", track)
	}
	if got := call[TrackDTO](t, h, "GET", "/api/tracks/"+track.ID, "", 200); len(got.Lines) != 2 {
		t.Errorf("track was not saved: %+v", got)
	}

	named := call[TrackDTO](t, h, "POST", "/api/tracks/import-lrc", `{"lrc":"[ti:Tag]\n[00:01.00]x","title":" Typed "}`, 201)
	if named.Title != "Typed" {
		t.Errorf("title = %q", named.Title)
	}
}

func TestImportLRCRejectsBadInput(t *testing.T) {
	_, h := newTestServer(t, nil)
	call[map[string]string](t, h, "POST", "/api/tracks/import-lrc", `{"lrc":"just words"}`, 422)
	call[map[string]string](t, h, "POST", "/api/tracks/import-lrc", `{"lrc":""}`, 400)
	many := strings.Repeat(`[00:01.00]x\n`, maxLRCLines+1)
	call[map[string]string](t, h, "POST", "/api/tracks/import-lrc", `{"lrc":"`+many+`"}`, 422)
	huge := strings.Repeat("x", maxLRCBytes+1)
	call[map[string]string](t, h, "POST", "/api/tracks/import-lrc", `{"lrc":"`+huge+`"}`, 413)
	call[map[string]string](t, h, "POST", "/api/tracks/import-lrc", `{"lrc":"`+huge+huge+`"}`, 413)

	// Escaping makes the body bigger than the text, which must still fit.
	atLimit := "[00:01.00]" + strings.Repeat(`\"`, maxLRCBytes-10)
	call[TrackDTO](t, h, "POST", "/api/tracks/import-lrc", `{"lrc":"`+atLimit+`"}`, 201)
}
