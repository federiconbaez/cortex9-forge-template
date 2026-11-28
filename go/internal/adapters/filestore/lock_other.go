//go:build !(linux || darwin || freebsd || netbsd || openbsd || dragonfly)

package filestore

import "os"

// lockSupported is false here: New does not lock the directory and the
// single-process rule is the operator's responsibility.
const lockSupported = false

func lockFile(*os.File) error { return nil }
