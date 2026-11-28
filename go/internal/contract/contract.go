// Package contract holds the repository contract suite. Every adapter of
// domain.TicketRepository, fake or real, must pass it unchanged.
package contract

import (
	"errors"
	"testing"

	"github.com/federiconbaez/cortex9-forge-template/go/internal/domain"
)

// Factory returns a fresh, empty repository.
type Factory func(t *testing.T) domain.TicketRepository

func ticket(t *testing.T, id string) domain.Ticket {
	t.Helper()
	tk, err := domain.Issue(domain.TicketID(id), "ana", 1000, 60)
	if err != nil {
		t.Fatal(err)
	}
	return tk
}

// Reopen simulates a restart of a persistent adapter: it closes prev and
// returns a new repository over the same storage. Non-persistent adapters pass nil.
type Reopen func(t *testing.T, prev domain.TicketRepository) domain.TicketRepository

// RunRepository runs the whole contract against repositories from f. Factories
// that open resources should register their release with t.Cleanup. When
// reopen is not nil the durability cases run too.
func RunRepository(t *testing.T, f Factory, reopen Reopen) {
	t.Helper()
	const id = "00000000000000aa"
	cases := []struct {
		name string
		run  func(t *testing.T, r domain.TicketRepository)
	}{
		{"create then get returns the same ticket", func(t *testing.T, r domain.TicketRepository) {
			want := ticket(t, id)
			if err := r.Create(want); err != nil {
				t.Fatal(err)
			}
			got, err := r.Get(want.ID)
			if err != nil || got != want {
				t.Fatalf("got %+v, %v; want %+v", got, err, want)
			}
		}},
		{"get of a missing id is ErrNotFound", func(t *testing.T, r domain.TicketRepository) {
			if _, err := r.Get(id); !errors.Is(err, domain.ErrNotFound) {
				t.Fatalf("got %v", err)
			}
		}},
		{"create of an existing id is ErrDuplicateID and keeps the original", func(t *testing.T, r domain.TicketRepository) {
			first := ticket(t, id)
			if err := r.Create(first); err != nil {
				t.Fatal(err)
			}
			other := first
			other.Owner = "beto"
			if err := r.Create(other); !errors.Is(err, domain.ErrDuplicateID) {
				t.Fatalf("got %v", err)
			}
			if got, _ := r.Get(id); got.Owner != "ana" {
				t.Fatalf("original overwritten: %+v", got)
			}
		}},
		{"update replaces the stored ticket", func(t *testing.T, r domain.TicketRepository) {
			tk := ticket(t, id)
			if err := r.Create(tk); err != nil {
				t.Fatal(err)
			}
			red, err := tk.Redeem(1010)
			if err != nil {
				t.Fatal(err)
			}
			if err := r.Update(red); err != nil {
				t.Fatal(err)
			}
			got, err := r.Get(id)
			if err != nil || got != red || !got.Redeemed || got.RedeemedAt != 1010 {
				t.Fatalf("got %+v, %v", got, err)
			}
		}},
		{"update of a missing id is ErrNotFound and creates nothing", func(t *testing.T, r domain.TicketRepository) {
			if err := r.Update(ticket(t, id)); !errors.Is(err, domain.ErrNotFound) {
				t.Fatalf("got %v", err)
			}
			if _, err := r.Get(id); !errors.Is(err, domain.ErrNotFound) {
				t.Fatalf("update created a ticket: %v", err)
			}
		}},
		{"malformed ids are ErrInvalidID everywhere", func(t *testing.T, r domain.TicketRepository) {
			bad := domain.Ticket{ID: "../../etc/passwd", Owner: "ana", IssuedAt: 1, ExpiresAt: 2}
			if err := r.Create(bad); !errors.Is(err, domain.ErrInvalidID) {
				t.Fatalf("create: %v", err)
			}
			if err := r.Update(bad); !errors.Is(err, domain.ErrInvalidID) {
				t.Fatalf("update: %v", err)
			}
			if _, err := r.Get("../x"); !errors.Is(err, domain.ErrInvalidID) {
				t.Fatalf("get: %v", err)
			}
		}},
		{"tickets are independent", func(t *testing.T, r domain.TicketRepository) {
			a, b := ticket(t, "00000000000000a1"), ticket(t, "00000000000000b2")
			if err := r.Create(a); err != nil {
				t.Fatal(err)
			}
			if err := r.Create(b); err != nil {
				t.Fatal(err)
			}
			red, _ := a.Redeem(1001)
			if err := r.Update(red); err != nil {
				t.Fatal(err)
			}
			if got, _ := r.Get(b.ID); got.Redeemed {
				t.Fatal("updating one ticket changed another")
			}
		}},
	}
	if reopen != nil {
		cases = append(cases, struct {
			name string
			run  func(t *testing.T, r domain.TicketRepository)
		}{"created and updated tickets survive a reopen", func(t *testing.T, r domain.TicketRepository) {
			a, b := ticket(t, "00000000000000a1"), ticket(t, "00000000000000b2")
			for _, tk := range []domain.Ticket{a, b} {
				if err := r.Create(tk); err != nil {
					t.Fatal(err)
				}
			}
			redeemed, err := a.Redeem(1001)
			if err != nil {
				t.Fatal(err)
			}
			if err := r.Update(redeemed); err != nil {
				t.Fatal(err)
			}
			r = reopen(t, r)
			if got, err := r.Get(a.ID); err != nil || got != redeemed {
				t.Fatalf("a after reopen: %+v, %v", got, err)
			}
			if got, err := r.Get(b.ID); err != nil || got != b {
				t.Fatalf("b after reopen: %+v, %v", got, err)
			}
			if err := r.Create(a); !errors.Is(err, domain.ErrDuplicateID) {
				t.Fatalf("duplicate after reopen: %v", err)
			}
		}})
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { c.run(t, f(t)) })
	}
}
