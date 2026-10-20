package server

// Unit tests for the validate and verify password functions in server.go:

import (
	"crypto/pbkdf2"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
	"testing"
)

// verifyPassword
const (
	errInvalidPassword = "invalid password"
	asciiPassword      = "Correct1Horse"
)

var fixedSalt = []byte("0123456789abcdef") // 16 bytes

var fixtureList = []struct{ name, password string }{
	{"ascii", asciiPassword},
	{"unicode", "pässwörd-日本語"},
	{"contains dollar signs", "Pa$$w0rd$"},
}

var (
	fixtureOnce sync.Once
	fixtureData map[string]string
	fixtureErr  error
)

// helpers functions
func buildHash(password string, salt []byte, iterations int) (string, error) {
	key, err := pbkdf2.Key(sha256.New, password, salt, iterations, 32)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("pbkdf2-sha256$%d$%s$%s", iterations, hex.EncodeToString(salt), hex.EncodeToString(key)), nil
}

// fixtures returns stored hashes (600000 iterations) for fixtureList, by name.
func fixtures(t *testing.T) map[string]string {
	t.Helper()
	fixtureOnce.Do(func() {
		fixtureData = make(map[string]string, len(fixtureList))
		for _, f := range fixtureList {
			h, err := buildHash(f.password, fixedSalt, 600000)
			if err != nil {
				fixtureErr = fmt.Errorf("%s: %w", f.name, err)
				return
			}
			fixtureData[f.name] = h
		}
	})
	if fixtureErr != nil {
		t.Fatalf("failed to build fixtures: %v", fixtureErr)
	}
	return fixtureData
}

func asciiHash(t *testing.T) string { return fixtures(t)["ascii"] }

func assertInvalidPassword(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error %q, got nil", errInvalidPassword)
	}
	if err.Error() != errInvalidPassword {
		t.Errorf("error = %q, want %q", err.Error(), errInvalidPassword)
	}
}

// correct password matches its hash
func TestVerifyPassword_AcceptsCorrectPassword(t *testing.T) {
	t.Parallel()
	hashes := fixtures(t)

	for _, f := range fixtureList {
		t.Run(f.name, func(t *testing.T) {
			t.Parallel()
			if err := verifyPassword(f.password, hashes[f.name]); err != nil {
				t.Fatalf("expected nil, got %v", err)
			}
		})
	}
}

// wrong password does not match
func TestVerifyPassword_RejectsWrongPassword(t *testing.T) {
	t.Parallel()
	h := asciiHash(t)

	tests := []struct{ name, password string }{
		{"completely different", "Wrong1Password"},
		{"empty", ""},
		{"different case", "correct1horse"},
		{"leading space", " Correct1Horse"},
		{"trailing space", "Correct1Horse "},
		{"prefix of the correct password", "Correct1Hors"},
		{"correct password plus extra", "Correct1Horse1"},
		{"lookalike unicode character", "Correct1Hörse"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assertInvalidPassword(t, verifyPassword(tc.password, h))
		})
	}
}

func TestVerifyPassword_UsesTheStoredSalt(t *testing.T) {
	t.Parallel()
	parts := strings.Split(asciiHash(t), "$")
	parts[2] = hex.EncodeToString([]byte("a-different-salt")) // 16 bytes, different value

	assertInvalidPassword(t, verifyPassword(asciiPassword, strings.Join(parts, "$")))
}

func TestVerifyPassword_RejectsWrongLengthStoredHash(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		mutate func(hashHex string) string
	}{
		{"truncated to 16 bytes", func(h string) string { return h[:32] }},
		{"extended by one byte", func(h string) string { return h + "00" }},
		{"empty hash", func(string) string { return "" }},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			parts := strings.Split(asciiHash(t), "$")
			parts[3] = tc.mutate(parts[3])

			assertInvalidPassword(t, verifyPassword(asciiPassword, strings.Join(parts, "$")))
		})
	}
}
