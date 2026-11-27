package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/model"
)

type PastRoutesResponse struct {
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
		_ = json.NewEncoder(w).Encode(PastRoutesResponse{
			Routes: routes.GetByUserID(session.UserID),
		})
	}
}
