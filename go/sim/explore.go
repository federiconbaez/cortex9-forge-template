package sim

import (
	"fmt"
)

// Invariant is a named property checked after a run finishes.
type Invariant struct {
	Name  string
	Check func(s *Sim) error
}

// Scenario builds a fresh, fully wired simulation for a seed and returns
// the invariants that must hold at the end of the run.
type Scenario func(seed uint64) (*Sim, []Invariant, error)

// Failure is one violated invariant with everything needed to reproduce it.
type Failure struct {
	Seed      uint64
	Invariant string
	Err       error
	Trace     Trace
}

// Repro is the one-line hint printed for a failure.
func (f Failure) Repro() string {
	return fmt.Sprintf("seed=%d invariant=%s: %v", f.Seed, f.Invariant, f.Err)
}

// StandardInvariants hold for every correct run of the scheduler.
func StandardInvariants() []Invariant {
	return []Invariant{
		{Name: "scheduler-drained", Check: func(s *Sim) error {
			if n := s.PendingWithinHorizon(); n != 0 {
				return fmt.Errorf("%d events left within the horizon", n)
			}
			return nil
		}},
		{Name: "trace-time-monotonic", Check: func(s *Sim) error {
			var prev Time
			for i, e := range s.Trace() {
				if e.At < prev {
					return fmt.Errorf("trace line %d goes back in time (%d < %d)", i, e.At, prev)
				}
				prev = e.At
			}
			return nil
		}},
	}
}

// Explore runs count consecutive seeds starting at from. It returns every
// invariant violation found; the error is non-nil only if a scenario cannot
// be built or a run fails for a non-invariant reason.
func Explore(sc Scenario, from uint64, count int) ([]Failure, error) {
	var out []Failure
	for i := 0; i < count; i++ {
		seed := from + uint64(i)
		s, invs, err := sc(seed)
		if err != nil {
			return out, fmt.Errorf("seed %d: build: %w", seed, err)
		}
		if err := s.Run(); err != nil {
			return out, fmt.Errorf("seed %d: run: %w", seed, err)
		}
		for _, inv := range append(StandardInvariants(), invs...) {
			if err := inv.Check(s); err != nil {
				out = append(out, Failure{Seed: seed, Invariant: inv.Name, Err: err, Trace: s.Trace()})
			}
		}
	}
	return out, nil
}
