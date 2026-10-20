package server

import (
	"strings"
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
