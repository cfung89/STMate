package stm

import (
	"archive/zip"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// parseRoute parses a single row of routes.txt
func parseRoute(schedule *Schedule, metroRoutes map[string]bool) func(map[string]int, []string) error {
	return func(header map[string]int, row []string) error {
		if get(row, header, "route_type") != "1" {
			return nil
		}
		id := get(row, header, "route_id")
		metroRoutes[id] = true
		schedule.Routes[id] = Route{Name: get(row, header, "route_short_name")}
		return nil
	}
}

// parseTrip parses a single row of trips.txt
func parseTrip(schedule *Schedule, metroRoutes map[string]bool) func(map[string]int, []string) error {
	return func(header map[string]int, row []string) error {
		routeID := get(row, header, "route_id")
		if !metroRoutes[routeID] {
			return nil
		}
		id := get(row, header, "trip_id")
		schedule.Trips[id] = Trip{
			RouteID:     routeID,
			ServiceID:   get(row, header, "service_id"),
			Destination: get(row, header, "trip_headsign"),
		}
		return nil
	}
}

// parseCalendar parses a single row of calendar.txt
func parseCalendar(schedule *Schedule) func(map[string]int, []string) error {
	return func(header map[string]int, row []string) error {
		serviceID := get(row, header, "service_id")
		days := [7]bool{}
		for i, day := range []string{
			"monday", "tuesday", "wednesday", "thursday",
			"friday", "saturday", "sunday",
		} {
			days[i] = get(row, header, day) == "1"
		}
		schedule.Calendars[serviceID] = calendar{
			Days:      days,
			StartDate: get(row, header, "start_date"),
			EndDate:   get(row, header, "end_date"),
		}
		return nil
	}
}

// parseCalendarDate parses a single row of calendar_dates.txt
func parseCalendarDate(schedule *Schedule) func(map[string]int, []string) error {
	return func(header map[string]int, row []string) error {
		serviceID := get(row, header, "service_id")
		date := get(row, header, "date")

		exception, err := strconv.Atoi(get(row, header, "exception_type"))
		if err != nil {
			return err
		}

		if schedule.Exceptions[date] == nil {
			schedule.Exceptions[date] = make(map[string]int)
		}
		schedule.Exceptions[date][serviceID] = exception
		return nil
	}
}

// parseStopTime parses a single row of stop_times.txt
func parseStopTime(schedule *Schedule) func(map[string]int, []string) error {
	return func(header map[string]int, row []string) error {
		tripID := get(row, header, "trip_id")
		if _, exists := schedule.Trips[tripID]; !exists {
			return nil
		}
		schedule.StopTimes = append(schedule.StopTimes, stopTime{
			StopID: get(row, header, "stop_id"),
			TripID: tripID,
			Time:   get(row, header, "arrival_time"),
		})
		return nil
	}
}

// parseStation parses a single row of stops.txt
func parseStop(schedule *Schedule, metroStops map[string]bool) func(map[string]int, []string) error {
	return func(header map[string]int, row []string) error {
		id := get(row, header, "stop_id")
		if !metroStops[id] {
			return nil
		}
		schedule.Stations[id] = Station{
			Name: get(row, header, "stop_name"),
		}
		return nil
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
