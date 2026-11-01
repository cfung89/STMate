package stm

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type Station struct {
	Name string
}

type Route struct {
	Name string
}

type Trip struct {
	RouteID     string
	ServiceID   string
	Destination string
}

type ScheduledArrival struct {
	Time        string `json:"time"`
	Line        string `json:"line"`
	Destination string `json:"destination"`
}

type stopTime struct {
	StopID string
	TripID string
	Time   string
}

type calendar struct {
	Days      [7]bool
	StartDate string
	EndDate   string
}

type Schedule struct {
	Stations   map[string]Station        `json:"stations"`
	Routes     map[string]Route          `json:"routes"`
	Trips      map[string]Trip           `json:"trips"`
	StopTimes  []stopTime                `json:"stop_times"`
	Calendars  map[string]calendar       `json:"calendars"`
	Exceptions map[string]map[string]int `json:"exceptions"`
}

func (schedule *Schedule) GetArrivalsOnDate(stationName string, date time.Time) ([]ScheduledArrival, error) {
	stationName = strings.TrimSpace(stationName)
	if stationName == "" {
		return nil, fmt.Errorf("station name cannot be empty")
	}

	dateString := date.Format("20060102")
	weekday := (int(date.Weekday()) + 6) % 7
	var arrivals []ScheduledArrival

	for _, stopTime := range schedule.StopTimes {
		// Check if the stop time corresponds to the specified station and if the trip runs on the given date
		station, exists := schedule.Stations[stopTime.StopID]
		if !exists || !strings.EqualFold(station.Name, stationName) {
			continue
		}

		// Check if the trip exists and if it runs on the specified date
		trip, exists := schedule.Trips[stopTime.TripID]
		if !exists || !schedule.serviceRunsOn(trip.ServiceID, dateString, weekday) {
			continue
		}

		// If all checks pass, add the arrival to the list
		route := schedule.Routes[trip.RouteID]
		arrivals = append(arrivals, ScheduledArrival{
			Time:        stopTime.Time,
			Line:        route.Name,
			Destination: trip.Destination,
		})
	}

	// Sort the arrivals by time before returning
	sort.Slice(arrivals, func(i, j int) bool {
		return arrivals[i].Time < arrivals[j].Time
	})

	return arrivals, nil
}

func (schedule *Schedule) serviceRunsOn(serviceID, date string, weekday int) bool {
	// Check if the serviceID runs on the given date based on the calendar and exceptions
	calendar, exists := schedule.Calendars[serviceID]
	active := exists && date >= calendar.StartDate && date <= calendar.EndDate && calendar.Days[weekday]

	// Check for exceptions on the given date
	switch schedule.Exceptions[date][serviceID] {
	case 1: // Service is added for this date
		return true
	case 2: // Service is removed for this date
		return false
	default:
		return active
	}
}
