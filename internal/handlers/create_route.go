package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/model"
	"github.com/cfung89/stmate/internal/stm"
)

type CreateRouteRequest struct {
	Origin      string `json:"origin"`
	Destination string `json:"destination"`
}

func CreateRouteHandler(users *db.UserStore, routes *db.RouteStore, schedule *stm.Schedule) http.HandlerFunc {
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

		var input CreateRouteRequest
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

		route := model.NewRoute(session.UserID, canonicalOrigin, canonicalDestination)
		if err := routes.Add(*route); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "Transit route from %s to %s created successfully.", route.Origin, route.Destination)
	}
}
