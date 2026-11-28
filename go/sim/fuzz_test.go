package sim

import "testing"

func FuzzParseTrace(f *testing.F) {
	s, _ := pingPongSim(1, chaos, 60)
	f.Add(s.Trace().Format())
	f.Add("0 1 note a -\n")
	f.Add("3 4 send a id=1 to=b copies=2\n\n")
	f.Fuzz(func(t *testing.T, in string) {
		tr, err := ParseTrace(in)
		if err != nil {
			return
		}
		again, err := ParseTrace(tr.Format())
		if err != nil || again.Format() != tr.Format() {
			t.Fatalf("unstable round trip: %v", err)
		}
	})
}

func FuzzParseFaultPlan(f *testing.F) {
	f.Add(RandomFaultPlan(NewRand(1)).String())
	f.Add("none")
	f.Add("drop=10,delay=1-3")
	f.Add("partition=300,partition-every=50,partition-len=5-40")
	f.Add("partition=0,partition-every=9")
	f.Fuzz(func(t *testing.T, in string) {
		p, err := ParseFaultPlan(in)
		if err != nil {
			return
		}
		q, err := ParseFaultPlan(p.String())
		if err != nil || q != p {
			t.Fatalf("unstable round trip %q: %v", p.String(), err)
		}
	})
}
