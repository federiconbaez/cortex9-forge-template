package sim

// NodeID names a simulated process. It must be a token without whitespace.
type NodeID string

// KV is one key/value pair of an atomic storage batch.
type KV struct{ Key, Value string }

// Storage is the durable storage port. Everything applied survives a crash
// of the owning process; process memory does not.
type Storage interface {
	Get(key string) (string, bool)
	// Apply writes the whole batch atomically.
	Apply(batch []KV)
}

// Env is what the simulator offers a process while it handles an event.
// It is only valid during that callback.
type Env interface {
	Self() NodeID
	Now() Time
	Send(to NodeID, payload []byte)
	After(d Duration, tag uint64)
	Storage() Storage
	Rand() *Rand
}

// Process is the node port: a cooperative state machine driven by the
// simulator. It must not block, sleep or start goroutines.
type Process interface {
	Start(env Env)
	Receive(env Env, from NodeID, payload []byte)
	Timer(env Env, tag uint64)
}
