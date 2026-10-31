package server

import (
	"encoding/json"
	"net/http"

	"github.com/cfung89/stmate/internal/db"
)

func New(users *db.UserStore, sessions *db.SessionStore, arrivals ...*ArrivalData) http.Handler {
	return NewWithMetroStatus(users, sessions, nil, arrivals...)
}

func NewWithMetroStatus(users *db.UserStore, sessions *db.SessionStore, read MetroStatusReader, arrivals ...*ArrivalData) http.Handler {
	var data *ArrivalData
	if len(arrivals) > 0 {
		data = arrivals[0]
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /register", registerHandler(users))
	mux.HandleFunc("POST /login", loginHandler(users, sessions))
	mux.HandleFunc("POST /logout", logoutHandler(sessions))
	mux.HandleFunc("GET /arrivals", requireLogin(sessions, arrivalsHandler(data)))
	mux.HandleFunc("GET /metro/status", metroStatusHandler(read))
	mux.HandleFunc("GET /metro/status/{line}", metroStatusHandler(read))
	mux.HandleFunc("GET /accessibility", requireLogin(sessions, accessibilityHandler("data/stm_station_accessibility.csv")))
	return mux
}

func writeJSONError(w http.ResponseWriter, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"message": message,
	})
}
