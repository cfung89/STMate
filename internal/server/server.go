package server

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/model"
	"github.com/cfung89/stmate/internal/auth"
	"github.com/google/uuid"
)

// Register New User and Handle Authentication
func New(users *db.UserStore) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /register", func(w http.ResponseWriter, r *http.Request) {
		var input struct{ Name, Email, Password string }
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&input); err != nil {
			writeJSONError(w, "Invalid registration JSON.", http.StatusBadRequest)
			return
		}
		if err := decoder.Decode(&struct{}{}); err != io.EOF {
			writeJSONError(w, "Invalid registration JSON.", http.StatusBadRequest)
			return
		}
		input.Name = strings.TrimSpace(input.Name)
		input.Email = strings.ToLower(strings.TrimSpace(input.Email))
		if input.Name == "" {
			writeJSONError(w, "Name is required.", http.StatusBadRequest)
			return
		}
		address, err := mail.ParseAddress(input.Email)
		_, domain, _ := strings.Cut(input.Email, "@")
		if err != nil || address.Address != input.Email || !strings.Contains(domain, ".") || strings.HasSuffix(domain, ".") {
			writeJSONError(w, "Email is not valid. Please change your email.", http.StatusBadRequest)
			return
		}
		if err := validatePassword(input.Password); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		passwordHash, err := hashPassword(input.Password)
		if err != nil {
			writeJSONError(w, "Unable to create account.", http.StatusBadRequest)
			return
		}
		user := model.User{
			ID:           uuid.New(),
			Name:         input.Name,
			Email:        input.Email,
			PasswordHash: passwordHash,
		}
		if err := users.Add(user); err != nil {
			if errors.Is(err, db.ErrEmailExists) {
				writeJSONError(w, err.Error(), http.StatusBadRequest)
			} else {
				writeJSONError(w, "Unable to create account.", http.StatusBadRequest)
			}
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{
			"id":      user.ID.String(),
			"name":    user.Name,
			"email":   user.Email,
			"message": "Account created successfully!",
		})
	})

	mux.HandleFunc("POST /login", func(w http.ResponseWriter, r *http.Request) {
		var input struct{ Email, Password string }
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&input); err != nil {
			writeJSONError(w, "Invalid login JSON.", http.StatusBadRequest)
			return
		}
		if err := decoder.Decode(&struct{}{}); err != io.EOF {
			writeJSONError(w, "Invalid login JSON.", http.StatusBadRequest)
			return
		}
		input.Email = strings.ToLower(strings.TrimSpace(input.Email))

		user, exists := users.GetByEmail(input.Email)
		if !exists {
			writeJSONError(w, "Unable to login, no account associated with given email.", http.StatusBadRequest)
			return
		} 
		if err := verifyPassword(input.Password, user.PasswordHash); err != nil {
			writeJSONError(w, "Unable to login, incorrect password.", http.StatusBadRequest)
			return
		}

		session, err := auth.NewSession(user.ID, 60 * time.Minute)
		if err != nil {
			writeJSONError(w, "Unable to login, failed to create session.", http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"token":    string(session.Token),
			"expiry":	session.ExpiresAt.String(),	
			"message":  "Log in successful, welcome " + user.Name + "! You will be logged in for 60 minutes.",
		})
	})
	return mux
}

func validatePassword(password string) error {
	lower := strings.ContainsAny(password, "abcdefghijklmnopqrstuvwxyz")
	upper := strings.ContainsAny(password, "ABCDEFGHIJKLMNOPQRSTUVWXYZ")
	digit := strings.ContainsAny(password, "0123456789")
	requirement := ""
	switch {
	case len([]rune(password)) < 8:
		requirement = "8 characters"
	case !lower && !upper:
		requirement = "1 lowercase letter and 1 capitalized letter"
	case !lower:
		requirement = "1 lowercase letter"
	case !upper:
		requirement = "1 capitalized letter"
	case !digit:
		requirement = "1 numerical number"
	}
	if requirement != "" {
		return fmt.Errorf("Password must contain at least %s. Please change your password.", requirement)
	}
	return nil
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

func writeJSONError(w http.ResponseWriter, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"message": message,
	})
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
