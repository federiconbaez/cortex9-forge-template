package system_test

import (
	"testing"

	"github.com/federiconbaez/cortex9-forge-template/go/internal/adapters/system"
	"github.com/federiconbaez/cortex9-forge-template/go/internal/domain"
)

func TestClockIsAfter2024AndNonDecreasing(t *testing.T) {
	var c domain.Clock = system.Clock{}
	a, b := c.Now(), c.Now()
	if a < 1704067200 || b < a {
		t.Fatalf("unexpected clock values %d %d", a, b)
	}
}

func TestRandProducesDistinctValidIDs(t *testing.T) {
	var r domain.Rand = system.Rand{}
	seen := map[domain.TicketID]bool{}
	for i := 0; i < 100; i++ {
		id := domain.NewTicketID(r)
		if _, err := domain.ParseTicketID(string(id)); err != nil {
			t.Fatal(err)
		}
		seen[id] = true
	}
	if len(seen) != 100 {
		t.Fatalf("collisions in 100 CSPRNG ids: %d distinct", len(seen))
	}
}
