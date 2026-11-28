package filestore_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/federiconbaez/cortex9-forge-template/go/internal/adapters/filestore"
	"github.com/federiconbaez/cortex9-forge-template/go/internal/domain"
)

const (
	helperDirEnv  = "FILESTORE_LOCK_HELPER_DIR"
	helperHoldEnv = "FILESTORE_LOCK_HELPER_HOLD"
)

// TestLockHelperProcess is not a real test: the cross-process tests re-run
// this test binary with helperDirEnv set. In "try" mode (default) the process
// opens the directory and reports what happened. In "hold" mode it opens the
// directory, prints READY and keeps the lock until its stdin is closed.
func TestLockHelperProcess(t *testing.T) {
	dir := os.Getenv(helperDirEnv)
	if dir == "" {
		t.Skip("helper process only")
	}
	r, err := filestore.New(dir)
	switch {
	case errors.Is(err, filestore.ErrLocked):
		_, _ = os.Stdout.WriteString("RESULT=locked\n")
	case err != nil:
		_, _ = os.Stdout.WriteString("RESULT=error " + err.Error() + "\n")
	case os.Getenv(helperHoldEnv) == "1":
		_, _ = os.Stdout.WriteString("RESULT=ready\n")
		buf := make([]byte, 1)
		_, _ = os.Stdin.Read(buf) // blocks until the parent closes the pipe
		_ = r.Close()
	default:
		_ = r.Close()
		_, _ = os.Stdout.WriteString("RESULT=opened\n")
	}
}

func helperCmd(dir string, hold bool) *exec.Cmd {
	cmd := exec.Command(os.Args[0], "-test.run=^TestLockHelperProcess$", "-test.count=1")
	cmd.Env = append(os.Environ(), helperDirEnv+"="+dir)
	if hold {
		cmd.Env = append(cmd.Env, helperHoldEnv+"=1")
	}
	return cmd
}

func resultOf(t *testing.T, out []byte) string {
	t.Helper()
	for _, line := range strings.Split(string(out), "\n") {
		if v, ok := strings.CutPrefix(line, "RESULT="); ok {
			return v
		}
	}
	t.Fatalf("helper printed no result:\n%s", out)
	return ""
}

func tryFromAnotherProcess(t *testing.T, dir string) string {
	t.Helper()
	out, err := helperCmd(dir, false).CombinedOutput()
	if err != nil {
		t.Fatalf("helper failed: %v\n%s", err, out)
	}
	return resultOf(t, out)
}

func skipWithoutLock(t *testing.T) {
	t.Helper()
	if !filestore.LockSupported {
		t.Skip("no file lock on this platform")
	}
}

func TestSecondRepoInTheSameProcessIsLocked(t *testing.T) {
	skipWithoutLock(t)
	dir := filepath.Join(t.TempDir(), "d")
	r := openAt(t, dir)
	_, err := filestore.New(dir)
	if !errors.Is(err, filestore.ErrLocked) || !strings.Contains(err.Error(), dir) {
		t.Fatalf("got %v, want ErrLocked naming the directory", err)
	}
	// The failed attempt must not have disturbed the holder.
	tk, _ := domain.Issue("00000000000000aa", "ana", 1, 5)
	if err := r.Create(tk); err != nil {
		t.Fatalf("holder broken by the failed attempt: %v", err)
	}
}

func TestCloseReleasesTheLockAndIsIdempotent(t *testing.T) {
	skipWithoutLock(t)
	dir := filepath.Join(t.TempDir(), "d")
	r := openAt(t, dir)
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	if err := r.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	r2 := openAt(t, dir)
	if _, err := r2.Get("00000000000000aa"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("reopened repo unusable: %v", err)
	}
}

func TestOperationsAfterCloseReportErrClosed(t *testing.T) {
	r := newRepo(t)
	tk, _ := domain.Issue("00000000000000aa", "ana", 1, 5)
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	if err := r.Create(tk); !errors.Is(err, filestore.ErrClosed) {
		t.Errorf("Create: %v", err)
	}
	if _, err := r.Get(tk.ID); !errors.Is(err, filestore.ErrClosed) {
		t.Errorf("Get: %v", err)
	}
	if err := r.Update(tk); !errors.Is(err, filestore.ErrClosed) {
		t.Errorf("Update: %v", err)
	}
}

