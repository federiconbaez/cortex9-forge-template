package sim

import (
	"errors"
	"strconv"
	"strings"
	"testing"
	"testing/quick"
	"time"
)

func put(id int, call, ret Time, key, val string) HistoryOp {
	op := HistoryOp{ID: id, Client: NodeID("c" + strconv.Itoa(id)), Call: call, Return: ret, Input: KVPut(key, val)}
	op.Pending = ret == Never
	return op
}

func get(id int, call, ret Time, key, out string) HistoryOp {
	op := HistoryOp{ID: id, Client: NodeID("c" + strconv.Itoa(id)), Call: call, Return: ret, Input: KVGet(key), Output: out}
	op.Pending = ret == Never
	return op
}

func mustCheck(t *testing.T, h History) CheckResult {
	t.Helper()
	res, err := Check(KVModel(), h, Options{})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestCheckKnownHistories(t *testing.T) {
	cases := []struct {
		name string
		h    History
		want Verdict
	}{
		{"empty", nil, Linearizable},
		{"read absent", History{get(1, 0, 1, "k", KVAbsent)}, Linearizable},
		{"sequential", History{put(1, 0, 1, "k", "a"), get(2, 2, 3, "k", "a")}, Linearizable},
		{"concurrent either order", History{put(1, 0, 5, "k", "a"), get(2, 1, 2, "k", KVAbsent), get(3, 3, 4, "k", "a")}, Linearizable},
		{"pending put may apply", History{put(1, 0, Never, "k", "a"), get(2, 5, 6, "k", "a")}, Linearizable},
		{"pending put may not apply", History{put(1, 0, Never, "k", "a"), get(2, 5, 6, "k", KVAbsent)}, Linearizable},
		{"pending get is unconstrained", History{get(1, 0, Never, "k", ""), get(2, 5, 6, "k", KVAbsent)}, Linearizable},
		{"keys are independent", History{put(1, 0, 1, "x", "a"), get(2, 2, 3, "y", KVAbsent)}, Linearizable},
		{"equal times are concurrent", History{put(1, 0, 3, "k", "a"), get(2, 3, 4, "k", KVAbsent)}, Linearizable},
		// planted non-linearizable histories
		{"stale read after completed put", History{put(1, 0, 1, "k", "a"), get(2, 2, 3, "k", KVAbsent)}, NotLinearizable},
		{"new value then old value", History{put(1, 0, 10, "k", "a"), get(2, 1, 2, "k", "a"), get(3, 3, 4, "k", KVAbsent)}, NotLinearizable},
		{"read of an overwritten value", History{put(1, 0, 1, "k", "a"), put(2, 2, 3, "k", "b"), get(3, 4, 5, "k", "a")}, NotLinearizable},
		{"read of a value never written", History{put(1, 0, 1, "k", "a"), get(2, 2, 3, "k", "zzz")}, NotLinearizable},
		{"read before the write was invoked", History{get(1, 0, 1, "k", "a"), put(2, 2, 3, "k", "a")}, NotLinearizable},
	}
	for _, c := range cases {
		res := mustCheck(t, c.h)
		if res.Verdict != c.want {
			t.Errorf("%s: got %v want %v", c.name, res.Verdict, c.want)
		}
		if c.want == NotLinearizable && res.Partition != "k" {
			t.Errorf("%s: failing partition %q", c.name, res.Partition)
		}
		if bruteForce(c.h) != (c.want == Linearizable) {
			t.Errorf("%s: brute force disagrees with the table", c.name)
		}
	}
}

func TestPlantedNonLinearizableHistoryIsRejectedAndNamesItsPartition(t *testing.T) {
	// Two keys; only "b" is broken, so the verdict must blame "b" and not "a".
	h := History{
		put(1, 0, 1, "a", "x"), get(2, 2, 3, "a", "x"),
		put(3, 0, 1, "b", "y"), put(4, 2, 3, "b", "z"), get(5, 4, 5, "b", "y"),
	}
	res := mustCheck(t, h)
	if res.Verdict != NotLinearizable || res.Partition != "b" || res.Ops != 5 {
		t.Fatalf("got %+v", res)
	}
}

// bruteForce enumerates every order over the whole KV that respects
// real-time precedence; pending ops may be left out. Test oracle for small histories.
func bruteForce(h History) bool {
	type kv = map[string]string
	ops := append(History(nil), h...)
	placed := make([]bool, len(ops))
	var dfs func(state kv) bool
	dfs = func(state kv) bool {
		allDone := true
		for i, o := range ops {
			if !placed[i] && !o.Pending {
				allDone = false
			}
		}
		if allDone {
			return true
		}
		for i, o := range ops {
			if placed[i] {
				continue
			}
			ready := true
			for j, p := range ops {
				if j != i && !placed[j] && !p.Pending && p.Return < o.Call {
					ready = false
				}
			}
			if !ready {
				continue
			}
			f := strings.Fields(o.Input)
			next := state
			if f[0] == "put" {
				next = kv{}
				for k, v := range state {
					next[k] = v
				}
				next[f[1]] = f[2]
			} else if !o.Pending {
				v, ok := state[f[1]]
				if !ok {
					v = KVAbsent
				}
				if v != o.Output {
					continue
				}
			}
			placed[i] = true
			ok := dfs(next)
			placed[i] = false
			if ok {
				return true
			}
		}
		return false
	}
	return dfs(kv{})
}

func randomHistory(r *Rand) History {
	n := 1 + r.Intn(7)
	h := make(History, 0, n)
	vals := []string{"1", "2", "3"}
	for i := 1; i <= n; i++ {
		call := Time(r.Range(0, 20))
		ret := call + Time(r.Range(0, 10))
		if r.Chance(150) {
			ret = Never
		}
		key := []string{"a", "b"}[r.Intn(2)]
		if r.Chance(500) {
			h = append(h, put(i, call, ret, key, vals[r.Intn(3)]))
		} else {
			h = append(h, get(i, call, ret, key, append([]string{KVAbsent}, vals...)[r.Intn(4)]))
		}
	}
	return h
}

func TestCheckerAgreesWithBruteForceProperty(t *testing.T) {
	yes, no := 0, 0
	prop := func(seed uint64) bool {
		h := randomHistory(NewRand(seed))
		res, err := Check(KVModel(), h, Options{})
		if err != nil {
			return false
		}
		if res.Verdict == Linearizable {
			yes++
		} else {
			no++
		}
		return (res.Verdict == Linearizable) == bruteForce(h)
	}
	if err := quick.Check(prop, &quick.Config{MaxCount: 3000}); err != nil {
		t.Fatal(err)
	}
	if yes < 100 || no < 100 {
		t.Fatalf("generator unbalanced: %d linearizable, %d not", yes, no)
	}
	t.Logf("checker == brute force on 3000 histories (%d linearizable, %d not)", yes, no)
}

// fromSequentialRun builds a history that is linearizable by construction:
// it executes random ops one by one on a real map (the linearization order)
// and then widens each op's interval around its point without ever
// letting a later point precede an earlier one.
func fromSequentialRun(r *Rand, n int) History {
	state := map[string]string{}
	h := make(History, 0, n)
	for i := 1; i <= n; i++ {
		point := Time(i * 10)
		call := point - Time(r.Range(0, 25))
		if call < 0 {
			call = 0
		}
		ret := point + Time(r.Range(0, 25))
		key := []string{"a", "b", "c"}[r.Intn(3)]
		if r.Chance(500) {
			v := "v" + strconv.Itoa(i)
			state[key] = v
			h = append(h, put(i, call, ret, key, v))
		} else {
			out, ok := state[key]
			if !ok {
				out = KVAbsent
			}
			h = append(h, get(i, call, ret, key, out))
		}
	}
	return h
}

func TestHistoriesFromASequentialRunAreAlwaysAcceptedProperty(t *testing.T) {
	prop := func(seed uint64, size uint8) bool {
		h := fromSequentialRun(NewRand(seed), int(size)%60+1)
		res, err := Check(KVModel(), h, Options{})
		return err == nil && res.Verdict == Linearizable
	}
	if err := quick.Check(prop, &quick.Config{MaxCount: 500}); err != nil {
		t.Fatal(err)
	}
}

func TestCorruptingOneReadOfASequentialRunIsUsuallyRejectedProperty(t *testing.T) {
	rejected, tried := 0, 0
	for seed := uint64(1); seed <= 300; seed++ {
		r := NewRand(seed)
		h := fromSequentialRun(r, 40)
		// Make every interval tight so that the real-time order is total.
		for i := range h {
			h[i].Call, h[i].Return = Time(i*10), Time(i*10+1)
		}
		var reads []int
		for i, op := range h {
			if strings.HasPrefix(op.Input, "get") {
				reads = append(reads, i)
			}
		}
		if len(reads) == 0 {
			continue
		}
		i := reads[r.Intn(len(reads))]
		h[i].Output = "never-written"
		tried++
		if mustCheck(t, h).Verdict == NotLinearizable {
			rejected++
		}
	}
	if tried == 0 || rejected != tried {
		t.Fatalf("with a total real-time order every corrupted read must be rejected: %d of %d", rejected, tried)
	}
}

func TestSizeBoundAndBudget(t *testing.T) {
	var big History
	for i := 1; i <= 5; i++ {
		big = append(big, put(i, Time(i*2), Time(i*2+1), "k", "v"+strconv.Itoa(i)))
	}
	if _, err := Check(KVModel(), big, Options{MaxOps: 4}); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("want ErrTooLarge, got %v", err)
	}
	// Different keys are different partitions: 5 ops over 5 keys fit a bound of 1.
	var spread History
	for i := 1; i <= 5; i++ {
		spread = append(spread, put(i, Time(i*2), Time(i*2+1), "k"+strconv.Itoa(i), "v"))
	}
	if res, err := Check(KVModel(), spread, Options{MaxOps: 1}); err != nil || res.Verdict != Linearizable {
		t.Fatalf("partitioned history should fit: %+v %v", res, err)
	}
	// A budget of one configuration cannot decide a two-op history.
	res, err := Check(KVModel(), History{put(1, 0, 1, "k", "a"), get(2, 2, 3, "k", "a")}, Options{MaxExplored: 1})
	if err != nil || res.Verdict != Unknown || res.Partition != "k" {
		t.Fatalf("want Unknown on an exhausted budget, got %+v %v", res, err)
	}
	if DefaultMaxOps != 256 || DefaultMaxExplored != 2_000_000 {
		t.Fatal("documented bounds changed; update the comment and the README")
	}
}

