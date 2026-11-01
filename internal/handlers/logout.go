package handlers

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/model"
)

func LogoutHandler(s *db.SessionStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input struct{ Token string }
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&input); err != nil {
			writeJSONError(w, "Invalid logout JSON.", http.StatusBadRequest)
			return
		}
		if err := decoder.Decode(&struct{}{}); err != io.EOF {
			writeJSONError(w, "Invalid logout JSON.", http.StatusBadRequest)
			return
		}

		token := model.Token(input.Token)
		if err := s.RevokeSession(token); err != nil {
			writeJSONError(w, "Failed to invalidate session token on backend.", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Successfully logged out!",
		})
	}
}