func TestAnotherProcessSeesErrLockedWhileHeldAndOpensAfterRelease(t *testing.T) {
	skipWithoutLock(t)
	dir := filepath.Join(t.TempDir(), "d")
	r := openAt(t, dir)
	if got := tryFromAnotherProcess(t, dir); got != "locked" {
		t.Fatalf("while held: second process reported %q, want locked", got)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	if got := tryFromAnotherProcess(t, dir); got != "opened" {
		t.Fatalf("after Close: second process reported %q, want opened", got)
	}
}

func TestLockHeldByAnotherProcessBlocksUsAndDiesWithIt(t *testing.T) {
	skipWithoutLock(t)
	dir := filepath.Join(t.TempDir(), "d")
	cmd := helperCmd(dir, true)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	waited := false
	defer func() {
		if !waited {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	buf := make([]byte, 64)
	n, err := stdout.Read(buf)
	if err != nil || resultOf(t, buf[:n]) != "ready" {
		t.Fatalf("helper did not become ready: %q %v", buf[:n], err)
	}
	if _, err := filestore.New(dir); !errors.Is(err, filestore.ErrLocked) {
		t.Fatalf("child holds the lock, got %v", err)
	}
	// The lock must be released by the kernel when the holder dies, even if
	// it never calls Close.
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = stdin.Close()
	_ = cmd.Wait()
	waited = true
	r, err := filestore.New(dir)
	if err != nil {
		t.Fatalf("lock not released after the holder was killed: %v", err)
	}
	_ = r.Close()
}

func TestStaleTempFilesAreRemovedUnderTheLock(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "d")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	stale := filepath.Join(dir, ".tmp-12345")
	if err := os.WriteFile(stale, []byte("half a ticket"), 0o600); err != nil {
		t.Fatal(err)
	}
	keep := filepath.Join(dir, "00000000000000aa.json")
	tk, _ := domain.Issue("00000000000000aa", "ana", 1, 5)
	data, _ := filestore.Encode(tk)
	if err := os.WriteFile(keep, data, 0o600); err != nil {
		t.Fatal(err)
	}
	r := openAt(t, dir)
	if _, err := os.Stat(stale); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("stale temp file survived: %v", err)
	}
	if got, err := r.Get(tk.ID); err != nil || got != tk {
		t.Fatalf("real ticket damaged: %+v %v", got, err)
	}
}

func TestDirectoryIsSyncedAfterCreateAndUpdateButNotAfterFailures(t *testing.T) {
	r := newRepo(t)
	var synced []string
	filestore.SetSyncDir(r, func(dir string) error { synced = append(synced, dir); return nil })
	tk, _ := domain.Issue("00000000000000aa", "ana", 1, 60)

	if err := r.Create(tk); err != nil {
		t.Fatal(err)
	}
	if len(synced) != 1 || synced[0] != filestore.Dir(r) {
		t.Fatalf("after Create: %v", synced)
	}
	if err := r.Create(tk); !errors.Is(err, domain.ErrDuplicateID) {
		t.Fatal(err)
	}
	other, _ := domain.Issue("00000000000000bb", "ana", 1, 60)
	if err := r.Update(other); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal(err)
	}
	if len(synced) != 1 {
		t.Fatalf("failed operations must not sync: %v", synced)
	}
	red, _ := tk.Redeem(2)
	if err := r.Update(red); err != nil {
		t.Fatal(err)
	}
	if len(synced) != 2 {
		t.Fatalf("after Update: %v", synced)
	}
}

func TestDirectorySyncFailureIsReported(t *testing.T) {
	r := newRepo(t)
	boom := errors.New("fsync failed")
	filestore.SetSyncDir(r, func(string) error { return boom })
	tk, _ := domain.Issue("00000000000000aa", "ana", 1, 60)
	if err := r.Create(tk); !errors.Is(err, boom) {
		t.Fatalf("Create: %v", err)
	}
	// The ticket is on disk (the link happened) but durability is unknown, so the caller was told.
	filestore.SetSyncDir(r, func(string) error { return nil })
	red, _ := tk.Redeem(2)
	filestore.SetSyncDir(r, func(string) error { return boom })
	if err := r.Update(red); !errors.Is(err, boom) {
		t.Fatalf("Update: %v", err)
	}
}

func TestRealDirectorySync(t *testing.T) {
	if err := filestore.SyncDirectory(t.TempDir()); err != nil {
		t.Fatalf("sync of an existing directory: %v", err)
	}
	if err := filestore.SyncDirectory(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("sync of a missing directory must fail")
	}
}
