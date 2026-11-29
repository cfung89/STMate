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

type AddFavoriteRouteRequest struct {
	Origin      string `json:"origin"`
	Destination string `json:"destination"`
}

func AddFavoriteRouteHandler(users *db.UserStore, routes *db.RouteStore, schedule *stm.Schedule) http.HandlerFunc {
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

		var input AddFavoriteRouteRequest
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
			http.Error(w, errScheduleUnavailable.Error(), http.StatusServiceUnavailable)
			return
		}
		canonicalOrigin, found := findStation(schedule, origin)
		if !found {
			http.Error(w, fmt.Sprintf("Invalid route origin %s.", origin), http.StatusBadRequest)
			return
		}
		canonicalDestination, found := findStation(schedule, destination)
		if !found {
			http.Error(w, fmt.Sprintf("Invalid route destination %s.", destination), http.StatusBadRequest)
			return
		}

		if strings.EqualFold(canonicalOrigin, canonicalDestination) {
			http.Error(w, "Origin and destination cannot be the same.", http.StatusBadRequest)
			return
		}
		if err := users.AddFavoriteRoute(routes, session.UserID, canonicalOrigin, canonicalDestination); err != nil {
			switch {
			case errors.Is(err, db.ErrFavoriteExists):
				http.Error(w, err.Error(), http.StatusBadRequest)
			case errors.Is(err, db.ErrFavoriteUserNotFound):
				http.Error(w, errUnauthorized.Error(), http.StatusUnauthorized)
			default:
				http.Error(w, "Failed to add favorite metro route.", http.StatusInternalServerError)
			}
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "Favorite metro route from %s to %s added successfully.", canonicalOrigin, canonicalDestination)
	}
}
