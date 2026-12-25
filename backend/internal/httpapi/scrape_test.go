package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	appdb "lrc-translate/backend/internal/db"
)

// A link the server must not open: nothing of the answer, the address, or the
// reason reaches the user, and nothing is stored.
func TestScrapeAnswersNothingAboutRefusedAddresses(t *testing.T) {
	asked := false
	inside := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		asked = true
		w.Write([]byte("<p>internal page</p>"))
	}))
	defer inside.Close()
	gdb, h := newTestServer(t, nil, appdb.Line{Original: "x"})

	rec := request(h, "POST", "/api/tracks/t1/scrape", `{"source_url":"`+inside.URL+`"}`)
	body := rec.Body.String()
	if rec.Code != http.StatusBadGateway || asked {
		t.Errorf("status %d, asked=%v: %s", rec.Code, asked, body)
	}
	for _, private := range []string{"internal page", "127.0.0.1", "dial", "refused"} {
		if strings.Contains(body, private) {
			t.Errorf("the answer says %q: %s", private, body)
		}
	}
	var stored int64
	gdb.Model(&appdb.ScrapeSource{}).Count(&stored)
	if stored != 0 {
		t.Errorf("%d pages stored", stored)
	}
}
