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
			http.Error(w, "Invalid logout JSON.", http.StatusBadRequest)
			return
		}
		if err := decoder.Decode(&struct{}{}); err != io.EOF {
			http.Error(w, "Invalid logout JSON.", http.StatusBadRequest)
			return
		}

		token := model.Token(input.Token)
		if err := s.RevokeSession(token); err != nil {
			http.Error(w, "Failed to invalidate session token on backend.", http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Successfully logged out!"))
	}
}
