package domain

import (
	"strconv"
	"strings"
	"unicode"
)

// MaxTTL is the longest time to live of a ticket: 30 days in seconds.
const MaxTTL int64 = 30 * 24 * 3600

const maxOwnerLen = 64

// TicketID is a 16-digit lowercase hexadecimal identifier.
type TicketID string

// NewTicketID derives an id from the next value of r.
func NewTicketID(r Rand) TicketID {
	s := strconv.FormatUint(r.Uint64(), 16)
	return TicketID(strings.Repeat("0", 16-len(s)) + s)
}

// ParseTicketID validates s and returns it as a TicketID.
func ParseTicketID(s string) (TicketID, error) {
	if len(s) != 16 {
		return "", ErrInvalidID
	}
	for _, c := range s {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return "", ErrInvalidID
		}
	}
	return TicketID(s), nil
}

// Ticket is an immutable value: operations return a new Ticket.
type Ticket struct {
	ID         TicketID
	Owner      string
	IssuedAt   Instant
	ExpiresAt  Instant
	Redeemed   bool
	RedeemedAt Instant
}

// Issue validates its inputs and builds a new unredeemed ticket.
func Issue(id TicketID, owner string, now Instant, ttlSeconds int64) (Ticket, error) {
	if _, err := ParseTicketID(string(id)); err != nil {
		return Ticket{}, err
	}
	if err := validateOwner(owner); err != nil {
		return Ticket{}, err
	}
	if ttlSeconds < 1 || ttlSeconds > MaxTTL {
		return Ticket{}, ErrInvalidTTL
	}
	return Ticket{ID: id, Owner: owner, IssuedAt: now, ExpiresAt: now + Instant(ttlSeconds)}, nil
}

func validateOwner(owner string) error {
	if owner == "" || len(owner) > maxOwnerLen || owner != strings.TrimSpace(owner) {
		return ErrInvalidOwner
	}
	for _, c := range owner {
		if !unicode.IsPrint(c) {
			return ErrInvalidOwner
		}
	}
	return nil
}

// Expired reports whether now is at or after the expiry instant.
func (t Ticket) Expired(now Instant) bool { return now >= t.ExpiresAt }

// Redeem marks the ticket as redeemed at now. A redeemed ticket reports
// ErrAlreadyRedeemed even if it has also expired in the meantime.
func (t Ticket) Redeem(now Instant) (Ticket, error) {
	if t.Redeemed {
		return Ticket{}, ErrAlreadyRedeemed
	}
	if t.Expired(now) {
		return Ticket{}, ErrExpired
	}
	t.Redeemed, t.RedeemedAt = true, now
	return t, nil
}
