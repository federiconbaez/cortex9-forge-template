package app_test

import (
	"errors"
	"path/filepath"
	"testing"
	"testing/quick"

	"github.com/federiconbaez/cortex9-forge-template/go/internal/adapters/filestore"
	"github.com/federiconbaez/cortex9-forge-template/go/internal/adapters/memory"
	"github.com/federiconbaez/cortex9-forge-template/go/internal/app"
	"github.com/federiconbaez/cortex9-forge-template/go/internal/domain"
)

func setup(values ...uint64) (*app.Service, *memory.ManualClock, *memory.Repo) {
	repo, clock := memory.NewRepo(), &memory.ManualClock{T: 1000}
	return app.NewService(repo, clock, &memory.SeqRand{Values: values}), clock, repo
}

func TestIssueStoresTicketWithClockAndRandom(t *testing.T) {
	svc, _, repo := setup(0xabc)
	tk, err := svc.Issue("ana", 60)
	if err != nil {
		t.Fatal(err)
	}
	if tk.ID != "0000000000000abc" || tk.IssuedAt != 1000 || tk.ExpiresAt != 1060 {
		t.Fatalf("unexpected ticket %+v", tk)
	}
	if got, err := repo.Get(tk.ID); err != nil || got != tk {
		t.Fatalf("not stored: %+v %v", got, err)
	}
}

func TestIssueRejectsInvalidInputWithoutStoring(t *testing.T) {
	svc, _, _ := setup(1)
	if _, err := svc.Issue("", 60); !errors.Is(err, domain.ErrInvalidOwner) {
		t.Fatalf("owner: %v", err)
	}
	if _, err := svc.Issue("ana", 0); !errors.Is(err, domain.ErrInvalidTTL) {
		t.Fatalf("ttl: %v", err)
	}
}

func TestIssueRetriesOnIDCollisionThenSucceeds(t *testing.T) {
	svc, _, _ := setup(7, 7, 8) // second draw collides, third is free
	first, err := svc.Issue("ana", 60)
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.Issue("beto", 60)
	if err != nil {
		t.Fatalf("collision was not retried: %v", err)
	}
	if first.ID == second.ID || second.ID != "0000000000000008" {
		t.Fatalf("ids: %s %s", first.ID, second.ID)
	}
}

func TestIssueGivesUpAfterMaxAttempts(t *testing.T) {
	svc, _, _ := setup(7) // SeqRand repeats 7 forever
	if _, err := svc.Issue("ana", 60); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Issue("beto", 60); !errors.Is(err, domain.ErrDuplicateID) {
		t.Fatalf("want ErrDuplicateID after %d attempts, got %v", app.MaxIDAttempts, err)
	}
}

type countingRand struct{ draws int }

func (c *countingRand) Uint64() uint64 { c.draws++; return 7 }

func TestIssueDrawsExactlyMaxIDAttemptsBeforeGivingUp(t *testing.T) {
	rnd := &countingRand{}
	svc := app.NewService(memory.NewRepo(), &memory.ManualClock{T: 1}, rnd)
	if _, err := svc.Issue("ana", 60); err != nil {
		t.Fatal(err)
	}
	rnd.draws = 0
	if _, err := svc.Issue("beto", 60); !errors.Is(err, domain.ErrDuplicateID) {
		t.Fatalf("got %v", err)
	}
	if rnd.draws != app.MaxIDAttempts {
		t.Fatalf("drew %d ids, want %d", rnd.draws, app.MaxIDAttempts)
	}
}

type failingRepo struct{ domain.TicketRepository }

var errDisk = errors.New("disk on fire")

func (failingRepo) Create(domain.Ticket) error { return errDisk }
func (failingRepo) Update(domain.Ticket) error { return errDisk }

func TestRepositoryFailuresArePropagatedNotRetried(t *testing.T) {
	svc := app.NewService(failingRepo{memory.NewRepo()}, &memory.ManualClock{T: 1}, &memory.SeqRand{Values: []uint64{1}})
	if _, err := svc.Issue("ana", 60); !errors.Is(err, errDisk) {
		t.Fatalf("issue: %v", err)
	}
	// Redeem needs a stored ticket, so seed the inner repo directly.
	inner := memory.NewRepo()
	tk, _ := domain.Issue("00000000000000aa", "ana", 1, 60)
	_ = inner.Create(tk)
	svc = app.NewService(failingRepo{inner}, &memory.ManualClock{T: 2}, &memory.SeqRand{})
	if _, err := svc.Redeem(string(tk.ID)); !errors.Is(err, errDisk) {
		t.Fatalf("redeem: %v", err)
	}
}

func TestRedeemLifecycle(t *testing.T) {
	svc, clock, _ := setup(0x10, 0x20)
	a, _ := svc.Issue("ana", 60)
	b, _ := svc.Issue("beto", 60)

	clock.Advance(30)
	red, err := svc.Redeem(string(a.ID))
	if err != nil || !red.Redeemed || red.RedeemedAt != 1030 {
		t.Fatalf("redeem: %+v %v", red, err)
	}
	if _, err := svc.Redeem(string(a.ID)); !errors.Is(err, domain.ErrAlreadyRedeemed) {
		t.Fatalf("second redeem: %v", err)
	}
	clock.Advance(30)
	if _, err := svc.Redeem(string(b.ID)); !errors.Is(err, domain.ErrExpired) {
		t.Fatalf("expired redeem: %v", err)
	}
	if got, _ := svc.Get(string(b.ID)); got.Redeemed {
		t.Fatal("a failed redeem must not change the ticket")
	}
	if _, err := svc.Redeem("0000000000000999"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing: %v", err)
	}
	if _, err := svc.Redeem("../etc"); !errors.Is(err, domain.ErrInvalidID) {
		t.Fatalf("invalid: %v", err)
	}
	if _, err := svc.Get("nope"); !errors.Is(err, domain.ErrInvalidID) {
		t.Fatalf("get invalid: %v", err)
	}
	if _, err := svc.Get("0000000000000999"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("get missing: %v", err)
	}
}

// The service must behave the same on the fake and on the real adapter.
func TestServiceBehavesTheSameOnFakeAndFileStore(t *testing.T) {
	prop := func(seed uint64, ops []uint8) bool {
		fs, err := filestore.New(filepath.Join(t.TempDir(), "t"))
		if err != nil {
			return false
		}
		defer func() { _ = fs.Close() }()
		run := func(repo domain.TicketRepository) []string {
			clock := &memory.ManualClock{T: 5000}
			svc := app.NewService(repo, clock, &memory.SplitMix{State: seed})
			var ids []string
			var log []string
			for _, op := range ops {
				switch op % 3 {
				case 0:
					tk, err := svc.Issue("ana", int64(op%7)+1)
					log = append(log, "issue:"+string(tk.ID)+":"+errStr(err))
					if err == nil {
						ids = append(ids, string(tk.ID))
					}
				case 1:
					if len(ids) > 0 {
						_, err := svc.Redeem(ids[int(op)%len(ids)])
						log = append(log, "redeem:"+errStr(err))
					}
				default:
					clock.Advance(int64(op % 4))
				}
			}
			return log
		}
		a, b := run(memory.NewRepo()), run(fs)
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	}
	if err := quick.Check(prop, &quick.Config{MaxCount: 100}); err != nil {
		t.Fatal(err)
	}
}

func errStr(err error) string {
	if err == nil {
		return "ok"
	}
	return err.Error()
}
