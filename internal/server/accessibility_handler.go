package server

import (
	"encoding/json"
	"net/http"
)

const stationNotFoundMsg = "Station not found."

type accessibilityResponse struct {
	StationName      string `json:"station_name"`
	HasElevator      bool   `json:"has_elevator"`
	HasEscalatorUp   bool   `json:"has_escalator_up"`
	HasEscalatorDown bool   `json:"has_escalator_down"`
}

// GET /accessibility?station=Name
func accessibilityHandler(csvPath string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		station := r.URL.Query().Get("station")
		if station == "" {
			writeJSONError(w, "missing required query parameter: station", http.StatusBadRequest)
			return
		}

		info, err := GetAccessibilityInfo(csvPath, station)
		if err != nil {
			if err.Error() == stationNotFoundMsg {
				writeJSONError(w, err.Error(), http.StatusNotFound)
				return
			}
			writeJSONError(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(accessibilityResponse{
			StationName:      info.StationName,
			HasElevator:      info.HasElevator,
			HasEscalatorUp:   info.HasEscalatorUp,
			HasEscalatorDown: info.HasEscalatorDown,
		})
	}
}
