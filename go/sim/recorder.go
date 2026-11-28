package sim

// Recorder builds a History from a simulation: the workload calls Invoke
// when an operation starts and Return when its reply arrives. Operations
// never returned stay Pending. It is single-threaded like everything in sim.
type Recorder struct {
	ops []HistoryOp
}

// Invoke records the call of an operation and returns its id.
func (r *Recorder) Invoke(client NodeID, at Time, input string) int {
	id := len(r.ops) + 1
	r.ops = append(r.ops, HistoryOp{ID: id, Client: client, Call: at, Pending: true, Input: input})
	return id
}

// Return records the first reply of operation id; later replies are ignored,
// so retransmitted replies cannot move the return time.
func (r *Recorder) Return(id int, at Time, output string) {
	if id < 1 || id > len(r.ops) || !r.ops[id-1].Pending {
		return
	}
	r.ops[id-1].Pending, r.ops[id-1].Return, r.ops[id-1].Output = false, at, output
}

// History returns a copy of what was recorded so far.
func (r *Recorder) History() History { return append(History(nil), r.ops...) }
