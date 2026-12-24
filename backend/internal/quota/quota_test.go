package quota

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"gorm.io/gorm"

	appdb "lrc-translate/backend/internal/db"
	"lrc-translate/backend/internal/llmerr"
)

var (
	alice = netip.MustParseAddr("203.0.113.1")
	bob   = netip.MustParseAddr("203.0.113.2")
)

func openDB(t *testing.T, dir string) *gorm.DB {
	t.Helper()
	gdb, err := appdb.OpenTranslationLogs(filepath.Join(dir, "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { closeDB(gdb) })
	return gdb
}

func closeDB(gdb *gorm.DB) {
	if sqlDB, err := gdb.DB(); err == nil {
		sqlDB.Close()
	}
}

// taken counts how many of n requests sent at once are allowed.
func taken(s *Store, v Visitor, n int) int {
	var allowed atomic.Int32
	var wg sync.WaitGroup
	for range n {
		wg.Go(func() {
			if _, err := s.Take(v); err == nil {
				allowed.Add(1)
			}
		})
	}
	wg.Wait()
	return int(allowed.Load())
}

func refusedAs(err error) llmerr.Code {
	var r *Refusal
	if !errors.As(err, &r) {
		return ""
	}
	return r.Code
}

func TestLimitsHoldWhenRequestsRunSideBySide(t *testing.T) {
	s := New(openDB(t, t.TempDir()), 7, 10)
	if got := taken(s, s.Visitor(alice), 50); got != 7 {
		t.Errorf("one visitor got %d requests, want 7", got)
	}
	if got := taken(s, s.Visitor(bob), 50); got != 3 {
		t.Errorf("the next visitor got %d requests, want the 3 the server has left", got)
	}
}

func TestKeepLeavesRequestsForLater(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	s := New(nil, 3, 9)
	ctx := Keep(s.Context(context.Background(), s.Visitor(alice)), 1)
	client := &http.Client{Transport: Transport}
	var sent int
	for range 5 {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL, nil)
		if err != nil {
			t.Fatal(err)
		}
		if resp, err := client.Do(req); err == nil {
			resp.Body.Close()
			sent++
		}
	}
	if sent != 2 || s.Check(s.Visitor(alice)) != nil {
		t.Errorf("%d requests went out, want 2 with one still left", sent)
	}
}

func TestOwnerPassesTheVisitorLimitButNotTheServerLimit(t *testing.T) {
	s := New(nil, 1, 3)
	owner := s.Visitor(alice)
	owner.Owner = true
	if got := taken(s, owner, 10); got != 3 {
		t.Errorf("owner got %d, want 3", got)
	}
	if code := refusedAs(s.Check(owner)); code != llmerr.ServerLimit {
		t.Errorf("owner refused as %q", code)
	}
}

func TestCountsSurviveARestartAndEndWithTheDay(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 24, 23, 0, 0, 0, time.UTC)
	start := func() (*Store, *gorm.DB) {
		gdb := openDB(t, dir)
		s := New(gdb, 2, 3)
		s.now = func() time.Time { return now }
		return s, gdb
	}

	before, gdb := start()
	v := before.Visitor(alice)
	taken(before, v, 2)
	closeDB(gdb)

	after, gdb := start()
	if after.Visitor(alice) != v {
		t.Error("a restart changed who the visitor is")
	}
	var refused *Refusal
	err := after.Check(after.Visitor(alice))
	if !errors.As(err, &refused) || refused.Code != llmerr.VisitorLimit ||
		!refused.RetryAt.Equal(time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("after a restart: %v %+v", err, refused)
	}
	if got := taken(after, after.Visitor(bob), 2); got != 1 {
		t.Errorf("server total was lost: %d requests allowed, want 1", got)
	}

	now = now.Add(2 * time.Hour)
	if after.Visitor(alice) == v {
		t.Error("the visitor can still be told apart on the next day")
	}
	if got := taken(after, after.Visitor(alice), 5); got != 2 {
		t.Errorf("the next day allows %d, want 2", got)
	}
	var days []string
	if err := gdb.Model(&appdb.AIQuota{}).Distinct().Pluck("day", &days).Error; err != nil {
		t.Fatal(err)
	}
	if len(days) != 1 || days[0] != "2026-12-25" {
		t.Errorf("old days are kept: %v", days)
	}
}

func TestVisitorsAreHashedAndIPv6NetworksShareOne(t *testing.T) {
	s := New(nil, 1, 9)
	if s.Visitor(alice) == s.Visitor(bob) {
		t.Error("two addresses are one visitor")
	}
	a, b := netip.MustParseAddr("2001:db8:1:2::1"), netip.MustParseAddr("2001:db8:1:2:ffff::9")
	if s.Visitor(a) != s.Visitor(b) {
		t.Error("one IPv6 network counts as two visitors")
	}
	if s.Visitor(a) == s.Visitor(netip.MustParseAddr("2001:db8:1:3::1")) {
		t.Error("two IPv6 networks are one visitor")
	}
}

func TestTransportCountsWhatIsSent(t *testing.T) {
	var received atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		received.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	gone := httptest.NewServer(http.NotFoundHandler())
	gone.Close()

	s := New(nil, 2, 9)
	client := &http.Client{Transport: Transport}
	send := func(ctx context.Context, url string) error {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := client.Do(req)
		if err == nil {
			resp.Body.Close()
		}
		return err
	}
	ctx := s.Context(context.Background(), s.Visitor(alice))
	used := func() int { return s.Status(s.Visitor(alice)).Server }

	if err := send(ctx, gone.URL); err == nil || used() != 0 {
		t.Errorf("a server that was never reached is counted: %d, %v", used(), err)
	}
	for range 2 {
		if err := send(ctx, srv.URL); err != nil {
			t.Fatal(err)
		}
	}
	if err := send(ctx, srv.URL); refusedAs(err) != llmerr.VisitorLimit {
		t.Errorf("third request: %v", err)
	}
	if used() != 2 || received.Load() != 2 {
		t.Errorf("counted %d, received %d, want 2 and 2", used(), received.Load())
	}
	if err := send(context.Background(), srv.URL); err != nil || used() != 2 {
		t.Errorf("a request without a visitor is limited: %v", err)
	}
}
