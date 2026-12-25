package httpapi

import (
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"math"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"lrc-translate/backend/internal/llmerr"
	"lrc-translate/backend/internal/quota"
)

// Limits on AI work, see docs/decisions.md (ADR-028).

const (
	// ownerKeyHeader carries the owner key: never the URL, which is logged.
	ownerKeyHeader = "X-Owner-Key"
	// minOwnerKey keeps a guessable key from being accepted at all.
	minOwnerKey = 16
	// maxKeyFailures wrong keys close owner access to a visitor for keyLockout.
	maxKeyFailures = 5
	keyLockout     = time.Hour
)

// ClientAddress says where a visitor's address is read from.
type ClientAddress struct {
	// Header is set by a proxy the owner trusts, such as X-Real-IP. Empty
	// uses the address of the connection, which behind a proxy is the proxy.
	Header string
	// Hops picks the address from the right of a list such as
	// X-Forwarded-For: 1 is the last one, which the nearest proxy added.
	Hops int
}

// of returns the address and the name of where it was read. A visitor can put
// anything left of the entries the proxies add, so only Hops is looked at.
func (a ClientAddress) of(r *http.Request) (netip.Addr, string) {
	if a.Header != "" {
		list := strings.Split(strings.Join(r.Header.Values(a.Header), ","), ",")
		if i := len(list) - max(a.Hops, 1); i >= 0 {
			if addr, ok := parseAddress(list[i]); ok {
				return addr, http.CanonicalHeaderKey(a.Header)
			}
		}
	}
	addr, _ := parseAddress(r.RemoteAddr)
	return addr, "connection"
}

func parseAddress(s string) (netip.Addr, bool) {
	s = strings.TrimSpace(s)
	if ap, err := netip.ParseAddrPort(s); err == nil {
		return ap.Addr().Unmap(), true
	}
	addr, err := netip.ParseAddr(s)
	return addr.Unmap().WithZone(""), err == nil
}

type ownerAccess struct {
	mu   sync.Mutex
	hash [sha256.Size]byte
	set  bool
	// failures counts wrong keys by visitor.
	failures map[string]keyFailures
}

type keyFailures struct {
	count int
	since time.Time
}

// SetOwnerKey turns on owner access. It reports false for a key too short to
// be safe, which leaves it off.
func (s *Server) SetOwnerKey(key string) bool {
	if key == "" {
		return true
	}
	if len(key) < minOwnerKey {
		return false
	}
	s.owner.hash, s.owner.set = sha256.Sum256([]byte(key)), true
	return true
}

// check reports whether key is the owner's, and whether the visitor has sent
// too many wrong ones to be asked again.
func (o *ownerAccess) check(visitor, key string) (ok, locked bool) {
	if !o.set {
		return false, false
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	for v, f := range o.failures {
		if time.Since(f.since) > keyLockout {
			delete(o.failures, v)
		}
	}
	f := o.failures[visitor]
	if f.count >= maxKeyFailures {
		return false, true
	}
	if key == "" {
		return false, false
	}
	// Hashes, so the time taken says nothing about the key or its length.
	hash := sha256.Sum256([]byte(key))
	if subtle.ConstantTimeCompare(hash[:], o.hash[:]) == 1 {
		return true, false
	}
	if f.count == 0 {
		f.since = time.Now()
	}
	f.count++
	if o.failures == nil {
		o.failures = map[string]keyFailures{}
	}
	o.failures[visitor] = f
	return false, false
}

// isDailyLimit reports whether this app's own limit stopped the work.
func isDailyLimit(code llmerr.Code) bool {
	return code == llmerr.VisitorLimit || code == llmerr.ServerLimit
}

// requireOwner lets only the owner through (ADR-029). Without an owner key on
// the server, nobody is.
func (s *Server) requireOwner(c *gin.Context) {
	switch visitor, locked := s.visitorOf(c); {
	case visitor.Owner:
		c.Next()
	case locked:
		c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "too many wrong owner keys, try again in an hour"})
	default:
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "only the owner can do this"})
	}
}

// visitorOf names who sent the request.
func (s *Server) visitorOf(c *gin.Context) (visitor quota.Visitor, keyLocked bool) {
	addr, _ := s.ClientAddress.of(c.Request)
	visitor = s.Quota.Visitor(addr)
	visitor.Owner, keyLocked = s.owner.check(visitor.Key(), c.GetHeader(ownerKeyHeader))
	return visitor, keyLocked
}

// admit names who pays for the run, and refuses it when it needs the AI and
// nothing is left. Each request the run sends is counted again, so two runs
// side by side cannot pass a limit.
func (s *Server) admit(c *gin.Context, run *translateRun, needsAI bool) bool {
	run.visitor, _ = s.visitorOf(c)
	if !needsAI {
		return true
	}
	var refused *quota.Refusal
	if !errors.As(s.Quota.Check(run.visitor), &refused) {
		return true
	}
	c.Header("Retry-After", strconv.Itoa(int(math.Ceil(time.Until(refused.RetryAt).Seconds()))))
	c.JSON(http.StatusTooManyRequests, gin.H{
		"error":    "today's limit of AI requests is used up",
		"reason":   refused.Code,
		"retry_at": refused.RetryAt,
	})
	return false
}

// GET /api/limits
// What is left today, whether the owner key is accepted, and the address the
// server read for this request, so the owner can check the proxy settings.
func (s *Server) handleLimits(c *gin.Context) {
	addr, source := s.ClientAddress.of(c.Request)
	visitor, locked := s.visitorOf(c)
	status := s.Quota.Status(visitor)
	client := ClientDTO{Source: source, Public: addr.IsGlobalUnicast() && !addr.IsPrivate()}
	if visitor.Owner && addr.IsValid() {
		client.Address = addr.String()
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, LimitsDTO{
		Visitor:     QuotaDTO{Used: status.Visitor, Limit: status.PerVisitor},
		Server:      QuotaDTO{Used: status.Server, Limit: status.PerDay},
		ResetAt:     status.ResetAt,
		OwnerAccess: s.owner.set,
		Owner:       visitor.Owner,
		KeyLocked:   locked,
		Client:      client,
	})
}
