// Package memory holds the fake adapters: an in-memory repository and
// deterministic Clock and Rand for tests.
package memory

import (
	"github.com/federiconbaez/cortex9-forge-template/go/internal/domain"
)

// Repo is an in-memory TicketRepository. It is not safe for concurrent use.
type Repo struct {
	m map[domain.TicketID]domain.Ticket
}

// NewRepo returns an empty repository.
func NewRepo() *Repo { return &Repo{m: map[domain.TicketID]domain.Ticket{}} }

// Create implements domain.TicketRepository.
func (r *Repo) Create(t domain.Ticket) error {
	if _, err := domain.ParseTicketID(string(t.ID)); err != nil {
		return err
	}
	if _, ok := r.m[t.ID]; ok {
		return domain.ErrDuplicateID
	}
	r.m[t.ID] = t
	return nil
}

// Get implements domain.TicketRepository.
func (r *Repo) Get(id domain.TicketID) (domain.Ticket, error) {
	if _, err := domain.ParseTicketID(string(id)); err != nil {
		return domain.Ticket{}, err
	}
	t, ok := r.m[id]
	if !ok {
		return domain.Ticket{}, domain.ErrNotFound
	}
	return t, nil
}

// Update implements domain.TicketRepository.
func (r *Repo) Update(t domain.Ticket) error {
	if _, err := domain.ParseTicketID(string(t.ID)); err != nil {
		return err
	}
	if _, ok := r.m[t.ID]; !ok {
		return domain.ErrNotFound
	}
	r.m[t.ID] = t
	return nil
}

// ManualClock is a Clock that only moves when told to.
type ManualClock struct{ T domain.Instant }

// Now implements domain.Clock.
func (c *ManualClock) Now() domain.Instant { return c.T }

// Advance moves the clock forward by secs seconds.
func (c *ManualClock) Advance(secs int64) { c.T += domain.Instant(secs) }

// SeqRand is a Rand that replays a fixed list of values and then repeats the last one.
type SeqRand struct {
	Values []uint64
	i      int
}

// Uint64 implements domain.Rand.
func (r *SeqRand) Uint64() uint64 {
	if len(r.Values) == 0 {
		return 0
	}
	v := r.Values[r.i]
	if r.i < len(r.Values)-1 {
		r.i++
	}
	return v
}

// SplitMix is a seeded generator for property tests (same algorithm as the sim harness).
type SplitMix struct{ State uint64 }

// Uint64 implements domain.Rand.
func (r *SplitMix) Uint64() uint64 {
	r.State += 0x9e3779b97f4a7c15
	z := r.State
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}
