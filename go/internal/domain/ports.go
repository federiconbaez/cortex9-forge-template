package domain

// Instant is a point in time in whole seconds since the Unix epoch. The
// domain never builds one from a wall clock; the Clock port does.
type Instant int64

// Clock is the time port.
type Clock interface {
	Now() Instant
}

// Rand is the randomness port. Production uses a CSPRNG; tests use a
// seeded sequence so that ids are reproducible.
type Rand interface {
	Uint64() uint64
}

// TicketRepository is the persistence port. Implementations must satisfy
// the shared contract in internal/contract.
type TicketRepository interface {
	// Create stores a new ticket. It returns ErrDuplicateID if the id exists
	// and ErrInvalidID if the id is malformed.
	Create(t Ticket) error
	// Get returns the ticket or ErrNotFound (ErrInvalidID if malformed).
	Get(id TicketID) (Ticket, error)
	// Update replaces an existing ticket or returns ErrNotFound.
	Update(t Ticket) error
}
