package server

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/model"
	"github.com/cfung89/stmate/internal/stmapi"
)

var errScheduleUnavailable = errors.New("Schedule information unavailable")

type ArrivalPeriod struct {
	model.ServicePeriod
	ServiceDate time.Time `json:"service_date"`
}

type ArrivalService struct {
	Station      string          `json:"station"`
	Line         string          `json:"line"`
	Route        string          `json:"route"`
	Destinations [2]string       `json:"destinations"`
	Available    bool            `json:"available"`
	Periods      []ArrivalPeriod `json:"periods"`
}

type ArrivalData struct {
	Stations *db.StationStore
	Lines    *db.LineStore
	Services []ArrivalService
	Coverage model.ServicePeriod
	Source   string
	Now      func() time.Time
	Read     func(string, string, time.Time) ([]stmapi.ScheduledArrival, error)
}

type directionResponse struct {
	Destination string      `json:"destination"`
	Arrivals    []time.Time `json:"arrivals"`
	Message     string      `json:"message,omitempty"`
}

type arrivalResponse struct {
	Source            string              `json:"source"`
	Station           string              `json:"station"`
	Line              string              `json:"line,omitempty"`
	SelectionRequired bool                `json:"selection_required,omitempty"`
	AvailableLines    []string            `json:"available_lines,omitempty"`
	Directions        []directionResponse `json:"directions,omitempty"`
	Message           string              `json:"message,omitempty"`
}

func arrivalsHandler(data *ArrivalData) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if data == nil || data.Stations == nil || data.Lines == nil || data.Read == nil {
			writeJSONError(w, errScheduleUnavailable.Error(), http.StatusServiceUnavailable)
			return
		}
		log.Println("Sucessfully retrieved arrival times data")

		query := r.URL.Query()
		selection, err := selectStationLine(
			data.Stations, data.Lines, query.Get("station"), query.Get("line"),
		)
		if err != nil {
			log.Printf("Could not retrieve information for station %s on line %s. Error: %s", query.Get("station"), query.Get("line"), err)
			writeJSONError(w, err.Error(), http.StatusBadRequest)
			return
		}

		result := arrivalResponse{Source: data.Source, Station: selection.Station.Name}

		// An interchange requires a line choice before querying its schedule.
		if selection.Line == nil {
			result.SelectionRequired = true
			for _, line := range selection.AvailableLines {
				result.AvailableLines = append(result.AvailableLines, line.Name)
			}
		} else {
			now := time.Now()
			if data.Now != nil {
				now = data.Now()
			}

			result, err = nextArrivals(data, selection, now)
			if err != nil {
				writeJSONError(w, errScheduleUnavailable.Error(), http.StatusServiceUnavailable)
				return
			}
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
	}
}

func nextArrivals(data *ArrivalData, selection stationSelection, now time.Time) (arrivalResponse, error) {
	location, err := time.LoadLocation("America/Toronto")
	if err != nil {
		return arrivalResponse{}, err
	}
	now = now.In(location)

	var service *ArrivalService
	for i := range data.Services {
		candidate := &data.Services[i]
		if strings.EqualFold(candidate.Station, selection.Station.Name) &&
			strings.EqualFold(candidate.Line, selection.Line.Name) {
			service = candidate
			break
		}
	}

	if service == nil || !service.Available || service.Route == "" || service.Periods == nil ||
		service.Destinations[0] == "" || service.Destinations[1] == "" ||
		service.Destinations[0] == service.Destinations[1] {
		return arrivalResponse{}, errScheduleUnavailable
	}

	// Coverage establishes that gaps between published periods mean closed service.
	if !data.Coverage.StartTime.Before(data.Coverage.EndTime) ||
		now.Before(data.Coverage.StartTime) || !now.Before(data.Coverage.EndTime) {
		return arrivalResponse{}, errScheduleUnavailable
	}

	result := arrivalResponse{
		Source: data.Source, Station: selection.Station.Name, Line: selection.Line.Name,
	}
	for _, destination := range service.Destinations {
		result.Directions = append(result.Directions, directionResponse{
			Destination: destination,
			Arrivals:    make([]time.Time, 0),
		})
	}

	var period *ArrivalPeriod
	for i := range service.Periods {
		candidate := &service.Periods[i]
		if !candidate.StartTime.Before(candidate.EndTime) || candidate.ServiceDate.IsZero() {
			return arrivalResponse{}, errScheduleUnavailable
		}
		if !now.Before(candidate.StartTime) && now.Before(candidate.EndTime) {
			if period != nil {
				return arrivalResponse{}, errScheduleUnavailable
			}
			period = candidate
		}
	}

	// A known closed period succeeds with two empty directions.
	if period != nil {
		date := period.ServiceDate.In(location)
		arrivals, err := data.Read(service.Station, service.Line, date)
		if err != nil {
			return arrivalResponse{}, err
		}

		for _, arrival := range arrivals {
			if arrival.Line != service.Route {
				continue
			}

			direction := -1
			for i, destination := range service.Destinations {
				if arrival.Destination == destination {
					direction = i
					break
				}
			}
			if direction == -1 {
				return arrivalResponse{}, errScheduleUnavailable
			}

			at, err := arrivalTime(arrival.Time, date)
			if err != nil {
				return arrivalResponse{}, err
			}
			if at.Before(now) || !at.Before(period.EndTime) {
				continue
			}

			result.Directions[direction].Arrivals = append(result.Directions[direction].Arrivals, at)
		}
	}

	empty := 0
	for i := range result.Directions {
		direction := &result.Directions[i]
		sort.Slice(direction.Arrivals, func(a, b int) bool {
			return direction.Arrivals[a].Before(direction.Arrivals[b])
		})
		if len(direction.Arrivals) > 3 {
			direction.Arrivals = direction.Arrivals[:3]
		}
		if len(direction.Arrivals) == 0 {
			direction.Message = "No trains scheduled"
			empty++
		}
	}
	if empty == len(result.Directions) {
		result.Message = "No trains scheduled"
	}

	return result, nil
}

func arrivalTime(value string, date time.Time) (time.Time, error) {
	parts := strings.Split(value, ":")
	if len(parts) != 3 {
		return time.Time{}, errScheduleUnavailable
	}

	hour, hourErr := strconv.Atoi(parts[0])
	minute, minuteErr := strconv.Atoi(parts[1])
	second, secondErr := strconv.Atoi(parts[2])
	if hourErr != nil || minuteErr != nil || secondErr != nil ||
		hour < 0 || minute < 0 || minute > 59 || second < 0 || second > 59 {
		return time.Time{}, errScheduleUnavailable
	}

	// time.Date normalizes service-day hours such as 24:04 into the next day.
	return time.Date(
		date.Year(), date.Month(), date.Day(),
		hour, minute, second, 0, date.Location(),
	), nil
}
