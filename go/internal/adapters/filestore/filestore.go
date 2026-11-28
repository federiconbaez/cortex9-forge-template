// Package filestore is the real adapter: one JSON file per ticket in a
// directory. Writes are atomic (temp file plus rename or hard link) and the
// directory is fsynced after each one, so a committed ticket survives power
// loss. New takes an exclusive advisory lock (flock) on <dir>/.lock for the
// lifetime of the Repo: a second Repo on the same directory, in any
// process, fails with ErrLocked. The lock is advisory: it protects against
// other users of this package, not against arbitrary processes writing to
// the directory.
package filestore

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"

	"github.com/federiconbaez/cortex9-forge-template/go/internal/domain"
)

// ErrLocked means another open Repo, in this or another process, holds the
// exclusive lock on the directory. The store has a single writer by design.
var ErrLocked = errors.New("filestore: directory is locked by another store")

// ErrClosed is returned by every operation after Close.
var ErrClosed = errors.New("filestore: closed")

const lockName = ".lock"

// ErrCorrupt means a stored file could not be decoded into a valid ticket.
var ErrCorrupt = errors.New("filestore: corrupt ticket file")

// Repo is a file-backed TicketRepository. It is not safe for concurrent use
// from several goroutines.
type Repo struct {
	dir     string
	lock    *os.File
	syncDir func(dir string) error
}

// New returns a repository rooted at dir, creating it if needed. It returns
// ErrLocked if another Repo holds the directory. Call Close to release it.
// Leftover temp files from a crashed writer are removed once the lock is held.
func New(dir string) (*Repo, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("filestore: %w", err)
	}
	lock, err := os.OpenFile(filepath.Join(dir, lockName), os.O_RDWR|os.O_CREATE, 0o600) //nolint:gosec // dir is chosen by the operator
	if err != nil {
		return nil, fmt.Errorf("filestore: %w", err)
	}
	if err := lockFile(lock); err != nil {
		_ = lock.Close()
		if errors.Is(err, ErrLocked) {
			return nil, fmt.Errorf("%w: %s", ErrLocked, dir)
		}
		return nil, fmt.Errorf("filestore: lock: %w", err)
	}
	r := &Repo{dir: dir, lock: lock, syncDir: syncDirectory}
	if err := r.removeStaleTemps(); err != nil {
		_ = lock.Close()
		return nil, err
	}
	return r, nil
}

// Close releases the directory lock. It is idempotent.
func (r *Repo) Close() error {
	if r.lock == nil {
		return nil
	}
	err := r.lock.Close()
	r.lock = nil
	return err
}

func (r *Repo) removeStaleTemps() error {
	stale, err := filepath.Glob(filepath.Join(r.dir, ".tmp-*"))
	if err != nil {
		return fmt.Errorf("filestore: %w", err)
	}
	for _, f := range stale {
		if err := os.Remove(f); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("filestore: removing stale temp file: %w", err)
		}
	}
	return nil
}

// syncDirectory fsyncs a directory so that a rename or link inside it is
// durable. Filesystems that cannot fsync a directory (EINVAL) are tolerated.
func syncDirectory(dir string) error {
	d, err := os.Open(dir) //nolint:gosec // dir is chosen by the operator
	if err != nil {
		return err
	}
	serr := d.Sync()
	cerr := d.Close()
	if errors.Is(serr, syscall.EINVAL) {
		serr = nil
	}
	return errors.Join(serr, cerr)
}

type record struct {
	ID         string `json:"id"`
	Owner      string `json:"owner"`
	IssuedAt   int64  `json:"issued_at"`
	ExpiresAt  int64  `json:"expires_at"`
	Redeemed   bool   `json:"redeemed"`
	RedeemedAt int64  `json:"redeemed_at"`
}

// Encode serialises a ticket.
func Encode(t domain.Ticket) ([]byte, error) {
	return json.Marshal(record{
		ID: string(t.ID), Owner: t.Owner, IssuedAt: int64(t.IssuedAt), ExpiresAt: int64(t.ExpiresAt),
		Redeemed: t.Redeemed, RedeemedAt: int64(t.RedeemedAt),
	})
}

