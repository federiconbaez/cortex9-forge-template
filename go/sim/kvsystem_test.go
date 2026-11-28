package sim

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

// A single-server KV spoken to by retrying clients, run under faults, with the
// recorded history checked by the linearizability checker. The correct server
// deduplicates by request id (durably, in the same atomic batch as the write);
// the buggy one re-applies duplicated and delayed puts, which breaks
// linearizability.

type kvServer struct{ dedupe bool }

func (s *kvServer) Start(Env)         {}
func (s *kvServer) Timer(Env, uint64) {}

func (s *kvServer) Receive(env Env, from NodeID, payload []byte) {
	f := strings.Fields(string(payload)) // "<reqid> put k v" | "<reqid> get k"
	if len(f) < 3 || (f[1] == "put" && len(f) < 4) {
		return
	}
	reqID := f[0]
	if s.dedupe {
		if reply, ok := env.Storage().Get("done/" + reqID); ok {
			env.Send(from, []byte(reqID+" "+reply))
			return
		}
	}
	reply := ""
	var batch []KV
	switch f[1] {
	case "put":
		batch = append(batch, KV{"kv/" + f[2], f[3]})
	case "get":
		reply = KVAbsent
		if v, ok := env.Storage().Get("kv/" + f[2]); ok {
			reply = v
		}
	}
	if s.dedupe {
		batch = append(batch, KV{"done/" + reqID, reply})
	}
	if len(batch) > 0 {
		env.Storage().Apply(batch)
	}
	env.Send(from, []byte(reqID+" "+reply))
}

// kvClient runs its script one operation at a time, retransmitting until the
// first reply. It is not crashable, so its progress can live in memory.
type kvClient struct {
	server NodeID
	rec    *Recorder
	script []string // inputs in KVPut/KVGet form
	next   int
	curID  int
	req    string
}

func (c *kvClient) Start(env Env) { c.issue(env) }

func (c *kvClient) issue(env Env) {
	if c.next >= len(c.script) {
		return
	}
	in := c.script[c.next]
	c.curID = c.rec.Invoke(env.Self(), env.Now(), in)
	c.req = string(env.Self()) + "-" + strconv.Itoa(c.next)
	c.send(env)
}

func (c *kvClient) send(env Env) {
	env.Send(c.server, []byte(c.req+" "+c.script[c.next]))
	env.After(Duration(15+env.Rand().Intn(10)), uint64(c.next))
}

func (c *kvClient) Receive(env Env, _ NodeID, payload []byte) {
	f := strings.SplitN(string(payload), " ", 2)
	if len(f) != 2 || f[0] != c.req || c.next >= len(c.script) {
		return // reply to an older request
	}
	out := f[1]
	if strings.HasPrefix(c.script[c.next], "put") {
		out = ""
	}
	c.rec.Return(c.curID, env.Now(), out)
	c.next++
	c.issue(env)
}

func (c *kvClient) Timer(env Env, tag uint64) {
	if int(tag) == c.next && c.next < len(c.script) {
		c.send(env) // still waiting for this request
	}
}

func kvScenario(dedupe bool, plan FaultPlan, results map[uint64]CheckResult) Scenario {
	return func(seed uint64) (*Sim, []Invariant, error) {
		s, err := NewSim(Config{Seed: seed, Horizon: 3000, Plan: plan})
		if err != nil {
			return nil, nil, err
		}
		rec := &Recorder{}
		if err := s.AddNode("srv", func() Process { return &kvServer{dedupe: dedupe} }, &mapStorage{m: map[string]string{}}, true); err != nil {
			return nil, nil, err
		}
		for i, name := range []NodeID{"c1", "c2", "c3"} {
			var script []string
			for j := 0; j < 6; j++ {
				if (i+j)%2 == 0 {
					script = append(script, KVPut("k", fmt.Sprintf("v%d%d", i, j)))
				} else {
					script = append(script, KVGet("k"))
				}
			}
			cl := &kvClient{server: "srv", rec: rec, script: script}
			if err := s.AddNode(name, func() Process { return cl }, &mapStorage{m: map[string]string{}}, false); err != nil {
				return nil, nil, err
			}
		}
		return s, []Invariant{{Name: "kv-linearizable", Check: func(*Sim) error {
			res, err := Check(KVModel(), rec.History(), Options{})
			if err != nil {
				return err
			}
			results[seed] = res
			if res.Verdict != Linearizable {
				return fmt.Errorf("history is %v (partition %q):\n%s", res.Verdict, res.Partition, rec.History().Format())
			}
			return nil
		}}}, nil
	}
}

var kvNoisy = FaultPlan{
	MinDelay: 1, MaxDelay: 8, Drop: 100, Dup: 300, Reorder: 250, ReorderExtra: 40,
	Crash: 60, CrashEvery: 80, RestartMin: 10, RestartMax: 50, MaxCrashed: 1,
}

func TestKVWithDedupeStaysLinearizableUnderFaults(t *testing.T) {
	results := map[uint64]CheckResult{}
	fails, err := Explore(kvScenario(true, kvNoisy, results), 1, 300)
	if err != nil {
		t.Fatal(err)
	}
	if len(fails) != 0 {
		t.Fatalf("unexpected failure: %s", fails[0].Repro())
	}
	ops := 0
	for _, r := range results {
		if r.Verdict != Linearizable {
			t.Fatalf("non-linearizable verdict recorded: %+v", r)
		}
		ops += r.Ops
	}
	if len(results) != 300 || ops < 300*10 {
		t.Fatalf("histories look too small to mean anything: %d runs, %d ops", len(results), ops)
	}
}

func TestLinearizabilityCheckerFindsThePlantedKVBug(t *testing.T) {
	results := map[uint64]CheckResult{}
	fails, err := Explore(kvScenario(false, kvNoisy, results), 1, 300)
	if err != nil {
		t.Fatal(err)
	}
	var found *Failure
	for i := range fails {
		if fails[i].Invariant == "kv-linearizable" {
			found = &fails[i]
			break
		}
	}
	if found == nil {
		t.Fatal("the checker never rejected the buggy server in 300 seeds")
	}
	t.Logf("buggy server rejected on %d of 300 seeds; first: seed %d", len(fails), found.Seed)
	again, err := Explore(kvScenario(false, kvNoisy, map[uint64]CheckResult{}), found.Seed, 1)
	if err != nil || len(again) == 0 || again[0].Trace.Digest() != found.Trace.Digest() {
		t.Fatalf("seed %d did not reproduce the same failure: %v", found.Seed, err)
	}
}
