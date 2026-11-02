package handlers

import (
	"crypto/pbkdf2"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
	"testing"
)

// Goal: Check the password requirements for registration.
// Inputs: ID001 examples, missing character types, and passwords around the minimum length.
// Assertion Expected: Valid passwords pass; invalid ones return the exact required message.
func TestValidatePassword(t *testing.T) {
	cases := []struct {
		name     string
		password string
		want     string
	}{
		// Invalid passwords from the current ID001 feature file.
		{"ID001 missing digit", "iLuvDesserts", "Password must contain at least 1 numerical number. Please change your password."},
		{"ID001 missing uppercase", "iluvdesserts1010", "Password must contain at least 1 capitalized letter. Please change your password."},
		{
			"ID001 missing both letter cases",
			"1010101010",
			"Password must contain at least 1 lowercase letter and 1 capitalized letter. Please change your password.",
		},
		{"ID001 too short", "iLuv10", "Password must contain at least 8 characters. Please change your password."},

		// Additional character requirements and minimum-length boundaries.
		{"missing lowercase", "ABCDEFG1", "Password must contain at least 1 lowercase letter. Please change your password."},
		{"empty", "", "Password must contain at least 8 characters. Please change your password."},
		{"seven characters", "Abcdef1", "Password must contain at least 8 characters. Please change your password."},
		{"eight characters", "Abcdefg1", ""},
		{"nine characters", "Abcdefgh1", ""},
		{"ID001 valid password", "iLuvDesserts1010", ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validatePassword(tc.password)

			if tc.want == "" {
				if err != nil {
					t.Fatalf("Valid password rejected: %v", err)
				}
				return
			}

			if err == nil || err.Error() != tc.want {
				t.Errorf("Expected error %q; got %v", tc.want, err)
			}
		})
	}
}

// Goal: Store passwords as salted hashes that can be verified.
// Inputs: The same password hashed twice, plus an incorrect password for comparison.
// Assertion Expected: Salts and hashes differ; only the correct password verifies.
func TestHashPassword(t *testing.T) {
	const password = "iLuvDesserts1010"

	first, err := hashPassword(password)
	if err != nil {
		t.Fatal(err)
	}

	second, err := hashPassword(password)
	if err != nil {
		t.Fatal(err)
	}

	if first == password || second == password || first == second {
		t.Fatal("Expected distinct salted hashes, different from the plaintext password")
	}

	firstParts, secondParts := strings.Split(first, "$"), strings.Split(second, "$")
	if len(firstParts) != 4 || len(secondParts) != 4 {
		t.Fatal("Hashes are not in the format required by verifyPassword")
	}
	if firstParts[2] == secondParts[2] {
		t.Error("Repeated hashing reused the salt")
	}

	for _, hash := range []string{first, second} {
		if err := verifyPassword(password, hash); err != nil {
			t.Errorf("Correct password did not verify: %v", err)
		}
	}

	if err := verifyPassword("WrongPassword123", first); err == nil {
		t.Error("Incorrect password verified successfully")
	}
}

/* ----------------------------------------------------------------------------- */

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
