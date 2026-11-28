package sim

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"testing"
)

// sender retransmits message "m<k>" until it sees the matching ack. Its
// progress lives in storage, so a restart resumes where it was.
type sender struct {
	peer  NodeID
	total int
}

func (s *sender) next(env Env) int {
	v, _ := env.Storage().Get("acked")
	n, _ := strconv.Atoi(v)
	return n
}

func (s *sender) push(env Env) {
	if n := s.next(env); n < s.total {
		env.Send(s.peer, []byte("m"+strconv.Itoa(n)))
		env.After(Duration(10+env.Rand().Intn(10)), 1)
	}
}

func (s *sender) Start(env Env) { s.push(env) }
func (s *sender) Receive(env Env, _ NodeID, p []byte) {
	if k, ok := strings.CutPrefix(string(p), "ack"); ok {
		if n, err := strconv.Atoi(k); err == nil && n == s.next(env) {
			env.Storage().Apply([]KV{{"acked", strconv.Itoa(n + 1)}})
			s.push(env)
		}
	}
}
func (s *sender) Timer(env Env, _ uint64) { s.push(env) }

// receiver applies each message; with dedupe it applies each id once.
type receiver struct{ dedupe bool }

func (r *receiver) Start(Env) {}
func (r *receiver) Receive(env Env, from NodeID, p []byte) {
	id := string(p)
	_, seen := env.Storage().Get("seen/" + id)
	if !seen || !r.dedupe {
		v, _ := env.Storage().Get("applied")
		n, _ := strconv.Atoi(v)
		env.Storage().Apply([]KV{{"seen/" + id, "1"}, {"applied", strconv.Itoa(n + 1)}})
	}
	env.Send(from, []byte("ack"+strings.TrimPrefix(id, "m")))
}
func (r *receiver) Timer(Env, uint64) {}

const msgs = 5

func scenario(dedupe bool, plan FaultPlan) Scenario {
	return func(seed uint64) (*Sim, []Invariant, error) {
		s, err := NewSim(Config{Seed: seed, Horizon: 4000, Plan: plan})
		if err != nil {
			return nil, nil, err
		}
		sst, rst := &mapStorage{m: map[string]string{}}, &mapStorage{m: map[string]string{}}
		if err := s.AddNode("a-sender", func() Process { return &sender{peer: "b-recv", total: msgs} }, sst, true); err != nil {
			return nil, nil, err
		}
		if err := s.AddNode("b-recv", func() Process { return &receiver{dedupe: dedupe} }, rst, true); err != nil {
			return nil, nil, err
		}
		return s, []Invariant{
			{Name: "applied-exactly-once", Check: func(*Sim) error {
				v, _ := rst.Get("applied")
				if n, _ := strconv.Atoi(v); n != msgs {
					return fmt.Errorf("applied=%d, want %d", n, msgs)
				}
				return nil
			}},
		}, nil
	}
}

var noisy = FaultPlan{
	MinDelay: 1, MaxDelay: 8, Drop: 150, Dup: 250, Reorder: 150, ReorderExtra: 20,
	Crash: 100, CrashEvery: 60, RestartMin: 10, RestartMax: 50, MaxCrashed: 1,
}

func TestExploreCorrectSystemHoldsUnderFaults(t *testing.T) {
	fails, err := Explore(scenario(true, noisy), 1, 300)
	if err != nil {
		t.Fatal(err)
	}
	if len(fails) != 0 {
		t.Fatalf("unexpected failures, first: %s", fails[0].Repro())
	}
}

func TestExploreFindsPlantedDuplicateBug(t *testing.T) {
	fails, err := Explore(scenario(false, noisy), 1, 300)
	if err != nil {
		t.Fatal(err)
	}
	if len(fails) == 0 {
		t.Fatal("the planted no-dedupe bug was not found in 300 seeds")
	}
	f := fails[0]
	if f.Invariant != "applied-exactly-once" || f.Seed == 0 || len(f.Trace) == 0 {
		t.Fatalf("bad failure report: %+v", f)
	}
	if !strings.Contains(f.Repro(), fmt.Sprintf("seed=%d", f.Seed)) {
		t.Fatalf("repro line lacks the seed: %s", f.Repro())
	}
	// The same seed reproduces the same failure and the same trace.
	again, err := Explore(scenario(false, noisy), f.Seed, 1)
	if err != nil || len(again) == 0 || again[0].Trace.Digest() != f.Trace.Digest() {
		t.Fatalf("seed %d did not reproduce: %v %v", f.Seed, err, again)
	}
}

func TestExploreReportsBuildAndRunErrors(t *testing.T) {
	boom := errors.New("boom")
	if _, err := Explore(func(uint64) (*Sim, []Invariant, error) { return nil, nil, boom }, 1, 1); !errors.Is(err, boom) {
		t.Fatalf("want build error, got %v", err)
	}
	// A scenario whose Sim was already run makes Run fail the second time.
	sc := func(seed uint64) (*Sim, []Invariant, error) {
		s, err := NewSim(Config{Seed: seed, Horizon: 10, Plan: NoFaults()})
		if err != nil {
			return nil, nil, err
		}
		if err := s.Run(); err != nil {
			return nil, nil, err
		}
		return s, nil, nil
	}
	if _, err := Explore(sc, 1, 1); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("want ErrInvalidConfig from second Run, got %v", err)
	}
}

func TestStandardInvariantsDetectViolations(t *testing.T) {
	s, err := NewSim(Config{Seed: 1, Horizon: 10, Plan: NoFaults()})
	if err != nil {
		t.Fatal(err)
	}
	s.trace = Trace{{At: 5}, {At: 3}}
	s.push(&event{at: 1, kind: evHeal})
	got := map[string]bool{}
	for _, inv := range StandardInvariants() {
		if inv.Check(s) != nil {
			got[inv.Name] = true
		}
	}
	if !got["scheduler-drained"] || !got["trace-time-monotonic"] {
		t.Fatalf("violations not detected: %v", got)
	}
}
