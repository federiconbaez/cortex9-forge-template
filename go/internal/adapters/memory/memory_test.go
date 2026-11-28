package memory_test

import (
	"testing"

	"github.com/federiconbaez/cortex9-forge-template/go/internal/adapters/memory"
	"github.com/federiconbaez/cortex9-forge-template/go/internal/contract"
	"github.com/federiconbaez/cortex9-forge-template/go/internal/domain"
)

func TestRepoContract(t *testing.T) {
	contract.RunRepository(t, func(*testing.T) domain.TicketRepository { return memory.NewRepo() }, nil)
}

func TestManualClock(t *testing.T) {
	c := &memory.ManualClock{T: 10}
	c.Advance(5)
	if c.Now() != 15 {
		t.Fatalf("got %d", c.Now())
	}
}

func TestSeqRandReplaysThenRepeatsLast(t *testing.T) {
	r := &memory.SeqRand{Values: []uint64{1, 2}}
	got := []uint64{r.Uint64(), r.Uint64(), r.Uint64()}
	if got[0] != 1 || got[1] != 2 || got[2] != 2 {
		t.Fatalf("got %v", got)
	}
	if (&memory.SeqRand{}).Uint64() != 0 {
		t.Fatal("empty SeqRand must return 0")
	}
}

func TestSplitMixIsDeterministic(t *testing.T) {
	a, b := &memory.SplitMix{State: 7}, &memory.SplitMix{State: 7}
	for i := 0; i < 100; i++ {
		if a.Uint64() != b.Uint64() {
			t.Fatal("same seed must give the same sequence")
		}
	}
	if (&memory.SplitMix{State: 1}).Uint64() == (&memory.SplitMix{State: 2}).Uint64() {
		t.Fatal("different seeds should differ")
	}
}
