package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	appdb "lrc-translate/backend/internal/db"
	"lrc-translate/backend/internal/revise"
)

// toolAI proposes "new N" for the first three lines.
type toolAI struct {
	fakeAI
	turns int
	hook  func()
}

func (f *toolAI) Chat(context.Context, []json.RawMessage, []revise.Tool) (revise.Reply, error) {
	f.turns++
	if f.turns > 1 {
		return revise.Reply{}, nil
	}
	if f.hook != nil {
		f.hook()
	}
	var reply revise.Reply
	reply.Message = json.RawMessage(`{"role":"assistant"}`)
	for n := 1; n <= 3; n++ {
		reply.ToolCalls = append(reply.ToolCalls, revise.ToolCall{
			Name: "propose_change", Arguments: fmt.Sprintf(`{"line":%d,"translation":"new %d","reason":"r"}`, n, n),
		})
	}
	return reply, nil
}

func revisionLines() []appdb.Line {
	ai := func(i int, o, t string) appdb.Line {
		return appdb.Line{LineIndex: i, Original: o, Translation: t, Method: appdb.MethodAI, NeedsReview: true}
	}
	return []appdb.Line{ai(0, "one", "satu"), ai(1, "two", "dua"), ai(2, "three", "tiga"), ai(3, "four", "empat")}
}

func revise_(t *testing.T, h http.Handler) RevisionRunDTO {
	t.Helper()
	started := call[RevisionRunDTO](t, h, "POST", "/api/tracks/t1/revise", `{"instruction":"more poetic"}`, 202)
	for range 1000 {
		run := call[RevisionRunDTO](t, h, "GET", "/api/tracks/t1/revise", "", 200)
		if run.ID == started.ID && run.Status == "finished" {
			return run
		}
		sleep()
	}
	t.Fatal("the revision did not finish")
	return RevisionRunDTO{}
}

func stored(t *testing.T, h http.Handler) []string {
	t.Helper()
	var out []string
	for _, l := range call[TrackDTO](t, h, "GET", "/api/tracks/t1", "", 200).Lines {
		out = append(out, fmt.Sprintf("%s/%s/%v", l.Translation, l.Method, l.NeedsReview))
	}
	return out
}

func TestRevisionSavesOnlyWhatIsAccepted(t *testing.T) {
	gdb, h := newTestServer(t, []Provider{{"a", "m", &toolAI{}}}, revisionLines()...)
	before := stored(t, h)

	run := revise_(t, h)
	if len(run.Proposals) != 3 || run.Error != "" || run.Proposals[0].Current != "satu" || run.Proposals[0].Translation != "new 1" {
		t.Fatalf("unexpected run: %+v", run)
	}
	if after := stored(t, h); !slices.Equal(after, before) {
		t.Fatalf("proposing saved something: %v", after)
	}

	body := fmt.Sprintf(`{"run_id":%q}`, run.ID)
	path := func(i int, what string) string {
		return fmt.Sprintf("/api/tracks/t1/revise/%d/%s", run.Proposals[i].LineID, what)
	}
	if got := call[LineDTO](t, h, "POST", path(0, "accept"), body, 200); got.Translation != "new 1" || got.NeedsReview {
		t.Errorf("accepted line = %+v", got)
	}
	reject(t, h, path(1, "reject"), body)

	// The third line is edited before it is accepted: the edit wins.
	gdb.Model(&appdb.Line{}).Where("original = ?", "three").Updates(map[string]any{"translation": "mine", "method": appdb.MethodManual})
	call[map[string]string](t, h, "POST", path(2, "accept"), body, 409)

	want := []string{"new 1/ai/false", "dua/ai/true", "mine/manual/true", "empat/ai/true"}
	if got := stored(t, h); !slices.Equal(got, want) {
		t.Errorf("stored %v, want %v", got, want)
	}
	if left := call[RevisionRunDTO](t, h, "GET", "/api/tracks/t1/revise", "", 200); len(left.Proposals) != 0 {
		t.Errorf("still undecided: %+v", left.Proposals)
	}
	// Decided proposals cannot be accepted again, nor those of another run.
	call[map[string]string](t, h, "POST", path(1, "accept"), body, 404)
	call[map[string]string](t, h, "POST", path(0, "accept"), `{"run_id":"other"}`, 404)
}

func TestAcceptingARevisionKeepsAManualLineManual(t *testing.T) {
	_, h := newTestServer(t, []Provider{{"a", "m", &toolAI{}}}, revisionLines()...)
	first := call[TrackDTO](t, h, "GET", "/api/tracks/t1", "", 200).Lines[0]
	call[LineDTO](t, h, "PUT", fmt.Sprintf("/api/tracks/t1/lines/%d", first.ID), `{"translation":"mine"}`, 200)

	// One proposal for the line edited by hand, one for an AI line.
	run := revise_(t, h)
	body := fmt.Sprintf(`{"run_id":%q}`, run.ID)
	for _, p := range run.Proposals[:2] {
		call[LineDTO](t, h, "POST", fmt.Sprintf("/api/tracks/t1/revise/%d/accept", p.LineID), body, 200)
	}

	translate(t, h, `{"target_lang":"id"}`)
	want := []string{"new 1/manual/false", "AI two/ai/true", "AI three/ai/true", "AI four/ai/true"}
	if got := stored(t, h); !slices.Equal(got, want) {
		t.Errorf("stored %v, want %v", got, want)
	}
}

func statusOf(h http.Handler, method, path, body string) int {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec.Code
}

func reject(t *testing.T, h http.Handler, path, body string) {
	t.Helper()
	if code := statusOf(h, "POST", path, body); code != 204 {
		t.Fatalf("reject: status %d", code)
	}
}

func TestRevisionReportsAModelWithoutTools(t *testing.T) {
	_, h := newTestServer(t, []Provider{{"a", "m", &fakeAI{}}}, revisionLines()...)
	if run := revise_(t, h); run.Error != "not_configured" || len(run.Proposals) != 0 {
		t.Errorf("unexpected run: %+v", run)
	}
}

func TestRevisionNeedsATranslationAndARequest(t *testing.T) {
	_, h := newTestServer(t, []Provider{{"a", "m", &toolAI{}}}, appdb.Line{Original: "one"})
	call[map[string]string](t, h, "POST", "/api/tracks/t1/revise", `{"instruction":"x"}`, 400)
	_, h = newTestServer(t, []Provider{{"a", "m", &toolAI{}}}, revisionLines()...)
	call[map[string]string](t, h, "POST", "/api/tracks/t1/revise", `{"instruction":"  "}`, 400)
}
