package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/cfung89/stmate/internal/stm"
)

var (
	errScheduleUnavailable = errors.New("Schedule information unavailable")
	errUnknownStation      = errors.New("Unknown station")
)

type ArrivalsResponse struct {
	Arrivals []stm.ScheduledArrival `json:"arrivals"`
	Message  string                 `json:"message"`
}

func ArrivalsHandler(schedule *stm.Schedule) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if schedule == nil {
			writeJSONError(w, errScheduleUnavailable.Error(), http.StatusServiceUnavailable)
			return
		}

		query := r.URL.Query()
		station := strings.TrimSpace(query.Get("station"))
		line := strings.TrimSpace(query.Get("line"))

		if station == "" {
			writeJSONError(w, errScheduleUnavailable.Error(), http.StatusBadRequest)
			return
		}

		// Verify station existence and look up its corresponding lines
		stationFound := false
		stationLinesMap := make(map[string]bool)
		for _, stopTime := range schedule.StopTimes {
			s, exists := schedule.Stations[stopTime.StopID]
			if exists && strings.EqualFold(s.Name, station) {
				stationFound = true
				if trip, ok := schedule.Trips[stopTime.TripID]; ok {
					if route, ok := schedule.Routes[trip.RouteID]; ok {
						stationLinesMap[route.Name] = true
					}
				}
			}
		}

		if !stationFound {
			writeJSONError(w, errUnknownStation.Error(), http.StatusBadRequest)
			return
		}

		var availableLines []string
		for l := range stationLinesMap {
			availableLines = append(availableLines, l)
		}

		// Line selection & auto-resolution logic
		if line == "" {
			if len(availableLines) == 1 {
				line = availableLines[0] // Auto-select single-line station
			} else if len(availableLines) > 1 {
				// Interchange station: line selection required
				writeJSONError(w, "Line selection is required", http.StatusBadRequest)
				return
			}
		} else {
			// Validate requested line serves this station
			validLine := false
			for _, l := range availableLines {
				if strings.EqualFold(l, line) {
					validLine = true
					break
				}
			}
			if !validLine {
				writeJSONError(w, "Line does not serve this station", http.StatusBadRequest)
				return
			}
		}

		queryTime := time.Now() // defaults to now, allows override for testing

		// Fetch all arrivals on date
		arrivals, err := schedule.GetArrivalsOnDate(station, queryTime)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Filter by line, query time, and cap at max 3 per direction (destination)
		destinationCounts := make(map[string]int)
		var filteredArrivals []stm.ScheduledArrival
		queryTimeStr := queryTime.Format("15:04")
		for _, arr := range arrivals {
			// Ensure it matches the requested/resolved line
			if !strings.EqualFold(arr.Line, line) {
				continue
			}

			// Skip past arrivals
			if arr.Time < queryTimeStr {
				continue
			}

			// Cap at 3 per destination
			if destinationCounts[arr.Destination] < 3 {
				destinationCounts[arr.Destination]++
				filteredArrivals = append(filteredArrivals, arr)
			}
		}

		log.Printf("Successfully retrieved arrival data for station %s on line %s.", station, line)

		response := ArrivalsResponse{Arrivals: filteredArrivals}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}
}
