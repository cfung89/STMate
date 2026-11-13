package handlers

import (
	"context"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/model"
)

const sessionKey string = "session"

var errUnauthorized = errors.New("Unauthorized request for unauthenticated user.")

// Authentication middleware
// Checks the session before running a protected handler.
func RequireLogin(sessions *db.SessionStore, errorFunc func(w http.ResponseWriter, message string, status int), next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Fields(r.Header.Get("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			errorFunc(w, errUnauthorized.Error(), http.StatusUnauthorized)
			return
		}
		session, err := sessions.Validate(model.Token(parts[1]))
		if err != nil {
			errorFunc(w, errUnauthorized.Error(), http.StatusUnauthorized)
			return
		}
		ctx := context.WithValue(r.Context(), sessionKey, session)
		next(w, r.WithContext(ctx))
	}
}

func GetSessionFromContext(ctx context.Context) (*model.Session, bool) {
	session, ok := ctx.Value(sessionKey).(*model.Session)
	return session, ok
}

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