func TestCheckerScalesOnSequentialAndConcurrentHistories(t *testing.T) {
	// 1. DefaultMaxOps sequential operations on one key: the search is linear.
	seq := make(History, 0, DefaultMaxOps)
	for i := 1; i <= DefaultMaxOps; i++ {
		seq = append(seq, put(i, Time(i*3), Time(i*3+1), "k", "v"+strconv.Itoa(i%7)))
	}
	start := time.Now()
	res := mustCheck(t, seq)
	if res.Verdict != Linearizable {
		t.Fatalf("sequential history: %+v", res)
	}
	t.Logf("sequential %d ops: %v, explored %d", len(seq), time.Since(start), res.Explored)

	// 2. Fully overlapping puts followed by a read that only the last put can satisfy.
	// Every put is concurrent with every other, which is the hard shape.
	for _, n := range []int{8, 12, 16} {
		var h History
		for i := 1; i <= n; i++ {
			h = append(h, put(i, 0, 1000, "k", "v"+strconv.Itoa(i)))
		}
		h = append(h, get(n+1, 2000, 2001, "k", "v1"))
		start := time.Now()
		res, err := Check(KVModel(), h, Options{})
		if err != nil || res.Verdict != Linearizable {
			t.Fatalf("overlapping n=%d: %+v %v", n, res, err)
		}
		t.Logf("overlapping %d puts + 1 get: %v, explored %d", n, time.Since(start), res.Explored)
	}
}

