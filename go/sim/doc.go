// Package sim is a reusable deterministic simulation harness: a seeded,
// single-threaded scheduler over a virtual clock, a fault-injecting network
// (drop, duplicate, delay, reorder, crash/restart, one-node partitions) and
// an invariant explorer that sweeps seeds and prints a one-line repro.
//
// It is adapted from cortex9-simtest-harness (CX9-6201, CX9-6207) without
// the linearizability checker, the KV reference system or the CLI.
//
// Rules for code under test: processes are cooperative state machines that
// only talk to the world through Env; no goroutines, no wall clock, no
// math/rand. A seed plus a FaultPlan reproduces a run byte for byte.
package sim
