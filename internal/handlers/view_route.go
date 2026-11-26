package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/model"
)

type ViewRouteResponse struct {
	model.Route
	RouteNumber int    `json:"route_number"`
	Message     string `json:"message"`
}

func ViewRouteHandler(users *db.UserStore, routes *db.RouteStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, ok := GetSessionFromContext(r.Context())
		if !ok {
			WriteJSONError(w, errUnauthorized.Error(), http.StatusUnauthorized)
			return
		}
		if _, exists := users.GetByID(session.UserID); !exists {
			WriteJSONError(w, errUnauthorized.Error(), http.StatusUnauthorized)
			return
		}

		routeNumber, err := strconv.Atoi(r.PathValue("id"))
		// check id must be positive
		if err != nil || routeNumber < 1 {
			WriteJSONError(w, "Route not found.", http.StatusNotFound)
			return
		}
		userRoutes := routes.GetByUserID(session.UserID)

		// for a route ID that exceeds the number of routes the user saved
		if routeNumber > len(userRoutes) {
			WriteJSONError(w, "Route not found.", http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(ViewRouteResponse{
			Route:       userRoutes[routeNumber-1],
			RouteNumber: routeNumber,
			Message:     "Route details retrieved successfully.",
		})
	}
}
