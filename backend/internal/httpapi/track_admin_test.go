package httpapi

import (
	"encoding/json"
	"testing"

	appdb "lrc-translate/backend/internal/db"
)

// trackAdmin are the requests only the owner may make.
var trackAdmin = []struct{ method, path string }{
	{"GET", "/api/tracks"},
	{"DELETE", "/api/tracks/t1"},
}

func adminServer(t *testing.T, ownerKey string) *Server {
	t.Helper()
	s := openTestServer(t, t.TempDir(), nil)
	if !s.SetOwnerKey(ownerKey) {
		t.Fatal("the key was rejected")
	}
	if err := s.db.Create(&appdb.Track{ID: "t1", Lines: []appdb.Line{{Original: "x"}}}).Error; err != nil {
		t.Fatal(err)
	}
	return s
}

func TestListingAndDeletingNeedTheOwnerKey(t *testing.T) {
	for name, tt := range map[string]struct {
		serverKey string
		sentKey   string
	}{
		"no key sent":            {testOwnerKey, ""},
		"a wrong key":            {testOwnerKey, "a-wrong-key-of-some-length"},
		"no key on the server":   {"", ""},
		"a key the server lacks": {"", testOwnerKey},
	} {
		t.Run(name, func(t *testing.T) {
			s := adminServer(t, tt.serverKey)
			h := NewRouter(s, "", "")
			for _, r := range trackAdmin {
				if rec := request(h, r.method, r.path, "", ownerKeyHeader, tt.sentKey); rec.Code != 403 {
					t.Errorf("%s %s: %d %s", r.method, r.path, rec.Code, rec.Body)
				}
			}
			// The track is still there, and its link works without a key.
			call[TrackDTO](t, h, "GET", "/api/tracks/t1", "", 200)
		})
	}
}

func TestTheOwnerCanListAndDeleteTracks(t *testing.T) {
	h := NewRouter(adminServer(t, testOwnerKey), "", "")
	var listed []TrackSummaryDTO
	rec := request(h, "GET", "/api/tracks", "", ownerKeyHeader, testOwnerKey)
	if err := json.Unmarshal(rec.Body.Bytes(), &listed); err != nil || rec.Code != 200 || len(listed) != 1 {
		t.Fatalf("list: %d %s", rec.Code, rec.Body)
	}
	if rec := request(h, "DELETE", "/api/tracks/t1", "", ownerKeyHeader, testOwnerKey); rec.Code != 204 {
		t.Fatalf("delete: %d %s", rec.Code, rec.Body)
	}
	call[map[string]string](t, h, "GET", "/api/tracks/t1", "", 404)
}

func TestTrackAdminStopsAcceptingKeysAfterWrongOnes(t *testing.T) {
	h := NewRouter(adminServer(t, testOwnerKey), "", "")
	for range maxKeyFailures {
		request(h, "GET", "/api/tracks", "", ownerKeyHeader, "a-wrong-key-of-some-length")
	}
	for _, r := range trackAdmin {
		if rec := request(h, r.method, r.path, "", ownerKeyHeader, testOwnerKey); rec.Code != 429 {
			t.Errorf("%s %s: %d", r.method, r.path, rec.Code)
		}
	}
}
