package server

import (
	"net/http"
	"strings"

	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/model"
)

// requireLogin checks the session before running a protected handler.
func requireLogin(sessions *db.SessionStore, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Fields(r.Header.Get("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			writeJSONError(w, "Unauthorized request for unauthenticated user.", http.StatusUnauthorized)
			return
		}
		if _, err := sessions.Validate(model.Token(parts[1])); err != nil {
			writeJSONError(w, "Unauthorized request for unauthenticated user.", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}
