package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/cfung89/stmate/internal/auth"
	"github.com/cfung89/stmate/internal/db"
)

func LoginHandler(users *db.UserStore, sessions *db.SessionStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input struct{ Email, Password string }
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&input); err != nil {
			WriteJSONError(w, "Invalid login JSON.", http.StatusBadRequest)
			return
		}
		if err := decoder.Decode(&struct{}{}); err != io.EOF {
			WriteJSONError(w, "Invalid login JSON.", http.StatusBadRequest)
			return
		}
		input.Email = strings.ToLower(strings.TrimSpace(input.Email))
		
		if input.Email == "" {
			WriteJSONError(w, "Please enter your email.", http.StatusBadRequest)
			return
		}
		if input.Password == "" {
			WriteJSONError(w, "Please enter your password.", http.StatusBadRequest)
			return
		}

		user, exists := users.GetByEmail(input.Email)
		if !exists {
			WriteJSONError(w, "The account email or password is invalid.", http.StatusBadRequest)
			return
		}
		if err := verifyPassword(input.Password, user.PasswordHash); err != nil {
			WriteJSONError(w, "The account email or password is invalid.", http.StatusBadRequest)
			return
		}

		session, err := auth.NewSession(user.ID, 60*time.Minute)
		if err != nil {
			WriteJSONError(w, "Unable to login, failed to create session.", http.StatusBadRequest)
			return
		}

		if err := sessions.Add(session); err != nil {
			WriteJSONError(w, "Failed to add session to session store.", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"token":   string(session.Token),
			"expiry":  session.ExpiresAt.String(),
			"message": "User is now logged in",
		})
	}
}
