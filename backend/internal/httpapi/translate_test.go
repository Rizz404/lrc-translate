package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	appdb "lrc-translate/backend/internal/db"
	"lrc-translate/backend/internal/llmerr"
)

type fakeAI struct {
	err          error
	hook         func()
	calls        int
	gotLines     []string
	instructions string
}

func (f *fakeAI) Translate(context.Context, string, string, string) (string, error) {
	return "AI", f.err
}

func (f *fakeAI) TranslateBatch(_ context.Context, lines []string, _, _, instructions string) ([]string, error) {
	f.calls++
	f.gotLines, f.instructions = lines, instructions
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

func newTestServer(t *testing.T, providers []Provider, lines ...appdb.Line) (*gorm.DB, http.Handler) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	gdb, err := appdb.Open("sqlite", filepath.Join(t.TempDir(), "test.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := gdb.DB()
	t.Cleanup(func() { sqlDB.Close() })
	if err := gdb.Create(&appdb.Track{ID: "t1", Title: "Song", Lines: lines}).Error; err != nil {
		t.Fatal(err)
	}
	return gdb, NewRouter(NewServer(gdb, nil, providers, nil), "", "")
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

func TestTranslateFallsBackAndLogsTheRun(t *testing.T) {
	secret := "https://private-tunnel.example"
	local := &fakeAI{err: llmerr.Wrap(llmerr.Unavailable, errors.New("dial "+secret))}
	cloud := &fakeAI{}
	_, h := newTestServer(t, []Provider{{"localllm", "qwen", local}, {"gemini", "flash", cloud}},
		appdb.Line{Original: "hello"})

	resp := call[TranslateResponse](t, h, "POST", "/api/tracks/t1/translate", `{"target_lang":"id","instructions":" more  poetic "}`, 200)
	if len(resp.Lines) != 1 || resp.Lines[0].Translation != "AI hello" || resp.Lines[0].Method != "ai" || !resp.Lines[0].NeedsReview {
		t.Fatalf("unexpected response: %+v", resp)
	}
	if cloud.instructions != "more poetic" {
		t.Errorf("instructions = %q", cloud.instructions)
	}

	logs := call[[]TranslationLogDTO](t, h, "GET", "/api/tracks/t1/translation-logs", "", 200)
	if len(logs) != 1 {
		t.Fatalf("got %d logs", len(logs))
	}
	l := logs[0]
	if l.Status != "success" || l.Model != "flash" || l.FallbackFrom != "qwen" || l.Reason != "unavailable" || l.LinesTranslated != 1 {
		t.Errorf("unexpected log: %+v", l)
	}
}

func TestTranslateFailureIsReportedWithoutLeakingDetails(t *testing.T) {
	secret := "https://private-tunnel.example"
	ai := &fakeAI{err: llmerr.Wrap(llmerr.Auth, errors.New("401 from "+secret))}
	_, h := newTestServer(t, []Provider{{"localllm", "qwen", ai}}, appdb.Line{Original: "hello"})

	raw := call[json.RawMessage](t, h, "POST", "/api/tracks/t1/translate", `{"target_lang":"id"}`, 200)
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
	resp := call[TranslateResponse](t, h, "POST", "/api/tracks/t1/translate", `{"target_lang":"id"}`, 200)
	if len(resp.Failed) != 1 || resp.Failed[0].Error != "not_configured" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestTranslateSkipsManualLines(t *testing.T) {
	ai := &fakeAI{}
	gdb, h := newTestServer(t, []Provider{{"gemini", "flash", ai}},
		appdb.Line{LineIndex: 0, Original: "a", Translation: "mine", Method: appdb.MethodManual},
		appdb.Line{LineIndex: 1, Original: "b", Method: appdb.MethodNone})

	resp := call[TranslateResponse](t, h, "POST", "/api/tracks/t1/translate", `{"target_lang":"id"}`, 200)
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

	resp := call[TranslateResponse](t, h, "POST", "/api/tracks/t1/translate", `{"target_lang":"id"}`, 200)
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

func TestTranslationLogsAreTrimmed(t *testing.T) {
	gdb, h := newTestServer(t, []Provider{{"gemini", "flash", &fakeAI{}}}, appdb.Line{Original: "a"})
	for range maxTranslationLogs + 3 {
		call[TranslateResponse](t, h, "POST", "/api/tracks/t1/translate", `{"target_lang":"id"}`, 200)
	}
	var count int64
	gdb.Model(&appdb.TranslationLog{}).Count(&count)
	if count != maxTranslationLogs {
		t.Errorf("kept %d logs, want %d", count, maxTranslationLogs)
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
	huge := strings.Repeat("x", maxLRCBytes)
	call[map[string]string](t, h, "POST", "/api/tracks/import-lrc", `{"lrc":"`+huge+`"}`, 413)
}
