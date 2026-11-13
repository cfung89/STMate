package server

import (
	"net/http"
	"time"

	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/handlers"
	"github.com/cfung89/stmate/internal/stm"
)

type ServerData struct {
	UserStore         *db.UserStore
	SessionStore      *db.SessionStore
	IncidentStore      *db.IncidentStore
	MetroStatusReader func() ([]stm.MetroLineStatus, error)
	Accessibility     stm.AccessibilityMap
	Schedule          *stm.Schedule
	Now               func() time.Time
}

func (s *ServerData) NewServer() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /register", handlers.RegisterHandler(s.UserStore))
	mux.HandleFunc("POST /login", handlers.LoginHandler(s.UserStore, s.SessionStore))
	mux.HandleFunc("POST /logout", handlers.LogoutHandler(s.SessionStore))
	mux.HandleFunc("PATCH /account/name", handlers.UpdateAccountHandler(s.UserStore, s.SessionStore, "name"))
	mux.HandleFunc("PATCH /account/email", handlers.UpdateAccountHandler(s.UserStore, s.SessionStore, "email"))
	mux.HandleFunc("PATCH /account/password", handlers.UpdateAccountHandler(s.UserStore, s.SessionStore, "password"))
	mux.HandleFunc("GET /arrivals", handlers.RequireLogin(s.SessionStore, handlers.ArrivalsHandler(s.Schedule, s.Now)))
	mux.HandleFunc("GET /accessibility", handlers.RequireLogin(s.SessionStore, handlers.AccessibilityHandler(s.Accessibility)))
	mux.HandleFunc("GET /metro/status", handlers.RequireLogin(s.SessionStore, handlers.MetroStatusHandler(s.MetroStatusReader)))
	mux.HandleFunc("GET /metro/status/{line}", handlers.RequireLogin(s.SessionStore, handlers.MetroStatusHandler(s.MetroStatusReader)))
	return mux
}
