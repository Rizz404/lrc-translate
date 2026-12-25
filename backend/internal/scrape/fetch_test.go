package scrape

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

// allowOnly lets the package reach the given test servers and nothing else.
func allowOnly(t *testing.T, servers ...*httptest.Server) {
	t.Helper()
	var allowed []netip.AddrPort
	for _, s := range servers {
		allowed = append(allowed, netip.MustParseAddrPort(s.Listener.Addr().String()))
	}
	before := mayDial
	mayDial = func(to netip.AddrPort) bool { return slices.Contains(allowed, to) }
	t.Cleanup(func() { mayDial = before })
}

// site serves the pages by path, and counts what it was asked.
func site(t *testing.T, pages map[string]string) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var asked atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		page, ok := pages[r.URL.Path]
		switch {
		case !ok:
			w.WriteHeader(http.StatusNotFound)
		case strings.HasPrefix(page, "->"):
			http.Redirect(w, r, strings.TrimPrefix(page, "->"), http.StatusFound)
		default:
			w.Write([]byte(page))
		}
	}))
	t.Cleanup(srv.Close)
	return srv, &asked
}

const lyricPage = `<html><body><p>first line</p><p>second line</p></body></html>`

func TestOnlyPublicWebAddressesAreReached(t *testing.T) {
	for address, want := range map[string]bool{
		"8.8.8.8:443": true, "93.184.216.34:80": true, "[2606:4700:4700::1111]:443": true,
		"8.8.8.8:22": false, "[2606:4700:4700::1111]:8080": false,
		"127.0.0.1:80": false, "[::1]:80": false, "0.0.0.0:80": false, "[::]:80": false,
		"10.1.2.3:80": false, "172.16.0.1:80": false, "192.168.1.1:80": false, "[fd00::1]:80": false,
		"169.254.169.254:80": false, "[fe80::1%eth0]:80": false, "100.64.0.1:80": false,
		"224.0.0.1:80": false, "[ff02::1]:80": false, "255.255.255.255:80": false, "198.18.0.1:80": false,
		"[::ffff:127.0.0.1]:80": false, "[::ffff:10.0.0.1]:80": false, "[64:ff9b::a00:1]:80": false,
		"[2002:a00:1::1]:80": false, "[2001:db8::1]:80": false,
	} {
		if got := isPublicWeb(netip.MustParseAddrPort(address)); got != want {
			t.Errorf("%s: %v, want %v", address, got, want)
		}
	}
	if httpClient.Transport.(*http.Transport).Proxy != nil {
		t.Error("a proxy would connect to addresses that are not checked")
	}
}

func TestScrapeImportsAPageAlsoThroughARedirect(t *testing.T) {
	srv, _ := site(t, map[string]string{"/old": "->/song", "/song": lyricPage})
	allowOnly(t, srv)
	got, _, _, err := Scrape(context.Background(), srv.URL+"/old")
	if err != nil || got != "first line\nsecond line" {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestScrapeChecksEveryAddress(t *testing.T) {
	inside, asked := site(t, map[string]string{"/": lyricPage})
	front, _ := site(t, map[string]string{"/moved": "->" + inside.URL + "/"})
	allowOnly(t, front)

	for name, link := range map[string]string{"direct": inside.URL + "/", "redirect": front.URL + "/moved"} {
		got, _, _, err := Scrape(context.Background(), link)
		// Nothing about why, or where, is told to the user.
		if !errors.Is(err, ErrUnreachable) || got != "" || err.Error() != ErrUnreachable.Error() {
			t.Errorf("%s: got %q, %v", name, got, err)
		}
	}
	if asked.Load() != 0 {
		t.Errorf("the refused server was asked %d times", asked.Load())
	}
}

func TestScrapeFollowsRobotsOfTheRedirectTarget(t *testing.T) {
	srv, _ := site(t, map[string]string{
		"/robots.txt": "User-agent: *\nDisallow: /private/\nDisallow: /search?\n",
		"/open":       "->/private/song", "/private/song": lyricPage, "/search": lyricPage,
	})
	allowOnly(t, srv)
	for _, path := range []string{"/open", "/private/song", "/search?q=1"} {
		if _, _, _, err := Scrape(context.Background(), srv.URL+path); !errors.Is(err, ErrDisallowedByRobots) {
			t.Errorf("%s: %v", path, err)
		}
	}
}

func TestScrapeLimitsWhatItReads(t *testing.T) {
	srv, _ := site(t, map[string]string{
		"/huge": "<p>" + strings.Repeat("a", maxPageBytes) + "</p>",
		"/loop": "->/loop",
		// Each level repeats the text of all the levels inside it.
		"/nested": strings.Repeat("<div>x ", 200) + strings.Repeat("word ", 2000) + strings.Repeat("</div>", 200),
	})
	allowOnly(t, srv)

	if _, _, _, err := Scrape(context.Background(), srv.URL+"/huge"); !errors.Is(err, ErrTooLarge) {
		t.Errorf("huge: %v", err)
	}
	if _, _, _, err := Scrape(context.Background(), srv.URL+"/loop"); !errors.Is(err, ErrRedirects) {
		t.Errorf("loop: %v", err)
	}
	got, _, _, err := Scrape(context.Background(), srv.URL+"/nested")
	if err != nil || len(got) > maxTextBytes+200 {
		t.Errorf("nested: %d bytes, %v", len(got), err)
	}
}

func TestScrapeRefusesOtherKindsOfLinks(t *testing.T) {
	for _, link := range []string{"", "song", "ftp://example.com/a", "file:///etc/hostname", "http://user:pass@example.com/", "http://"} {
		if _, _, _, err := Scrape(context.Background(), link); !errors.Is(err, ErrInvalidURL) {
			t.Errorf("%q: %v", link, err)
		}
	}
}