// Documented limit: 20 fully concurrent writers exhaust even the default
// budget (2,000,000 configurations, about 6 s measured), so the verdict is
// Unknown rather than a guess. A smaller budget makes the test fast.
func TestHardConcurrentShapeEndsInUnknownNotAGuess(t *testing.T) {
	var h History
	for i := 1; i <= 20; i++ {
		h = append(h, put(i, 0, 1000, "k", "v"+strconv.Itoa(i)))
	}
	h = append(h, get(21, 2000, 2001, "k", "v1"))
	res, err := Check(KVModel(), h, Options{MaxExplored: 50_000})
	if err != nil || res.Verdict != Unknown {
		t.Fatalf("got %+v %v", res, err)
	}
}

func TestHistoryValidateFormatAndRecorder(t *testing.T) {
	if err := (History{{ID: 1}, {ID: 1}}).Validate(); !errors.Is(err, ErrInvalidHistory) {
		t.Fatalf("duplicate id: %v", err)
	}
	if err := (History{{ID: 1, Call: -1}}).Validate(); !errors.Is(err, ErrInvalidHistory) {
		t.Fatalf("negative call: %v", err)
	}
	if err := (History{{ID: 1, Call: 5, Return: 4}}).Validate(); !errors.Is(err, ErrInvalidHistory) {
		t.Fatalf("return before call: %v", err)
	}
	if _, err := Check(KVModel(), History{{ID: 1}, {ID: 1}}, Options{}); !errors.Is(err, ErrInvalidHistory) {
		t.Fatalf("Check must validate: %v", err)
	}

	var rec Recorder
	a := rec.Invoke("c1", 3, KVPut("k", "v"))
	b := rec.Invoke("c2", 4, KVGet("k"))
	rec.Return(a, 7, "")
	rec.Return(a, 99, "ignored") // a retransmitted reply must not move the return
	rec.Return(0, 1, "x")        // unknown ids are ignored
	rec.Return(77, 1, "x")
	h := rec.History()
	if h[0].Pending || h[0].Return != 7 || !h[1].Pending || b != 2 {
		t.Fatalf("recorder state: %+v", h)
	}
	want := "1 c1 3 7 put k v => \n2 c2 4 pending get k => ?\n"
	if h.Format() != want {
		t.Fatalf("format:\n%q\nwant\n%q", h.Format(), want)
	}
	h[0].Input = "mutated"
	if rec.History()[0].Input == "mutated" {
		t.Fatal("History must return a copy")
	}
	for v, s := range map[Verdict]string{Linearizable: "linearizable", NotLinearizable: "not linearizable", Unknown: "unknown", 0: "invalid"} {
		if v.String() != s {
			t.Errorf("Verdict(%d).String() = %q", v, v.String())
		}
	}
}

