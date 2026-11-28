// Package system holds the production Clock and Rand adapters.
package system

import (
	"crypto/rand"
	"encoding/binary"
	"time"

	"github.com/federiconbaez/cortex9-forge-template/go/internal/domain"
)

// Clock reads the wall clock.
type Clock struct{}

// Now implements domain.Clock.
func (Clock) Now() domain.Instant { return domain.Instant(time.Now().Unix()) }

// Rand reads from the operating system CSPRNG.
type Rand struct{}

// Uint64 implements domain.Rand. A failing CSPRNG is unrecoverable, so it panics.
func (Rand) Uint64() uint64 {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic("system: crypto/rand failed: " + err.Error())
	}
	return binary.BigEndian.Uint64(b[:])
}
