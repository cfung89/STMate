package server

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"strings"
)

func hashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	hash, err := pbkdf2.Key(sha256.New, password, salt, 600000, 32)
	if err != nil {
		return "", err
	}
	return "pbkdf2-sha256$600000$" + hex.EncodeToString(salt) + "$" + hex.EncodeToString(hash), nil
}

func verifyPassword(password, storedHash string) error {
	parts := strings.Split(storedHash, "$")
	if len(parts) != 4 {
		return fmt.Errorf("invalid hash format")
	}

	salt, err := hex.DecodeString(parts[2])
	if err != nil {
		return err
	}

	expectedHash, err := hex.DecodeString(parts[3])
	if err != nil {
		return err
	}

	actualHash, err := pbkdf2.Key(sha256.New, password, salt, 600000, 32)
	if err != nil {
		return err
	}

	if subtle.ConstantTimeCompare(actualHash, expectedHash) != 1 {
		return fmt.Errorf("invalid password")
	}

	return nil
}
