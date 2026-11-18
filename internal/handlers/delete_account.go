package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/cfung89/stmate/internal/db"
)

type DeleteRequest struct {
	Choice *string `json:"choice"`
}

func DeleteAccountHandler(users *db.UserStore, sessions *db.SessionStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, ok := GetSessionFromContext(r.Context())
		if !ok {
			http.Error(w, errUnauthorized.Error(), http.StatusUnauthorized)
			return
		}
		if _, exists := users.GetByID(session.UserID); !exists {
			http.Error(w, errUnauthorized.Error(), http.StatusUnauthorized)
			return
		}

		var input DeleteRequest
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&input); err != nil {
			http.Error(w, "Invalid request payload.", http.StatusBadRequest)
			return
		}
		if err := decoder.Decode(&struct{}{}); err != io.EOF {
			http.Error(w, "Invalid logout JSON.", http.StatusBadRequest)
			return
		}
		if input.Choice == nil {
			http.Error(w, "Argument not recognized. Please try again.", http.StatusBadRequest)
			return
		}

		var message string
		switch strings.ToLower(strings.TrimSpace(*input.Choice)) {
		case "cancel":
			message = "Account deletion cancelled."
		case "yes":
			// Revoke access before removing the account.
			if err := sessions.RevokeUserSessions(session.UserID); err != nil {
				http.Error(w, "Failed to revoke account sessions.", http.StatusInternalServerError)
				return
			}
			if err := users.DeleteAccount(session.UserID); err != nil {
				http.Error(w, "Failed to delete account.", http.StatusInternalServerError)
				return
			}
			message = "Account was successfully deleted!"
		default:
			http.Error(w, "Argument not recognized. Please try again.", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(message))
	}
}
