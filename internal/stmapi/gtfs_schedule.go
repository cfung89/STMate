
package stmapi

import (
	"archive/zip"
	"encoding/csv"
	"fmt"
	"io"
	"sort"
	"strconv"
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
	Stations   map[string]Station
	Routes     map[string]Route
	Trips      map[string]Trip
	StopTimes  []stopTime
	Calendars  map[string]calendar
	Exceptions map[string]map[string]int
}

func LoadSchedule(zipPath string) (*Schedule, error) {
	// Open the GTFS ZIP file
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, fmt.Errorf("Failed to open GTFS ZIP: %w", err)
	}
	defer zr.Close()

	// Initialize the Schedule struct
	schedule := &Schedule{
		Stations:   make(map[string]Station),
		Routes:     make(map[string]Route),
		Trips:      make(map[string]Trip),
		Calendars:  make(map[string]calendar),
		Exceptions: make(map[string]map[string]int),
	}

	metroRoutes := make(map[string]bool)

   // Read the routes.txt file to identify metro routes and populate the Routes map
	err = readCSV(&zr.Reader, "routes.txt", func(header map[string]int, row []string) error {
		if get(row, header, "route_type") != "1" { // Only consider metro routes (route_type = 1)
			return nil
		}

		id := get(row, header, "route_id") 
		metroRoutes[id] = true
		schedule.Routes[id] = Route{Name: get(row, header, "route_short_name")}
		return nil
	})
	if err != nil {
		return nil, err
	}


	// Read the trips.txt file to populate the Trips map for metro routes
	err = readCSV(&zr.Reader, "trips.txt", func(header map[string]int, row []string) error {
		routeID := get(row, header, "route_id")
		if !metroRoutes[routeID] { 	// Only consider trips for metro routes
			return nil
		}

		id := get(row, header, "trip_id")
		schedule.Trips[id] = Trip{
			RouteID:     routeID,
			ServiceID:   get(row, header, "service_id"),
			Destination: get(row, header, "trip_headsign"),
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	// Read the calendar.txt file to populate the Calendars map
	err = readCSV(&zr.Reader, "calendar.txt", func(header map[string]int, row []string) error {
		serviceID := get(row, header, "service_id")
		days := [7]bool{}

		for i, day := range []string{
			"monday", "tuesday", "wednesday", "thursday",
			"friday", "saturday", "sunday",
		} {
			days[i] = get(row, header, day) == "1" // it will be true if the service runs on that day
		}

		schedule.Calendars[serviceID] = calendar{
			Days:      days,
			StartDate: get(row, header, "start_date"),
			EndDate:   get(row, header, "end_date"),
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	// Read the calendar_dates.txt file to populate the Exceptions map
	err = readCSV(&zr.Reader, "calendar_dates.txt", func(header map[string]int, row []string) error {
		serviceID := get(row, header, "service_id")
		date := get(row, header, "date")

		exception, err := strconv.Atoi(get(row, header, "exception_type"))
		if err != nil {
			return fmt.Errorf("Failed to parse exception for service %s on %s: %w", serviceID, date, err)
		}

		if schedule.Exceptions[date] == nil { // Initialize the map for this date if it doesn't exist
			schedule.Exceptions[date] = make(map[string]int)
		}
		schedule.Exceptions[date][serviceID] = exception // then set the exception for this service on this date
		return nil
	})
	if err != nil {
		return nil, err
	}

	// Read the stop_times.txt file to populate the StopTimes slice
	err = readCSV(&zr.Reader, "stop_times.txt", func(header map[string]int, row []string) error {
		tripID := get(row, header, "trip_id")
		if _, exists := schedule.Trips[tripID]; !exists { // Only consider stop times for trips that are in the Trips map (i.e., metro trips)
			return nil
		}

		schedule.StopTimes = append(schedule.StopTimes, stopTime{
			StopID: get(row, header, "stop_id"),
			TripID: tripID,
			Time:   get(row, header, "arrival_time"),
		})
		return nil
	})
	if err != nil {
		return nil, err
	}

	// Collect the stop IDs used by metro trips
	metroStops := make(map[string]bool)
	for _, stopTime := range schedule.StopTimes {
		metroStops[stopTime.StopID] = true
	}

	// Read stops.txt and keep only stops used by metro trips
	err = readCSV(&zr.Reader, "stops.txt", func(header map[string]int, row []string) error {
		id := get(row, header, "stop_id")

		if !metroStops[id] { // check if ID is among the stops of metro trips (is not a bus stop)
			return nil
		}

		schedule.Stations[id] = Station{
			Name: get(row, header, "stop_name"),
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return schedule, nil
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

func readCSV(zr *zip.Reader, filename string, process func(map[string]int, []string) error) error {
	var file io.ReadCloser

	// Find the specified file in the ZIP archive
	for _, f := range zr.File {
		if f.Name == filename {
			var err error
			file, err = f.Open()
			if err != nil {
				return fmt.Errorf("Failed to open %s: %w", filename, err)
			}
			break
		}
	}

	// Check if found file is null
	if file == nil {
		return fmt.Errorf("%s not found in GTFS ZIP", filename)
	}
	defer file.Close()

	// Read header row
	reader := csv.NewReader(file)
	row, err := reader.Read()
	if err != nil {
		return fmt.Errorf("Failed to read %s header: %w", filename, err)
	}

	// Build header map
	header := make(map[string]int)
	for i, name := range row {
		header[strings.TrimSpace(name)] = i
	}

	// Read each row and process it
	for {
		row, err := reader.Read()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("Failed to read %s: %w", filename, err)
		}
		if err := process(header, row); err != nil {
			return err
		}
	}
}

func get(row []string, header map[string]int, column string) string {
	index, ok := header[column]
	if !ok || index >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[index])
}
