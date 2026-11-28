package sim

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Linearizability checking, Wing & Gong / Lowe style (the search Porcupine
// popularised): walk the real-time ordered call/return events, try to
// linearize each call against a sequential Model, lift linearized operations
// out of the list and backtrack when stuck. A cache of (linearized set,
// state) prunes revisits.
//
// Size bound. The problem is NP-complete, so the checker is bounded:
//   - at most DefaultMaxOps operations per partition (ErrTooLarge above that);
//   - at most DefaultMaxExplored configurations per partition; past that the
//     verdict is Unknown, never a guess.
//
// Both limits can be changed through Options. Measured on the box (see
// TestCheckerScalesOnSequentialAndConcurrentHistories and
// TestHardConcurrentShapeEndsInUnknownNotAGuess): 256 sequential operations
// take about 0.1 ms; 16 fully concurrent writes plus a read take about 0.4 s
// (246k configurations); 20 fully concurrent writes exhaust the default
// budget (about 6 s) and end in Unknown. Real histories with a few clients
// are far from that shape; histories with dozens of mutually concurrent
// writes to one key are not supported.
const (
	DefaultMaxOps      = 256
	DefaultMaxExplored = 2_000_000
)

// ErrTooLarge is returned when a partition has more operations than Options.MaxOps.
var ErrTooLarge = errors.New("sim: history partition exceeds the checker size bound")

// HistoryOp is one recorded operation. Input and Output are opaque strings
// interpreted only by the Model. A Pending operation never returned: it may
// or may not have taken effect, and its Output is unknown.
type HistoryOp struct {
	ID      int
	Client  NodeID
	Call    Time
	Return  Time // ignored when Pending
	Pending bool
	Input   string
	Output  string
}

// History is the set of operations recorded during a run.
type History []HistoryOp

// Model is a sequential specification.
type Model struct {
	// Init returns the initial state. States are canonical strings: two equal
	// states must be equal strings, because the cache keys on them.
	Init func() string
	// Step applies op to state and reports whether op's Output is legal there
	// and the next state. For a Pending op, Output is unknown: Step must
	// accept it in every state it could have run (a Pending op is always
	// linearized after every completed one that it can be, so accepting it
	// means "it may have taken effect").
	Step func(state string, op HistoryOp) (ok bool, next string)
	// Partition maps an op to an independent sub-history (for example a key).
	// Linearizability is local, so partitions are checked separately. Nil
	// means a single partition.
	Partition func(op HistoryOp) string
}

// Verdict is the outcome of Check.
type Verdict uint8

// Verdicts. Unknown means the exploration budget ran out.
const (
	Linearizable Verdict = iota + 1
	NotLinearizable
	Unknown
)

func (v Verdict) String() string {
	switch v {
	case Linearizable:
		return "linearizable"
	case NotLinearizable:
		return "not linearizable"
	case Unknown:
		return "unknown"
	}
	return "invalid"
}

// Options bound the search. Zero values select the defaults.
type Options struct {
	MaxOps      int
	MaxExplored int
}

// CheckResult is the verdict of the checker.
type CheckResult struct {
	Verdict   Verdict
	Partition string // first partition (sorted) that is not linearizable or unknown
	Ops       int    // operations considered
	Explored  int    // configurations explored across all partitions
}

// Validate checks the structural sanity of h: unique ids, no return before call.
func (h History) Validate() error {
	seen := map[int]bool{}
	for _, op := range h {
		switch {
		case seen[op.ID]:
			return fmt.Errorf("%w: op %d: duplicate id", ErrInvalidHistory, op.ID)
		case op.Call < 0:
			return fmt.Errorf("%w: op %d: negative call time", ErrInvalidHistory, op.ID)
		case !op.Pending && op.Return < op.Call:
			return fmt.Errorf("%w: op %d: return before call", ErrInvalidHistory, op.ID)
		}
		seen[op.ID] = true
	}
	return nil
}

// Format renders one line per op: "<id> <client> <call> <return|pending> <input> => <output|?>".
func (h History) Format() string {
	var b strings.Builder
	for _, op := range h {
		ret, out := "pending", "?"
		if !op.Pending {
			ret, out = strconv.FormatInt(int64(op.Return), 10), op.Output
		}
		fmt.Fprintf(&b, "%d %s %d %s %s => %s\n", op.ID, op.Client, op.Call, ret, op.Input, out)
	}
	return b.String()
}

// Check decides whether h is linearizable with respect to m.
func Check(m Model, h History, opt Options) (CheckResult, error) {
	if err := h.Validate(); err != nil {
		return CheckResult{}, err
	}
	if opt.MaxOps <= 0 {
		opt.MaxOps = DefaultMaxOps
	}
	if opt.MaxExplored <= 0 {
		opt.MaxExplored = DefaultMaxExplored
	}
	res := CheckResult{Verdict: Linearizable, Ops: len(h)}
	parts := map[string][]HistoryOp{}
	for _, op := range h {
		if op.Pending {
			op.Return = Never
		}
		k := ""
		if m.Partition != nil {
			k = m.Partition(op)
		}
		parts[k] = append(parts[k], op)
	}
	names := make([]string, 0, len(parts))
	for k := range parts {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		if len(parts[k]) > opt.MaxOps {
			return CheckResult{}, fmt.Errorf("%w: partition %q has %d ops, bound is %d", ErrTooLarge, k, len(parts[k]), opt.MaxOps)
		}
	}
	for _, k := range names {
		v, explored := checkPartition(m, parts[k], opt.MaxExplored)
		res.Explored += explored
		if v != Linearizable {
			res.Verdict, res.Partition = v, k
			return res, nil
		}
	}
	return res, nil
}

type entry struct {
	op         int
	isCall     bool
	at         Time
	match      *entry
	prev, next *entry
}

func checkPartition(m Model, ops []HistoryOp, maxExplored int) (Verdict, int) {
	if len(ops) == 0 {
		return Linearizable, 0
	}
	evs := make([]*entry, 0, 2*len(ops))
	for i, op := range ops {
		c := &entry{op: i, isCall: true, at: op.Call}
		r := &entry{op: i, at: op.Return}
		c.match = r
		evs = append(evs, c, r)
	}
	// Calls sort before returns at equal times: such ops are concurrent.
	sort.SliceStable(evs, func(i, j int) bool {
		a, b := evs[i], evs[j]
		if a.at != b.at {
			return a.at < b.at
		}
		if a.isCall != b.isCall {
			return a.isCall
		}
		return a.op < b.op
	})
	head := &entry{}
	cur := head
	for _, e := range evs {
		cur.next, e.prev = e, cur
		cur = e
	}

	type frame struct {
		e     *entry
		state string
	}
	var stack []frame
	lin := make([]uint64, (len(ops)+63)/64)
	cache := map[string]bool{}
	state := m.Init()
	explored := 0
	e := head.next
	for head.next != nil {
		if e.isCall {
			ok, next := m.Step(state, ops[e.op])
			if ok {
				lin[e.op/64] |= 1 << (e.op % 64)
				key := cacheKey(lin, next)
				if !cache[key] {
					cache[key] = true
					explored++
					if explored > maxExplored {
						return Unknown, explored
					}
					stack = append(stack, frame{e, state})
					state = next
					lift(e)
					e = head.next
					continue
				}
				lin[e.op/64] &^= 1 << (e.op % 64)
			}
			e = e.next
			continue
		}
		// A return whose call is still in the list: backtrack.
		if len(stack) == 0 {
			return NotLinearizable, explored
		}
		top := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		state = top.state
		lin[top.e.op/64] &^= 1 << (top.e.op % 64)
		unlift(top.e)
		e = top.e.next
	}
	return Linearizable, explored
}

func lift(e *entry) {
	e.prev.next = e.next
	if e.next != nil {
		e.next.prev = e.prev
	}
	m := e.match
	m.prev.next = m.next
	if m.next != nil {
		m.next.prev = m.prev
	}
}

func unlift(e *entry) {
	m := e.match
	m.prev.next = m
	if m.next != nil {
		m.next.prev = m
	}
	e.prev.next = e
	if e.next != nil {
		e.next.prev = e
	}
}

func cacheKey(lin []uint64, state string) string {
	var b strings.Builder
	for _, w := range lin {
		b.WriteString(strconv.FormatUint(w, 16))
		b.WriteByte('.')
	}
	b.WriteString(state)
	return b.String()
}
