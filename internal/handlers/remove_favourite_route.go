package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/stm"
)

type RemoveFavoriteRouteRequest struct {
	Origin      string `json:"origin"`
	Destination string `json:"destination"`
}

// RemoveFavoriteRouteHandler removes a route from the logged-in user's
// favorites. It is registered behind RequireLogin, and re-checks the session
// and user itself, like AddFavoriteRouteHandler does.
func RemoveFavoriteRouteHandler(users *db.UserStore, routes *db.RouteStore, schedule *stm.Schedule) http.HandlerFunc {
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

		var input RemoveFavoriteRouteRequest
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&input); err != nil {
			http.Error(w, "Invalid request payload.", http.StatusBadRequest)
			return
		}
		if err := decoder.Decode(&struct{}{}); err != io.EOF {
			http.Error(w, "Invalid request payload.", http.StatusBadRequest)
			return
		}
		origin := strings.TrimSpace(input.Origin)
		destination := strings.TrimSpace(input.Destination)
		if origin == "" || destination == "" {
			http.Error(w, "Both an origin and a destination are required.", http.StatusBadRequest)
			return
		}
		if schedule == nil {
			http.Error(w, "Unknown metro route.", http.StatusBadRequest)
			return
		}
		canonicalOrigin, found := findStation(schedule, origin)
		if !found {
			http.Error(w, "Unknown metro route.", http.StatusBadRequest)
			return
		}
		canonicalDestination, found := findStation(schedule, destination)
		if !found {
			http.Error(w, "Unknown metro route.", http.StatusBadRequest)
			return
		}

		removed, err := users.RemoveFavoriteRoute(routes, session.UserID, canonicalOrigin, canonicalDestination)
		if err != nil {
			switch {
			case errors.Is(err, db.ErrFavoriteNotFound):
				http.Error(w, err.Error(), http.StatusNotFound)
			case errors.Is(err, db.ErrFavoriteUserNotFound):
				http.Error(w, errUnauthorized.Error(), http.StatusUnauthorized)
			default:
				http.Error(w, "Failed to remove favorite metro route.", http.StatusInternalServerError)
			}
			return
		}

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "Favorite metro route from %s to %s removed successfully.", removed.Origin, removed.Destination)
	}
}
