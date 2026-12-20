// Package auth makes and checks per-machine bearer tokens.
//
// A token is "tw_" plus 32 random bytes in base32. Only its HMAC-SHA256 under a
// server-side pepper is stored, so a copy of the database can't be used to post events.
package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"errors"
	"strings"
)

const prefix = "tw_"

var enc = base32.StdEncoding.WithPadding(base32.NoPadding)

// ErrWeakPepper is returned for a missing or placeholder pepper.
var ErrWeakPepper = errors.New("TOKEN_PEPPER must be set to a random value of at least 32 characters (openssl rand -hex 32)")

// Hasher hashes tokens with a pepper.
type Hasher struct{ pepper []byte }

// NewHasher checks the pepper and returns a Hasher.
func NewHasher(pepper string) (*Hasher, error) {
	if len(pepper) < 32 {
		return nil, ErrWeakPepper
	}
	return &Hasher{pepper: []byte(pepper)}, nil
}

// Hash returns the stored form of a token.
func (h *Hasher) Hash(token string) []byte {
	m := hmac.New(sha256.New, h.pepper)
	m.Write([]byte(token))
	return m.Sum(nil)
}

// NewToken returns a fresh random machine token.
func NewToken() string { return NewSecret(prefix, 32) }

// NewSecret returns prefix plus n random bytes in lowercase base32: invite codes and
// players' page links, which are hashed like tokens.
func NewSecret(prefix string, n int) string {
	b := make([]byte, n)
	rand.Read(b) // never fails (crypto/rand panics on failure since Go 1.24)
	return prefix + strings.ToLower(enc.EncodeToString(b))
}

// FromHeader extracts the token from an Authorization header value, or "".
func FromHeader(v string) string {
	scheme, tok, ok := strings.Cut(v, " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	tok = strings.TrimSpace(tok)
	if !strings.HasPrefix(tok, prefix) || len(tok) > 128 {
		return ""
	}
	return tok
}
