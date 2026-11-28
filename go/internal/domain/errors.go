package domain

import "errors"

// Sentinel errors of the domain. Callers match them with errors.Is.
var (
	ErrInvalidOwner    = errors.New("domain: owner must be 1-64 printable characters without spaces at the ends")
	ErrInvalidTTL      = errors.New("domain: ttl must be between 1 and MaxTTL seconds")
	ErrInvalidID       = errors.New("domain: ticket id must be 16 lowercase hex digits")
	ErrNotFound        = errors.New("domain: ticket not found")
	ErrDuplicateID     = errors.New("domain: ticket id already exists")
	ErrExpired         = errors.New("domain: ticket expired")
	ErrAlreadyRedeemed = errors.New("domain: ticket already redeemed")
)
