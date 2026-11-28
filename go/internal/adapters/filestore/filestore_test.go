package filestore_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"testing/quick"

	"github.com/federiconbaez/cortex9-forge-template/go/internal/adapters/filestore"
	"github.com/federiconbaez/cortex9-forge-template/go/internal/contract"
	"github.com/federiconbaez/cortex9-forge-template/go/internal/domain"
)

func openAt(t *testing.T, dir string) *filestore.Repo {
	t.Helper()
	r, err := filestore.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = r.Close() })
	return r
}

func newRepo(t *testing.T) *filestore.Repo {
	t.Helper()
	return openAt(t, filepath.Join(t.TempDir(), "tickets"))
}

func TestRepoContract(t *testing.T) {
	dirs := map[domain.TicketRepository]string{}
	contract.RunRepository(t,
		func(t *testing.T) domain.TicketRepository {
			r := newRepo(t)
			dirs[r] = filestore.Dir(r)
			return r
		},
		func(t *testing.T, prev domain.TicketRepository) domain.TicketRepository {
			old, ok := prev.(*filestore.Repo)
			if !ok {
				t.Fatalf("unexpected repository type %T", prev)
			}
			dir := dirs[prev]
			if err := old.Close(); err != nil {
				t.Fatal(err)
			}
			return openAt(t, dir)
		})
}

func TestSurvivesReopen(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "d")
	r1 := openAt(t, dir)
	tk, _ := domain.Issue("00000000000000cc", "ana", 5, 60)
	if err := r1.Create(tk); err != nil {
		t.Fatal(err)
	}
	if err := r1.Close(); err != nil {
		t.Fatal(err)
	}
	r2 := openAt(t, dir)
	var err error
	got, err := r2.Get(tk.ID)
	if err != nil || got != tk {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestNoTempFilesLeftBehind(t *testing.T) {
	r := newRepo(t)
	tk, _ := domain.Issue("00000000000000dd", "ana", 5, 60)
	_ = r.Create(tk)
	_ = r.Create(tk) // duplicate path also cleans its temp file
	red, _ := tk.Redeem(6)
	_ = r.Update(red)
	files, err := os.ReadDir(filestore.Dir(r))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range files {
		names = append(names, f.Name())
	}
	if len(names) != 2 || names[0] != ".lock" || names[1] != "00000000000000dd.json" {
		t.Fatalf("unexpected files: %v", names)
	}
}

func TestCorruptFilesAreReportedNotTrusted(t *testing.T) {
	r := newRepo(t)
	dir := filestore.Dir(r)
	id := "00000000000000ee"
	for name, content := range map[string]string{
		"garbage":           "not json",
		"empty":             "",
		"unknown field":     `{"id":"` + id + `","owner":"ana","issued_at":1,"expires_at":9,"redeemed":false,"redeemed_at":0,"x":1}`,
		"wrong id":          `{"id":"00000000000000ff","owner":"ana","issued_at":1,"expires_at":9,"redeemed":false,"redeemed_at":0}`,
		"no owner":          `{"id":"` + id + `","owner":"","issued_at":1,"expires_at":9,"redeemed":false,"redeemed_at":0}`,
		"expires first":     `{"id":"` + id + `","owner":"ana","issued_at":9,"expires_at":1,"redeemed":false,"redeemed_at":0}`,
		"trailing data":     `{"id":"` + id + `","owner":"ana","issued_at":1,"expires_at":9,"redeemed":false,"redeemed_at":0} {}`,
		"redeemed early":    `{"id":"` + id + `","owner":"ana","issued_at":5,"expires_at":9,"redeemed":true,"redeemed_at":2}`,
		"stray redeemed_at": `{"id":"` + id + `","owner":"ana","issued_at":1,"expires_at":9,"redeemed":false,"redeemed_at":3}`,
	} {
		if err := os.WriteFile(filepath.Join(dir, id+".json"), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := r.Get(domain.TicketID(id)); !errors.Is(err, filestore.ErrCorrupt) {
			t.Errorf("%s: want ErrCorrupt, got %v", name, err)
		}
	}
}

func TestUnreadableFileIsAnIOErrorNotNotFound(t *testing.T) {
	r := newRepo(t)
	id := "00000000000000ab"
	// A directory where the file should be: ReadFile fails with a non-ErrNotExist error.
	if err := os.Mkdir(filepath.Join(filestore.Dir(r), id+".json"), 0o750); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Get(domain.TicketID(id)); err == nil || errors.Is(err, domain.ErrNotFound) || errors.Is(err, filestore.ErrCorrupt) {
		t.Fatalf("want an I/O error, got %v", err)
	}
}

func TestNewFailsWhenDirIsAFile(t *testing.T) {
	f := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(f, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := filestore.New(filepath.Join(f, "sub")); err == nil {
		t.Fatal("expected an error")
	}
}

func TestEncodeDecodeRoundTripProperty(t *testing.T) {
	prop := func(id uint64, issued uint32, ttl uint32, redeemOffset uint32, redeem bool) bool {
		ttlS := int64(ttl)%domain.MaxTTL + 1
		tk, err := domain.Issue(domain.NewTicketID(&fixed{id}), "ana", domain.Instant(issued), ttlS)
		if err != nil {
			return false
		}
		if redeem {
			tk.Redeemed, tk.RedeemedAt = true, tk.IssuedAt+domain.Instant(redeemOffset)
		}
		b, err := filestore.Encode(tk)
		if err != nil {
			return false
		}
		back, err := filestore.Decode(b)
		return err == nil && back == tk
	}
	if err := quick.Check(prop, &quick.Config{MaxCount: 500}); err != nil {
		t.Fatal(err)
	}
}

func TestRedeemedInTheSameSecondAsIssuedIsValid(t *testing.T) {
	b := []byte(`{"id":"00000000000000aa","owner":"ana","issued_at":5,"expires_at":10,"redeemed":true,"redeemed_at":5}`)
	tk, err := filestore.Decode(b)
	if err != nil || !tk.Redeemed || tk.RedeemedAt != 5 {
		t.Fatalf("got %+v, %v", tk, err)
	}
}

type fixed struct{ v uint64 }

func (f *fixed) Uint64() uint64 { return f.v }

func FuzzDecode(f *testing.F) {
	f.Add([]byte(`{"id":"00000000000000aa","owner":"ana","issued_at":1,"expires_at":9,"redeemed":false,"redeemed_at":0}`))
	f.Add([]byte(`{}`))
	f.Add([]byte(``))
	f.Fuzz(func(t *testing.T, b []byte) {
		tk, err := filestore.Decode(b)
		if err != nil {
			if !errors.Is(err, filestore.ErrCorrupt) {
				t.Fatalf("error does not wrap ErrCorrupt: %v", err)
			}
			return
		}
		// Anything accepted must be a ticket the domain would have issued,
		// and must re-encode and decode to the same value.
		if _, err := domain.ParseTicketID(string(tk.ID)); err != nil {
			t.Fatalf("accepted invalid id %q", tk.ID)
		}
		again, err := filestore.Encode(tk)
		if err != nil {
			t.Fatal(err)
		}
		back, err := filestore.Decode(again)
		if err != nil || back != tk {
			t.Fatalf("round trip failed: %+v %v", back, err)
		}
	})
}
