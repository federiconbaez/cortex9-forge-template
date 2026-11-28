//go:build linux || darwin || freebsd || netbsd || openbsd || dragonfly

package filestore

import (
	"errors"
	"os"
	"syscall"
)

// lockSupported reports whether New takes an exclusive cross-process lock.
const lockSupported = true

// lockFile takes a non-blocking exclusive flock(2) on f. The lock belongs to
// the open file description: it is released when f is closed or the process
// dies, and a second New on the same directory, in this process or another
// one, fails with ErrLocked.
func lockFile(f *os.File) error {
	err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if errors.Is(err, syscall.EWOULDBLOCK) {
		return ErrLocked
	}
	return err
}
