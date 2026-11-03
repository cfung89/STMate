package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/cfung89/stmate/internal/stm"
)

const (
	// Arrivals on the day after the query date still count as "tonight's" service
	// when they are before this hour (e.g. a 00:04 train for a 23:58 query).
	nextDayCutoffHour = 3

	// Maximum number of upcoming arrivals returned per direction.
	maxArrivalsPerDestination = 3

	noTrainsMessage = "No trains scheduled"
)

var (
	errScheduleUnavailable = errors.New("Schedule information unavailable")
	errUnknownStation      = errors.New("Unknown station")
	errStationRequired     = errors.New("Station is required")
	errLineRequired        = errors.New("Line selection is required")
	errLineNotServing      = errors.New("Line does not serve this station")
)

type ArrivalsResponse struct {
	Arrivals []stm.ScheduledArrival `json:"arrivals"`
	Message  string                 `json:"message"`
}

type datedArrival struct {
	arrival stm.ScheduledArrival
	at      time.Time
}

func ArrivalsHandler(schedule *stm.Schedule, now func() time.Time) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if schedule == nil {
			WriteJSONError(w, errScheduleUnavailable.Error(), http.StatusServiceUnavailable)
			return
		}

		query := r.URL.Query()
		station := strings.TrimSpace(query.Get("station"))
		line := strings.TrimSpace(query.Get("line"))

		if station == "" {
			WriteJSONError(w, errStationRequired.Error(), http.StatusBadRequest)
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
			WriteJSONError(w, errUnknownStation.Error(), http.StatusBadRequest)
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
				WriteJSONError(w, errLineRequired.Error(), http.StatusBadRequest)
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
				WriteJSONError(w, errLineNotServing.Error(), http.StatusBadRequest)
				return
			}
		}

		queryTime := now()

		upcoming, err := upcomingArrivals(schedule, station, line, queryTime)
		if err != nil {
			WriteJSONError(w, err.Error(), http.StatusBadRequest)
			return
		}

		// Cap at 3 per destination (arrivals are already sorted by full timestamp)
		destinationCounts := make(map[string]int)
		filteredArrivals := []stm.ScheduledArrival{}
		for _, c := range upcoming {
			if destinationCounts[c.arrival.Destination] < maxArrivalsPerDestination {
				destinationCounts[c.arrival.Destination]++
				filteredArrivals = append(filteredArrivals, c.arrival)
			}
		}

		log.Printf("Successfully retrieved arrival data for station %s on line %s.", station, line)

		response := ArrivalsResponse{Arrivals: filteredArrivals}
		if len(filteredArrivals) == 0 {
			response.Message = noTrainsMessage
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}
}

// upcomingArrivals returns the arrivals on the given line that are at or after queryTime,
// sorted by full timestamp. It looks at the query date and the following date, but only
// keeps next-date arrivals that fall before the cutoff hour, so that trains after midnight
// are shown while next morning's first trains are not used to fill empty slots.
func upcomingArrivals(schedule *stm.Schedule, station, line string, queryTime time.Time) ([]datedArrival, error) {
	loc := queryTime.Location()
	cutoff := time.Date(queryTime.Year(), queryTime.Month(), queryTime.Day()+1, nextDayCutoffHour, 0, 0, 0, loc)

	var candidates []datedArrival
	for _, day := range []time.Time{queryTime, queryTime.AddDate(0, 0, 1)} {
		arrivals, err := schedule.GetArrivalsOnDate(station, day)
		if err != nil {
			return nil, err
		}

		for _, arr := range arrivals {
			if !strings.EqualFold(arr.Line, line) {
				continue
			}

			t, err := time.Parse("15:04", arr.Time)
			if err != nil {
				continue // skip times that are not plain HH:MM
			}

			at := time.Date(day.Year(), day.Month(), day.Day(), t.Hour(), t.Minute(), 0, 0, loc)
			if at.Before(queryTime) || !at.Before(cutoff) {
				continue
			}

			candidates = append(candidates, datedArrival{arrival: arr, at: at})
		}
	}

	sort.SliceStable(candidates, func(i, j int) bool {
		return candidates[i].at.Before(candidates[j].at)
	})

	return candidates, nil
}