// Decode parses and validates a stored ticket. Any problem wraps ErrCorrupt.
func Decode(b []byte) (domain.Ticket, error) {
	var r record
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&r); err != nil {
		return domain.Ticket{}, fmt.Errorf("%w: %w", ErrCorrupt, err)
	}
	if dec.More() {
		return domain.Ticket{}, fmt.Errorf("%w: trailing data", ErrCorrupt)
	}
	// Re-validate with the domain rules so a hand-edited file cannot smuggle in an invalid ticket.
	t, err := domain.Issue(domain.TicketID(r.ID), r.Owner, domain.Instant(r.IssuedAt), r.ExpiresAt-r.IssuedAt)
	if err != nil {
		return domain.Ticket{}, fmt.Errorf("%w: %w", ErrCorrupt, err)
	}
	if r.Redeemed {
		if r.RedeemedAt < r.IssuedAt {
			return domain.Ticket{}, fmt.Errorf("%w: redeemed before issue", ErrCorrupt)
		}
		t.Redeemed, t.RedeemedAt = true, domain.Instant(r.RedeemedAt)
	} else if r.RedeemedAt != 0 {
		return domain.Ticket{}, fmt.Errorf("%w: redeemed_at set on an unredeemed ticket", ErrCorrupt)
	}
	return t, nil
}

func (r *Repo) path(id domain.TicketID) string { return filepath.Join(r.dir, string(id)+".json") }

func (r *Repo) writeTemp(t domain.Ticket) (string, error) {
	b, err := Encode(t)
	if err != nil {
		return "", err
	}
	f, err := os.CreateTemp(r.dir, ".tmp-*")
	if err != nil {
		return "", err
	}
	name := f.Name()
	_, werr := f.Write(b)
	serr := f.Sync()
	cerr := f.Close()
	if err := errors.Join(werr, serr, cerr); err != nil {
		_ = os.Remove(name)
		return "", err
	}
	return name, nil
}

// Create implements domain.TicketRepository. A hard link makes the
// "create only if absent" step atomic.
func (r *Repo) Create(t domain.Ticket) error {
	if r.lock == nil {
		return ErrClosed
	}
	if _, err := domain.ParseTicketID(string(t.ID)); err != nil {
		return err
	}
	tmp, err := r.writeTemp(t)
	if err != nil {
		return fmt.Errorf("filestore: create: %w", err)
	}
	defer func() { _ = os.Remove(tmp) }()
	if err := os.Link(tmp, r.path(t.ID)); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return domain.ErrDuplicateID
		}
		return fmt.Errorf("filestore: create: %w", err)
	}
	if err := r.syncDir(r.dir); err != nil {
		return fmt.Errorf("filestore: create: fsync dir: %w", err)
	}
	return nil
}

// Get implements domain.TicketRepository.
func (r *Repo) Get(id domain.TicketID) (domain.Ticket, error) {
	if r.lock == nil {
		return domain.Ticket{}, ErrClosed
	}
	if _, err := domain.ParseTicketID(string(id)); err != nil {
		return domain.Ticket{}, err
	}
	b, err := os.ReadFile(r.path(id))
	if errors.Is(err, fs.ErrNotExist) {
		return domain.Ticket{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Ticket{}, fmt.Errorf("filestore: get: %w", err)
	}
	t, err := Decode(b)
	if err != nil {
		return domain.Ticket{}, err
	}
	if t.ID != id {
		return domain.Ticket{}, fmt.Errorf("%w: file holds id %s", ErrCorrupt, t.ID)
	}
	return t, nil
}

// Update implements domain.TicketRepository.
func (r *Repo) Update(t domain.Ticket) error {
	if r.lock == nil {
		return ErrClosed
	}
	if _, err := domain.ParseTicketID(string(t.ID)); err != nil {
		return err
	}
	if _, err := os.Stat(r.path(t.ID)); errors.Is(err, fs.ErrNotExist) {
		return domain.ErrNotFound
	} else if err != nil {
		return fmt.Errorf("filestore: update: %w", err)
	}
	tmp, err := r.writeTemp(t)
	if err != nil {
		return fmt.Errorf("filestore: update: %w", err)
	}
	if err := os.Rename(tmp, r.path(t.ID)); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("filestore: update: %w", err)
	}
	if err := r.syncDir(r.dir); err != nil {
		return fmt.Errorf("filestore: update: fsync dir: %w", err)
	}
	return nil
}
