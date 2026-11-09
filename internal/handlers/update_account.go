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
			WriteJSONError(w, "Unauthorized request for unauthenticated user.", http.StatusUnauthorized)
			return
		}
		session, err := sessions.Validate(model.Token(parts[1]))
		if err != nil {
			WriteJSONError(w, "Unauthorized request for unauthenticated user.", http.StatusUnauthorized)
			return
		}
		if _, exists := users.GetByID(session.UserID); !exists {
			WriteJSONError(w, "Unauthorized request for unauthenticated user.", http.StatusUnauthorized)
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		decoder := json.NewDecoder(r.Body)
		var input map[string]string
		if err := decoder.Decode(&input); err != nil {
			WriteJSONError(w, "Invalid account update JSON.", http.StatusBadRequest)
			return
		}
		value, exists := input[field]
		if err := decoder.Decode(&struct{}{}); err != io.EOF || !exists || len(input) != 1 {
			WriteJSONError(w, "Invalid account update JSON.", http.StatusBadRequest)
			return
		}

		message := ""
		switch field {
		case "name":
			value = strings.TrimSpace(value)
			if value == "" {
				WriteJSONError(w, "Name is required.", http.StatusBadRequest)
				return
			}
			message = "Username was successfully updated!"
		case "email":
			value = strings.ToLower(strings.TrimSpace(value))
			address, err := mail.ParseAddress(value)
			_, domain, _ := strings.Cut(value, "@")
			if err != nil || address.Address != value || !strings.Contains(domain, ".") || strings.HasSuffix(domain, ".") {
				WriteJSONError(w, "Email is not valid, failed to update email.", http.StatusBadRequest)
				return
			}
			message = "Email was successfully updated!"
		case "password":
			if err := validatePassword(value); err != nil {
				message := strings.Replace(err.Error(), ". Please change your password.", ", failed to update password.", 1)
				WriteJSONError(w, message, http.StatusBadRequest)
				return
			}
			value, err = hashPassword(value)
			if err != nil {
				WriteJSONError(w, "Unable to update account.", http.StatusInternalServerError)
				return
			}
			message = "Password was successfully updated!"
		default:
			WriteJSONError(w, "Invalid account field.", http.StatusBadRequest)
			return
		}

		if err := users.UpdateAccount(session.UserID, field, value); err != nil {
			if errors.Is(err, db.ErrEmailExists) {
				WriteJSONError(w, "User with this email already exists, failed to update email.", http.StatusBadRequest)
			} else {
				WriteJSONError(w, "Unable to update account.", http.StatusInternalServerError)
			}
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"message": message})
	}
}
