package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/gin-gonic/gin"

	appdb "lrc-translate/backend/internal/db"
	"lrc-translate/backend/internal/openaicompat"
	"lrc-translate/backend/internal/quota"
)

const testOwnerKey = "an-owner-key-long-enough"

// aiServer is an OpenAI-compatible server. Models named "broken" fail, "old"
// rejects temperature, and the others translate every line.
func aiServer(t *testing.T) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var received atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received.Add(1)
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		if body["model"] == "broken" {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if _, ok := body["temperature"]; ok && body["model"] == "old" {
			w.WriteHeader(http.StatusBadRequest)
			io.WriteString(w, `{"error":{"message":"temperature is not supported"}}`)
			return
		}
		content := `["satu"]`
		if messages, _ := json.Marshal(body["messages"]); strings.Contains(string(messages), "You REVIEW") {
			content = `[]`
		}
		json.NewEncoder(w).Encode(map[string]any{"choices": []map[string]any{
			{"message": map[string]string{"content": content}, "finish_reason": "stop"},
		}})
	}))
	t.Cleanup(srv.Close)
	return srv, &received
}

// limited is a server with one line to translate, using the given models.
func limited(t *testing.T, perVisitor, perDay int, models ...string) (*Server, http.Handler, *atomic.Int32) {
	t.Helper()
	ai, received := aiServer(t)
	var providers []Provider
	for _, m := range models {
		providers = append(providers, Provider{"a", m, openaicompat.New(ai.URL, "", m)})
	}
	s := openTestServer(t, t.TempDir(), providers)
	s.Quota = quota.New(s.logs, perVisitor, perDay)
	for _, id := range []string{"t1", "t2"} {
		if err := s.db.Create(&appdb.Track{ID: id, Language: "ja", Lines: []appdb.Line{{Original: "x"}}}).Error; err != nil {
			t.Fatal(err)
		}
	}
	return s, NewRouter(s, "", ""), received
}

