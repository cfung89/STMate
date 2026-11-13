package handlers

import (
	"encoding/json"
	"net/http"
	"net/mail"
	"strings"

	"github.com/cfung89/stmate/internal/db"
)

type UpdateRequest struct {
	Name     *string `json:"name,omitempty"`
	Email    *string `json:"email,omitempty"`
	Password *string `json:"password,omitempty"`
}

func UpdateAccountHandler(users *db.UserStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, ok := GetSessionFromContext(r.Context())
		if !ok {
			http.Error(w, errUnauthorized.Error(), http.StatusUnauthorized)
			return
		}
		user, ok := users.GetByID(session.UserID)
		if !ok {
			http.Error(w, errUnauthorized.Error(), http.StatusUnauthorized)
			return
		}

		msgs := make([]string, 0)

		var req UpdateRequest
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&req); err != nil {
			http.Error(w, "Invalid request payload.", http.StatusBadRequest)
			return
		}

		if req.Name == nil && req.Email == nil && req.Password == nil {
			http.Error(w, "No update fields provided.", http.StatusBadRequest)
			return
		}

		if req.Name != nil {
			value := strings.TrimSpace(*req.Name)
			if value == "" {
				http.Error(w, "Name not required.", http.StatusBadRequest)
				return
			}
			if err := users.UpdateAccount(user.ID, "name", value); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			msgs = append(msgs, "Username was successfully updated!")
		}

		if req.Email != nil {
			value := strings.ToLower(strings.TrimSpace(*req.Email))
			address, err := mail.ParseAddress(value)
			_, domain, _ := strings.Cut(value, "@")
			if err != nil || address.Address != value || !strings.Contains(domain, ".") || strings.HasSuffix(domain, ".") {
				http.Error(w, "Email is not valid, failed to update email.", http.StatusBadRequest)
				return
			}
			if err := users.UpdateAccount(user.ID, "email", *req.Email); err != nil {
				if err == db.ErrEmailExists {
					http.Error(w, "User with this email already exists, failed to update email.", http.StatusBadRequest)
					return
				}
				http.Error(w, "Failed to update email.", http.StatusBadRequest)
				return
			}
			msgs = append(msgs, "Email was successfully updated!")
		}

		if req.Password != nil {
			value := strings.TrimSpace(*req.Password)
			if err := validatePassword(value); err != nil {
				http.Error(w, strings.Replace(err.Error(), ". Please change your password.", ", failed to update password.", 1), http.StatusBadRequest)
				return
			}
			hashedPass, err := hashPassword(*req.Password)
			if err != nil {
				http.Error(w, "Failed to update password.", http.StatusBadRequest)
				return
			}
			if err := users.UpdateAccount(user.ID, "password", hashedPass); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			msgs = append(msgs, "Password was successfully updated!")
		}

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(strings.Join(msgs, "\n")))
	}
}
