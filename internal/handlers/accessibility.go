package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/cfung89/stmate/internal/stm"
)

var ErrStationNotFound = errors.New("Station not found.")

// GET /accessibility?station=Name
func AccessibilityHandler(accessibility stm.AccessibilityMap) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		station := r.URL.Query().Get("station")
		if station == "" {
			WriteJSONError(w, "missing required query parameter: station", http.StatusBadRequest)
			return
		}

		accessibility, exists := accessibility[station]
		if !exists {
			WriteJSONError(w, ErrStationNotFound.Error(), http.StatusNotFound)
			return
		}

		log.Printf("Successfully retrieved accessibility data for %s.", station)

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(accessibility)
	}
}
