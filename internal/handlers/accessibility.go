package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/cfung89/stmate/internal/stm"
)

func AccessibilityHandler(accessibility stm.AccessibilityMap) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		station := r.URL.Query().Get("station")

		if station == "" {
			WriteJSONError(w, "missing required query parameter: station", http.StatusBadRequest)
			return
		}

		stationAccessibility, exists := accessibility[station]
		if !exists {
			WriteJSONError(w, "Station not found.", http.StatusNotFound)
			return
		}

		if stationAccessibility.DataUnavailable {
			WriteJSONError(
				w,
				"An error has occurred; accessibility information is unavailable for this station.",
				http.StatusInternalServerError,
			)
			return
		}

		log.Printf("Successfully retrieved accessibility data for %s.", station)

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(stationAccessibility)
	}
}