func TestKVModelRejectsMalformedInputs(t *testing.T) {
	m := KVModel()
	for _, in := range []string{"", "put k", "put k -", "get", "del k", "put k v extra"} {
		if ok, _ := m.Step("", HistoryOp{Input: in}); ok {
			t.Errorf("%q accepted", in)
		}
	}
	if got := m.Partition(HistoryOp{Input: "bogus"}); got != "" {
		t.Errorf("partition of malformed input: %q", got)
	}
}

func TestExploredBudgetBoundaryIsInclusive(t *testing.T) {
	h := History{put(1, 0, 1, "k", "a"), get(2, 2, 3, "k", "a")}
	full := mustCheck(t, h)
	if full.Verdict != Linearizable || full.Explored != 2 {
		t.Fatalf("baseline: %+v", full)
	}
	if res, _ := Check(KVModel(), h, Options{MaxExplored: full.Explored}); res.Verdict != Linearizable {
		t.Fatalf("a budget equal to the work needed must suffice: %+v", res)
	}
	if res, _ := Check(KVModel(), h, Options{MaxExplored: full.Explored - 1}); res.Verdict != Unknown {
		t.Fatalf("one configuration less must give Unknown: %+v", res)
	}
}

func TestRecorderAcceptsTheLastAndOnlyTheLastValidID(t *testing.T) {
	var rec Recorder
	only := rec.Invoke("c1", 1, KVGet("k"))
	rec.Return(only+1, 2, "x") // one past the end is ignored
	if !rec.History()[0].Pending {
		t.Fatal("an id past the end must be ignored")
	}
	rec.Return(only, 2, KVAbsent) // the last valid id is accepted
	if h := rec.History()[0]; h.Pending || h.Output != KVAbsent {
		t.Fatalf("last id not recorded: %+v", h)
	}
}

func TestExploreVisitsConsecutiveSeedsStartingAtFrom(t *testing.T) {
	var seen []uint64
	sc := func(seed uint64) (*Sim, []Invariant, error) {
		seen = append(seen, seed)
		s, err := NewSim(Config{Seed: seed, Horizon: 5, Plan: NoFaults()})
		return s, nil, err
	}
	if _, err := Explore(sc, 10, 4); err != nil {
		t.Fatal(err)
	}
	want := []uint64{10, 11, 12, 13}
	if len(seen) != 4 {
		t.Fatalf("seeds: %v", seen)
	}
	for i := range want {
		if seen[i] != want[i] {
			t.Fatalf("seeds: %v, want %v", seen, want)
		}
	}
}
