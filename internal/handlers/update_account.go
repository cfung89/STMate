package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/mail"
	"strings"

	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/model"
)

// Each endpoint accepts one field, for example {"email":"new@example.com"}.
func UpdateAccountHandler(users *db.UserStore, sessions *db.SessionStore, field string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Fields(r.Header.Get("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			http.Error(w, "Unauthorized request for unauthenticated user.", http.StatusUnauthorized)
			return
		}
		session, err := sessions.Validate(model.Token(parts[1]))
		if err != nil {
			http.Error(w, "Unauthorized request for unauthenticated user.", http.StatusUnauthorized)
			return
		}
		if _, exists := users.GetByID(session.UserID); !exists {
			http.Error(w, "Unauthorized request for unauthenticated user.", http.StatusUnauthorized)
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		decoder := json.NewDecoder(r.Body)
		var input map[string]string
		if err := decoder.Decode(&input); err != nil {
			http.Error(w, "Invalid account update JSON.", http.StatusBadRequest)
			return
		}
		value, exists := input[field]
		if err := decoder.Decode(&struct{}{}); err != io.EOF || !exists || len(input) != 1 {
			http.Error(w, "Invalid account update JSON.", http.StatusBadRequest)
			return
		}

		message := ""
		switch field {
		case "name":
			value = strings.TrimSpace(value)
			if value == "" {
				http.Error(w, "Name is required.", http.StatusBadRequest)
				return
			}
			message = "Username was successfully updated!"
		case "email":
			value = strings.ToLower(strings.TrimSpace(value))
			address, err := mail.ParseAddress(value)
			_, domain, _ := strings.Cut(value, "@")
			if err != nil || address.Address != value || !strings.Contains(domain, ".") || strings.HasSuffix(domain, ".") {
				http.Error(w, "Email is not valid, failed to update email.", http.StatusBadRequest)
				return
			}
			message = "Email was successfully updated!"
		case "password":
			if err := validatePassword(value); err != nil {
				message := strings.Replace(err.Error(), ". Please change your password.", ", failed to update password.", 1)
				http.Error(w, message, http.StatusBadRequest)
				return
			}
			value, err = hashPassword(value)
			if err != nil {
				http.Error(w, "Unable to update account.", http.StatusInternalServerError)
				return
			}
			message = "Password was successfully updated!"
		default:
			http.Error(w, "Invalid account field.", http.StatusBadRequest)
			return
		}

		if err := users.UpdateAccount(session.UserID, field, value); err != nil {
			if errors.Is(err, db.ErrEmailExists) {
				http.Error(w, "User with this email already exists, failed to update email.", http.StatusBadRequest)
			} else {
				http.Error(w, "Unable to update account.", http.StatusInternalServerError)
			}
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(message))
	}
}
