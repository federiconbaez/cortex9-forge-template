package filestore

// Dir returns the directory of r. It exists so tests can inspect the
// on-disk layout (temp files, corrupt fixtures).
func Dir(r *Repo) string { return r.dir }

// SetSyncDir replaces the directory fsync, so tests can count and fail it.
func SetSyncDir(r *Repo, f func(dir string) error) { r.syncDir = f }

// SyncDirectory exposes the real directory fsync.
var SyncDirectory = syncDirectory

// LockSupported reports whether this platform takes a cross-process lock.
const LockSupported = lockSupported
