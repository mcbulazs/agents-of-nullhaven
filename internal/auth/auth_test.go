package auth

import (
	"bytes"
	"strings"
	"testing"
)

const pepper = "0123456789abcdef0123456789abcdef"

func TestNewHasherRejectsWeakPepper(t *testing.T) {
	for _, p := range []string{"", "change-me", strings.Repeat("x", 31)} {
		if _, err := NewHasher(p); err == nil {
			t.Errorf("pepper %q accepted", p)
		}
	}
}

func TestTokenAndHash(t *testing.T) {
	h, _ := NewHasher(pepper)
	a, b := NewToken(), NewToken()
	if a == b || !strings.HasPrefix(a, "tw_") || len(a) != 3+52 {
		t.Fatalf("bad tokens %q %q", a, b)
	}
	if !bytes.Equal(h.Hash(a), h.Hash(a)) || bytes.Equal(h.Hash(a), h.Hash(b)) {
		t.Fatal("hash not deterministic or collides")
	}
	h2, _ := NewHasher(pepper + "x")
	if bytes.Equal(h.Hash(a), h2.Hash(a)) {
		t.Fatal("pepper ignored")
	}
}

func TestFromHeader(t *testing.T) {
	cases := map[string]string{
		"Bearer tw_abc":                         "tw_abc",
		"bearer tw_abc ":                        "tw_abc",
		"Bearer abc":                            "",
		"Basic tw_abc":                          "",
		"tw_abc":                                "",
		"":                                      "",
		"Bearer tw_" + strings.Repeat("a", 200): "",
	}
	for in, want := range cases {
		if got := FromHeader(in); got != want {
			t.Errorf("FromHeader(%q) = %q, want %q", in, got, want)
		}
	}
}
