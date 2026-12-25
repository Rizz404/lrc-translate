// Fetching pages from links that users supply. Only public web servers are
// reached, see docs/decisions.md (ADR-030).
package scrape

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"syscall"
	"time"
)

const (
	// fetchTimeout covers one import: pages, robots.txt, and redirects.
	fetchTimeout   = 30 * time.Second
	maxRedirects   = 5
	maxPageBytes   = 3 << 20
	maxRobotsBytes = 500 << 10
)

// These messages are shown to users, so they never say why a connection failed.
var (
	ErrInvalidURL  = errors.New("enter the link of a web page, starting with http:// or https://")
	ErrUnreachable = errors.New("couldn't load that page; check that the link is a public web page")
	ErrTooLarge    = errors.New("that page is too large to import")
	ErrRedirects   = errors.New("that page redirects too many times")
)

// mayDial decides which resolved addresses are connected to. A variable so
// tests can reach their own servers.
var mayDial = isPublicWeb

var httpClient = &http.Client{
	Timeout: 15 * time.Second,
	Transport: &http.Transport{
		// No proxy from the environment: it would connect in our place.
		Proxy: nil,
		DialContext: (&net.Dialer{
			Timeout: 10 * time.Second,
			// Runs for the address actually connected to, after the name lookup.
			Control: func(_, address string, _ syscall.RawConn) error {
				to, err := netip.ParseAddrPort(address)
				if err != nil || !mayDial(to) {
					return fmt.Errorf("%s is not a public web server", address)
				}
				return nil
			},
		}).DialContext,
		ForceAttemptHTTP2:      true,
		DisableKeepAlives:      true,
		TLSHandshakeTimeout:    10 * time.Second,
		MaxResponseHeaderBytes: 64 << 10,
	},
	// Redirects are followed by get, which checks each one.
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func isPublicWeb(to netip.AddrPort) bool {
	return (to.Port() == 80 || to.Port() == 443) && isPublic(to.Addr())
}

var (
	globalIPv6 = netip.MustParsePrefix("2000::/3")
	// reserved are ranges that are not public although they look like it.
	reserved = prefixes("0.0.0.0/8", "100.64.0.0/10", "192.0.0.0/24", "192.0.2.0/24", "192.88.99.0/24",
		"198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24", "240.0.0.0/4",
		"2001::/23", "2001:db8::/32", "2002::/16", "3fff::/20")
)

func prefixes(list ...string) []netip.Prefix {
	out := make([]netip.Prefix, len(list))
	for i, p := range list {
		out[i] = netip.MustParsePrefix(p)
	}
	return out
}

func isPublic(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.Is6() && !globalIPv6.Contains(ip) {
		return false
	}
	return !slices.ContainsFunc(reserved, func(p netip.Prefix) bool { return p.Contains(ip) })
}

// get requests target and follows redirects, asking allow (when set) before
// every request. At most limit+1 bytes of the answer are read, so the caller
// can tell that there was more.
func get(ctx context.Context, target *url.URL, limit int, allow func(*url.URL) error) (body []byte, final *url.URL, status int, err error) {
	for range maxRedirects + 1 {
		if (target.Scheme != "http" && target.Scheme != "https") || target.Hostname() == "" || target.User != nil {
			return nil, nil, 0, ErrInvalidURL
		}
		if allow != nil {
			if err := allow(target); err != nil {
				return nil, nil, 0, err
			}
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
		if err != nil {
			return nil, nil, 0, ErrInvalidURL
		}
		req.Header.Set("User-Agent", userAgent)
		resp, err := httpClient.Do(req)
		if err != nil {
			log.Printf("scrape: %v", err)
			return nil, nil, 0, ErrUnreachable
		}
		if next, err := resp.Location(); err == nil && resp.StatusCode >= 300 && resp.StatusCode < 400 {
			resp.Body.Close()
			target = next
			continue
		}
		body, err = io.ReadAll(io.LimitReader(resp.Body, int64(limit)+1))
		resp.Body.Close()
		if err != nil {
			log.Printf("scrape: %v", err)
			return nil, nil, 0, ErrUnreachable
		}
		return body, target, resp.StatusCode, nil
	}
	return nil, nil, 0, ErrRedirects
}

// fetch returns a page and the address it came from, checking robots.txt for
// every address on the way.
func fetch(ctx context.Context, target *url.URL) (string, *url.URL, error) {
	body, final, status, err := get(ctx, target, maxPageBytes, func(u *url.URL) error {
		// A robots.txt that cannot be read allows everything (ADR-005).
		if allowed, err := checkRobots(ctx, u); err == nil && !allowed {
			return ErrDisallowedByRobots
		}
		return nil
	})
	switch {
	case err != nil:
		return "", nil, err
	case status != http.StatusOK:
		return "", nil, fmt.Errorf("the page answered with status %d", status)
	case len(body) > maxPageBytes:
		return "", nil, ErrTooLarge
	}
	return string(body), final, nil
}
