package domain_test

import (
	"errors"
	"strings"
	"testing"
	"testing/quick"

	"github.com/federiconbaez/cortex9-forge-template/go/internal/domain"
)

type fixedRand uint64

func (f fixedRand) Uint64() uint64 { return uint64(f) }

func TestNewTicketIDIsPaddedLowercaseHex(t *testing.T) {
	cases := map[uint64]string{0: "0000000000000000", 255: "00000000000000ff", 1<<64 - 1: "ffffffffffffffff"}
	for in, want := range cases {
		if got := domain.NewTicketID(fixedRand(in)); string(got) != want {
			t.Errorf("NewTicketID(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestParseTicketID(t *testing.T) {
	valid := []string{"0000000000000000", "abcdef0123456789", "ffffffffffffffff"}
	invalid := []string{"", "short", "00000000000000000", "ABCDEF0123456789", "000000000000000g", "0000000000000 00", "../../x/00000000", "00000000000000/a", "0000000000000009\n"}
	for _, s := range valid {
		if id, err := domain.ParseTicketID(s); err != nil || string(id) != s {
			t.Errorf("%q should be valid: %v", s, err)
		}
	}
	for _, s := range invalid {
		if _, err := domain.ParseTicketID(s); !errors.Is(err, domain.ErrInvalidID) {
			t.Errorf("%q should be ErrInvalidID, got %v", s, err)
		}
	}
	// boundary characters just outside the hex ranges
	for _, c := range []string{"/", ":", "`", "g", "@", "G"} {
		if _, err := domain.ParseTicketID(strings.Repeat("0", 15) + c); !errors.Is(err, domain.ErrInvalidID) {
			t.Errorf("char %q accepted", c)
		}
	}
	for _, c := range []string{"0", "9", "a", "f"} {
		if _, err := domain.ParseTicketID(strings.Repeat("0", 15) + c); err != nil {
			t.Errorf("char %q rejected", c)
		}
	}
}

func TestIssueValidation(t *testing.T) {
	const id = domain.TicketID("00000000000000aa")
	cases := []struct {
		name  string
		id    domain.TicketID
		owner string
		ttl   int64
		want  error
	}{
		{"ok", id, "ana", 60, nil},
		{"ok min ttl", id, "ana", 1, nil},
		{"ok max ttl", id, "ana", domain.MaxTTL, nil},
		{"ok max owner", id, strings.Repeat("x", 64), 60, nil},
		{"ok inner space", id, "ana maria", 60, nil},
		{"bad id", "zz", "ana", 60, domain.ErrInvalidID},
		{"empty owner", id, "", 60, domain.ErrInvalidOwner},
		{"owner too long", id, strings.Repeat("x", 65), 60, domain.ErrInvalidOwner},
		{"owner leading space", id, " ana", 60, domain.ErrInvalidOwner},
		{"owner trailing space", id, "ana ", 60, domain.ErrInvalidOwner},
		{"owner control char", id, "an\x00a", 60, domain.ErrInvalidOwner},
		{"owner newline inside", id, "an\na", 60, domain.ErrInvalidOwner},
		{"ttl zero", id, "ana", 0, domain.ErrInvalidTTL},
		{"ttl negative", id, "ana", -5, domain.ErrInvalidTTL},
		{"ttl above max", id, "ana", domain.MaxTTL + 1, domain.ErrInvalidTTL},
	}
	for _, c := range cases {
		tk, err := domain.Issue(c.id, c.owner, 1000, c.ttl)
		if (c.want == nil) != (err == nil) || (c.want != nil && !errors.Is(err, c.want)) {
			t.Errorf("%s: got %v, want %v", c.name, err, c.want)
			continue
		}
		if c.want == nil && (tk.IssuedAt != 1000 || tk.ExpiresAt != 1000+domain.Instant(c.ttl) || tk.Redeemed || tk.Owner != c.owner || tk.ID != c.id) {
			t.Errorf("%s: unexpected ticket %+v", c.name, tk)
		}
		if c.want != nil && tk != (domain.Ticket{}) {
			t.Errorf("%s: error must come with a zero ticket", c.name)
		}
	}
}

func TestExpiredBoundary(t *testing.T) {
	tk, _ := domain.Issue("00000000000000aa", "ana", 100, 10)
	for now, want := range map[domain.Instant]bool{100: false, 109: false, 110: true, 111: true} {
		if got := tk.Expired(now); got != want {
			t.Errorf("Expired(%d) = %v, want %v", now, got, want)
		}
	}
}

func TestRedeemRules(t *testing.T) {
	tk, _ := domain.Issue("00000000000000aa", "ana", 100, 10)
	red, err := tk.Redeem(109)
	if err != nil || !red.Redeemed || red.RedeemedAt != 109 || red.Owner != "ana" || red.ExpiresAt != 110 {
		t.Fatalf("redeem before expiry: %+v %v", red, err)
	}
	if tk.Redeemed {
		t.Fatal("Redeem must not mutate its receiver")
	}
	if _, err := tk.Redeem(110); !errors.Is(err, domain.ErrExpired) {
		t.Fatalf("redeem at expiry: %v", err)
	}
	if _, err := red.Redeem(109); !errors.Is(err, domain.ErrAlreadyRedeemed) {
		t.Fatalf("second redeem: %v", err)
	}
	// Redeemed wins over expired: the caller learns it was already used.
	if _, err := red.Redeem(500); !errors.Is(err, domain.ErrAlreadyRedeemed) {
		t.Fatalf("redeemed and expired: %v", err)
	}
}

func TestRedeemExactlyOnceProperty(t *testing.T) {
	prop := func(issued uint32, ttl uint16, delta uint16) bool {
		ttlS := int64(ttl)%1000 + 1
		tk, err := domain.Issue("00000000000000aa", "ana", domain.Instant(issued), ttlS)
		if err != nil {
			return false
		}
		now := domain.Instant(issued) + domain.Instant(delta%2000)
		first, err1 := tk.Redeem(now)
		_, err2 := first.Redeem(now)
		if now >= tk.ExpiresAt {
			return errors.Is(err1, domain.ErrExpired)
		}
		return err1 == nil && errors.Is(err2, domain.ErrAlreadyRedeemed)
	}
	if err := quick.Check(prop, &quick.Config{MaxCount: 1000}); err != nil {
		t.Fatal(err)
	}
}

func TestNewTicketIDAlwaysParsesProperty(t *testing.T) {
	prop := func(v uint64) bool {
		id := domain.NewTicketID(fixedRand(v))
		back, err := domain.ParseTicketID(string(id))
		return err == nil && back == id
	}
	if err := quick.Check(prop, &quick.Config{MaxCount: 1000}); err != nil {
		t.Fatal(err)
	}
}

func FuzzParseTicketID(f *testing.F) {
	seeds := []string{
		"",
		"00000000000000aa",
		"../../etc/shadow",
		"ABCDEF0123456789",
		"ffffffffffffffff\x00",
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		id, err := domain.ParseTicketID(s)
		if err != nil {
			if !errors.Is(err, domain.ErrInvalidID) {
				t.Fatalf("unexpected error %v", err)
			}
			return
		}
		if string(id) != s || len(s) != 16 || strings.ContainsAny(s, "/\\.") {
			t.Fatalf("accepted unsafe id %q", s)
		}
	})
}
