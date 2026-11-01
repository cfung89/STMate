package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"strings"

	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/model"
	"github.com/google/uuid"
)

func RegisterHandler(users *db.UserStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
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
	}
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
