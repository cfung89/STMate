package server

import (
	"encoding/json"
	"net/http"

	"github.com/cfung89/stmate/internal/db"
)

func New(users *db.UserStore, sessions *db.SessionStore) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /register", registerHandler(users))
	mux.HandleFunc("POST /login", loginHandler(users, sessions))
	mux.HandleFunc("POST /logout", logoutHandler(sessions))
	mux.HandleFunc("GET /arrivals", requireLogin(sessions, arrivalsHandler))
	return mux
}

func arrivalsHandler(w http.ResponseWriter, r *http.Request) {
	// TODO: Replace this placeholder with the arrival queries from TID014.
	writeJSONError(w, "Arrival queries are not implemented yet.", http.StatusNotImplemented)
}

func writeJSONError(w http.ResponseWriter, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"message": message,
	})
}
