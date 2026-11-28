// Package domain holds the pure business rules of the example: tickets that
// are issued with a time to live and can be redeemed exactly once. It does
// no I/O and reads no clock or randomness: those are ports (Clock, Rand).
package domain
