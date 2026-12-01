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
	IncidentStore     *db.IncidentStore
	RouteStore        *db.RouteStore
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
	mux.HandleFunc("PATCH /account", handlers.RequireLogin(s.SessionStore, http.Error, handlers.UpdateAccountHandler(s.UserStore)))
	mux.HandleFunc("DELETE /account", handlers.RequireLogin(s.SessionStore, http.Error, handlers.DeleteAccountHandler(s.UserStore, s.SessionStore)))
	mux.HandleFunc("GET /arrivals", handlers.RequireLogin(s.SessionStore, handlers.WriteJSONError, handlers.ArrivalsHandler(s.Schedule, s.Now)))
	mux.HandleFunc("GET /accessibility", handlers.RequireLogin(s.SessionStore, handlers.WriteJSONError, handlers.AccessibilityHandler(s.Accessibility)))
	mux.HandleFunc("GET /metro/status", handlers.RequireLogin(s.SessionStore, handlers.WriteJSONError, handlers.MetroStatusHandler(s.MetroStatusReader)))
	mux.HandleFunc("GET /metro/status/{line}", handlers.RequireLogin(s.SessionStore, handlers.WriteJSONError, handlers.MetroStatusHandler(s.MetroStatusReader)))
	mux.HandleFunc("POST /api/incidents", handlers.RequireLogin(s.SessionStore, http.Error, handlers.CreateIncidentHandler(s.UserStore, s.IncidentStore, s.Schedule)))
	mux.HandleFunc("GET /routes/history", handlers.RequireLogin(s.SessionStore, handlers.WriteJSONError, handlers.PastRoutesHandler(s.RouteStore)))
	mux.HandleFunc("GET /routes/favorites", handlers.RequireLogin(s.SessionStore, handlers.WriteJSONError, handlers.FavoriteRoutesHandler(s.UserStore, s.RouteStore)))
	mux.HandleFunc("POST /api/routes", handlers.RequireLogin(s.SessionStore, http.Error, handlers.CreateRouteHandler(s.UserStore, s.RouteStore, s.Schedule)))
	mux.HandleFunc("GET /api/routes/{id}", handlers.RequireLogin(s.SessionStore, handlers.WriteJSONError, handlers.ViewRouteHandler(s.UserStore, s.RouteStore)))
	mux.HandleFunc("POST /api/routes/favorites", handlers.RequireLogin(s.SessionStore, http.Error, handlers.AddFavoriteRouteHandler(s.UserStore, s.RouteStore, s.Schedule)))
	mux.HandleFunc("DELETE /api/routes/favorites", handlers.RequireLogin(s.SessionStore, http.Error, handlers.RemoveFavoriteRouteHandler(s.UserStore, s.RouteStore, s.Schedule)))
	return mux
}