func request(h http.Handler, method, path, body string, header ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func limits(t *testing.T, h http.Handler, header ...string) LimitsDTO {
	t.Helper()
	var out LimitsDTO
	if err := json.Unmarshal(request(h, "GET", "/api/limits", "", header...).Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestEveryRequestSentToTheAIIsCounted(t *testing.T) {
	defer fastRetries()()
	_, h, received := limited(t, 20, 20, "broken", "old")

	run := translate(t, h, `{"target_lang":"id"}`)
	if len(run.Lines) != 1 || run.Review != reviewDone {
		t.Fatalf("unexpected run: %+v", run)
	}
	// Translation and review each try the broken model, then the other one,
	// which also refuses temperature at least once.
	sent := int(received.Load())
	if got := limits(t, h); sent < 5 || got.Server.Used != sent || got.Visitor.Used != sent {
		t.Errorf("received %d, counted %+v %+v", received.Load(), got.Visitor, got.Server)
	}
}

func TestRetriesStopAtTheLimit(t *testing.T) {
	defer fastRetries()()
	_, h, received := limited(t, 2, 20, "broken")

	run := translate(t, h, `{"target_lang":"id"}`)
	if len(run.Failed) != 1 || run.Failed[0].Error != "visitor_limit" || run.RetryAt == nil || received.Load() != 2 {
		t.Errorf("received %d, run %+v", received.Load(), run)
	}
	logs := call[[]TranslationLogDTO](t, h, "GET", "/api/tracks/t1/translation-logs", "", 200)
	if len(logs) != 1 || logs[0].Model != "broken" || len(logs[0].Attempts) != 2 {
		t.Errorf("unexpected history: %+v", logs)
	}
}

func TestOnlyTheReviewIsStoppedByTheLimit(t *testing.T) {
	s, h, received := limited(t, 1, 20, "good")

	run := translate(t, h, `{"target_lang":"id"}`)
	if len(run.Lines) != 1 || run.Lines[0].Translation != "satu" || len(run.Failed) != 0 ||
		run.Review != reviewLimited || run.RetryAt == nil || received.Load() != 1 {
		t.Errorf("received %d, run %+v", received.Load(), run)
	}
	// The history still says a limit stopped it once the run is forgotten.
	h = NewRouter(NewServer(s.db, s.logs, nil, nil, nil), "", "")
	logs := call[[]TranslationLogDTO](t, h, "GET", "/api/tracks/t1/translation-logs", "", 200)
	if len(logs) != 1 || logs[0].Review != reviewLimited || logs[0].Status != "success" {
		t.Errorf("unexpected history: %+v", logs)
	}
}

func TestARefusedActionSaysWhenToTryAgain(t *testing.T) {
	for name, tt := range map[string]struct {
		perVisitor, perDay int
		reason             string
	}{
		"visitor": {1, 20, "visitor_limit"},
		"server":  {20, 1, "server_limit"},
	} {
		t.Run(name, func(t *testing.T) {
			_, h, received := limited(t, tt.perVisitor, tt.perDay, "good")
			translate(t, h, `{"target_lang":"id"}`)
			before := received.Load()

			for _, path := range []string{"/api/tracks/t2/translate", "/api/tracks/t2/romanize/ai"} {
				rec := request(h, "POST", path, `{"target_lang":"id"}`)
				var body struct {
					Reason  string `json:"reason"`
					RetryAt string `json:"retry_at"`
				}
				json.Unmarshal(rec.Body.Bytes(), &body)
				if rec.Code != 429 || body.Reason != tt.reason || body.RetryAt == "" || rec.Header().Get("Retry-After") == "" {
					t.Errorf("%s: %d %s", path, rec.Code, rec.Body)
				}
			}
			if received.Load() != before {
				t.Error("a refused action reached the AI")
			}
			// Reading and editing keep working.
			call[TrackDTO](t, h, "GET", "/api/tracks/t2", "", 200)
			call[LineDTO](t, h, "PUT", "/api/tracks/t2/lines/2", `{"translation":"mine"}`, 200)
		})
	}
}

func TestJobsSideBySideStayWithinTheLimit(t *testing.T) {
	_, h, received := limited(t, 1, 20, "good")
	ids := map[string]string{}
	for _, track := range []string{"t1", "t2"} {
		rec := request(h, "POST", "/api/tracks/"+track+"/translate", `{"target_lang":"id"}`)
		if rec.Code == 202 {
			var run TranslateRunDTO
			json.Unmarshal(rec.Body.Bytes(), &run)
			ids[track] = run.ID
		}
	}
	for track, id := range ids {
		waitForRun(t, h, track, id)
	}
	if got := received.Load(); got != 1 {
		t.Errorf("the AI received %d requests, want 1", got)
	}
}

func TestOwnerKey(t *testing.T) {
	s, h, _ := limited(t, 1, 3, "good")
	if s.SetOwnerKey("short") {
		t.Fatal("a short key was accepted")
	}
	if got := limits(t, h, ownerKeyHeader, "short"); got.OwnerAccess || got.Owner {
		t.Fatalf("owner access without a key: %+v", got)
	}
	if !s.SetOwnerKey(testOwnerKey) {
		t.Fatal("the key was rejected")
	}
	translate(t, h, `{"target_lang":"id"}`)

	// Past the visitor's limit, the owner goes on until the server's.
	if rec := request(h, "POST", "/api/tracks/t2/translate", `{"target_lang":"id"}`); rec.Code != 429 {
		t.Fatalf("without the key: %d", rec.Code)
	}
	rec := request(h, "POST", "/api/tracks/t2/translate", `{"target_lang":"id"}`, ownerKeyHeader, testOwnerKey)
	if rec.Code != 202 {
		t.Fatalf("with the key: %d %s", rec.Code, rec.Body)
	}
	var run TranslateRunDTO
	json.Unmarshal(rec.Body.Bytes(), &run)
	waitForRun(t, h, "t2", run.ID)
	if got := limits(t, h, ownerKeyHeader, testOwnerKey); !got.Owner || got.Server.Used != 3 {
		t.Errorf("unexpected limits: %+v", got)
	}
	if rec := request(h, "POST", "/api/tracks/t2/translate", `{"target_lang":"id"}`, ownerKeyHeader, testOwnerKey); rec.Code != 429 {
		t.Errorf("the owner passed the server's limit: %d", rec.Code)
	}
}

func TestWrongOwnerKeysAreLimited(t *testing.T) {
	s, h, _ := limited(t, 1, 3, "good")
	s.SetOwnerKey(testOwnerKey)
	for range maxKeyFailures {
		if got := limits(t, h, ownerKeyHeader, "a-wrong-key-of-some-length"); got.Owner {
			t.Fatal("a wrong key was accepted")
		}
	}
	if got := limits(t, h, ownerKeyHeader, testOwnerKey); got.Owner || !got.KeyLocked {
		t.Errorf("the key can still be guessed: %+v", got)
	}
}

func TestVisitorAddressComesOnlyFromTheTrustedHeader(t *testing.T) {
	for name, tt := range map[string]struct {
		address ClientAddress
		sent    []string
		want    ClientDTO
	}{
		"no header is trusted": {ClientAddress{}, []string{"X-Forwarded-For", "8.8.8.8", "X-Real-Ip", "8.8.4.4"},
			ClientDTO{Source: "connection"}},
		"a single address": {ClientAddress{Header: "x-real-ip"}, []string{"X-Real-Ip", "8.8.4.4", "X-Forwarded-For", "1.1.1.1"},
			ClientDTO{Source: "X-Real-Ip", Address: "8.8.4.4", Public: true}},
		"a list of one proxy": {ClientAddress{Header: "X-Forwarded-For"}, []string{"X-Forwarded-For", "9.9.9.9, 8.8.8.8"},
			ClientDTO{Source: "X-Forwarded-For", Address: "8.8.8.8", Public: true}},
		"what a visitor adds to the left is ignored": {ClientAddress{Header: "X-Forwarded-For", Hops: 2},
			[]string{"X-Forwarded-For", "9.9.9.9, 8.8.8.8, 162.158.0.1"},
			ClientDTO{Source: "X-Forwarded-For", Address: "8.8.8.8", Public: true}},
		"a private address": {ClientAddress{Header: "X-Forwarded-For"}, []string{"X-Forwarded-For", "10.0.0.7"},
			ClientDTO{Source: "X-Forwarded-For", Address: "10.0.0.7"}},
		"a missing header": {ClientAddress{Header: "X-Real-Ip"}, nil, ClientDTO{Source: "connection"}},
	} {
		t.Run(name, func(t *testing.T) {
			s, h, _ := limited(t, 1, 3, "good")
			s.ClientAddress = tt.address
			// httptest connects from a documentation address, which counts as public.
			want := tt.want
			if want.Source == "connection" {
				want.Address, want.Public = "192.0.2.1", true
			}
			s.SetOwnerKey(testOwnerKey)
			owner := append([]string{ownerKeyHeader, testOwnerKey}, tt.sent...)
			if got := limits(t, h, owner...).Client; got != want {
				t.Errorf("got %+v, want %+v", got, want)
			}
			want.Address = ""
			if got := limits(t, h, tt.sent...).Client; got != want {
				t.Errorf("a stranger got %+v", got)
			}
		})
	}
}

func TestLogsHoldNoAddressOrKey(t *testing.T) {
	var out bytes.Buffer
	ginWriter, logWriter := gin.DefaultWriter, log.Writer()
	gin.DefaultWriter = &out
	log.SetOutput(&out)
	defer func() {
		gin.DefaultWriter = ginWriter
		log.SetOutput(logWriter)
	}()
	s, _, _ := limited(t, 1, 3, "good")
	s.ClientAddress = ClientAddress{Header: "X-Real-Ip"}
	s.SetOwnerKey(testOwnerKey)
	h := NewRouter(s, "", "")
	h.GET("/panic", func(*gin.Context) { panic("boom") })

	for _, path := range []string{"/api/limits", "/panic"} {
		request(h, "GET", path, "", "X-Real-Ip", "8.8.4.4", ownerKeyHeader, testOwnerKey)
	}
	if text := out.String(); !strings.Contains(text, "/api/limits") || !strings.Contains(text, "boom") ||
		strings.Contains(text, "8.8.4.4") || strings.Contains(text, "192.0.2.1") || strings.Contains(text, testOwnerKey) {
		t.Errorf("unexpected log:\n%s", text)
	}
}
