// Package quota limits how many AI requests are sent each day, per visitor and
// for the whole server (docs/decisions.md, ADR-028). It counts in memory, so
// runs side by side cannot pass a limit, and writes through to the second
// database so the counts survive a restart. That needs a single server process.
package quota

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"log"
	"net/netip"
	"sync"
	"time"

	"gorm.io/gorm"

	appdb "lrc-translate/backend/internal/db"
	"lrc-translate/backend/internal/llmerr"
)

const (
	DefaultPerVisitor = 60
	DefaultPerDay     = 300

	dayFormat = "2006-01-02"
	// everyone is the row that counts every request.
	everyone = "server"
	// unnamed is shared by work that no visitor was named for.
	unnamed = "unnamed"
)

// Visitor is who requests are counted against. It never holds an address.
type Visitor struct {
	key string
	// Owner lifts the limit per visitor, not the one for the server.
	Owner bool
}

// Key identifies the visitor for the rest of the day.
func (v Visitor) Key() string {
	if v.key == "" {
		return unnamed
	}
	return v.key
}

// Refusal says which limit is used up and when it resets.
type Refusal struct {
	Code    llmerr.Code
	RetryAt time.Time
}

func (r *Refusal) Error() string { return "quota: " + string(r.Code) }

// Status is what a visitor has used of the current day.
type Status struct {
	Visitor, PerVisitor int
	Server, PerDay      int
	ResetAt             time.Time
}

// Store counts the requests of the current day, which starts at midnight UTC.
type Store struct {
	perVisitor, perDay int
	db                 *gorm.DB // nil counts in memory only
	now                func() time.Time

	mu   sync.Mutex
	day  string
	salt []byte
	used map[string]int
}

// New returns a Store. db is the second database, and may be nil.
func New(db *gorm.DB, perVisitor, perDay int) *Store {
	return &Store{db: db, perVisitor: perVisitor, perDay: perDay, now: time.Now}
}

// Visitor names who an address belongs to, as a hash keyed with a secret of
// the day. The addresses of one IPv6 network count as one, because a single
// device can use many of them.
func (s *Store) Visitor(addr netip.Addr) Visitor {
	if addr.Is6() {
		if network, err := addr.Prefix(64); err == nil {
			addr = network.Addr()
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.roll()
	mac := hmac.New(sha256.New, s.salt)
	mac.Write(addr.AsSlice())
	return Visitor{key: hex.EncodeToString(mac.Sum(nil))}
}

// Check returns a *Refusal when the visitor has no request left.
func (s *Store) Check(v Visitor) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.roll()
	return s.refusal(v, 0)
}

// Take counts one request, or returns a *Refusal. refund gives it back, for a
// request that was never sent.
func (s *Store) Take(v Visitor) (refund func(), err error) {
	return s.take(v, 0)
}

// take counts one request only if keep more would still be left after it.
func (s *Store) take(v Visitor, keep int) (refund func(), err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.roll()
	if err := s.refusal(v, keep); err != nil {
		return nil, err
	}
	rows := []string{everyone}
	if !v.Owner {
		rows = append(rows, v.Key())
	}
	day := s.day
	s.add(rows, 1)
	return func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.day == day {
			s.add(rows, -1)
		}
	}, nil
}

// Status reports what is used of both limits.
func (s *Store) Status(v Visitor) Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.roll()
	return Status{
		Visitor: s.used[v.Key()], PerVisitor: s.perVisitor,
		Server: s.used[everyone], PerDay: s.perDay,
		ResetAt: s.resetAt(),
	}
}

func (s *Store) resetAt() time.Time {
	return s.now().UTC().Truncate(24 * time.Hour).Add(24 * time.Hour)
}

// refusal expects mu to be held. The server's limit comes first: an owner key
// does not help against it.
func (s *Store) refusal(v Visitor, keep int) error {
	switch {
	case s.used[everyone] >= s.perDay-keep:
		return &Refusal{Code: llmerr.ServerLimit, RetryAt: s.resetAt()}
	case !v.Owner && s.used[v.Key()] >= s.perVisitor-keep:
		return &Refusal{Code: llmerr.VisitorLimit, RetryAt: s.resetAt()}
	}
	return nil
}

// add expects mu to be held. It writes totals, not differences, so a write
// that failed is made good by the next one.
func (s *Store) add(rows []string, n int) {
	for _, row := range rows {
		s.used[row] += n
		if s.db == nil {
			continue
		}
		if err := s.db.Save(&appdb.AIQuota{Day: s.day, Visitor: row, Requests: s.used[row]}).Error; err != nil {
			log.Printf("WARNING: the AI limit count was not saved: %v", err)
		}
	}
}

// roll starts the current day, expecting mu to be held. Earlier days are
// deleted with their secret, so their visitors cannot be told apart any more.
func (s *Store) roll() {
	day := s.now().UTC().Format(dayFormat)
	if day == s.day {
		return
	}
	s.day, s.salt, s.used = day, nil, map[string]int{}
	if s.db != nil {
		if err := s.load(); err != nil {
			log.Printf("WARNING: the AI limit counts could not be read: %v", err)
		}
	}
	if len(s.salt) == 0 {
		s.salt = make([]byte, 32)
		rand.Read(s.salt) // never fails, see crypto/rand
		if s.db != nil {
			if err := s.db.Save(&appdb.AIQuotaSalt{Day: day, Salt: s.salt}).Error; err != nil {
				log.Printf("WARNING: the AI limit secret was not saved: %v", err)
			}
		}
	}
}

func (s *Store) load() error {
	for _, table := range []any{&appdb.AIQuota{}, &appdb.AIQuotaSalt{}} {
		if err := s.db.Where("day <> ?", s.day).Delete(table).Error; err != nil {
			return err
		}
	}
	var rows []appdb.AIQuota
	if err := s.db.Find(&rows).Error; err != nil {
		return err
	}
	for _, r := range rows {
		s.used[r.Visitor] = r.Requests
	}
	var salts []appdb.AIQuotaSalt
	if err := s.db.Find(&salts).Error; err != nil {
		return err
	}
	if len(salts) > 0 {
		s.salt = salts[0].Salt
	}
	return nil
}
