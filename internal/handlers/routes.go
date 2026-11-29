package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/model"
	"github.com/google/uuid"
)

type RoutesResponse struct {
	Routes  []model.Route `json:"routes"`
	Message string        `json:"message,omitempty"`
}

func PastRoutesHandler(routes *db.RouteStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if routes == nil {
			WriteJSONError(w, "Route history unavailable.", http.StatusServiceUnavailable)
			return
		}

		session, ok := GetSessionFromContext(r.Context())
		if !ok {
			WriteJSONError(w, errUnauthorized.Error(), http.StatusUnauthorized)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(RoutesResponse{Routes: routes.GetByUserID(session.UserID)})
	}
}

func FavoriteRoutesHandler(users *db.UserStore, routes *db.RouteStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, ok := GetSessionFromContext(r.Context())
		if !ok {
			http.Error(w, "Unauthorized request for unauthenticated user.", http.StatusUnauthorized)
			return
		}

		user, ok := users.GetByID(session.UserID)
		if !ok {
			http.Error(w, "Unauthorized request for unauthenticated user.", http.StatusUnauthorized)
			return
		}

		if routes == nil {
			http.Error(w, "Favorite routes unavailable.", http.StatusServiceUnavailable)
			return
		}

		list := make([]model.Route, 0, len(user.Favourites))
		cleaned := make([]uuid.UUID, 0, len(user.Favourites))
		for _, routeID := range user.Favourites {
			route, found := routes.GetByID(routeID)
			if !found {
				continue
			}
			cleaned = append(cleaned, routeID)
			list = append(list, route)
		}
		user.Favourites = cleaned

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(RoutesResponse{Routes: list})
	}
}
