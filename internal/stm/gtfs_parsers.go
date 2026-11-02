package stm

import (
	"archive/zip"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/cfung89/stmate/internal/utils"
)

// parseRoute parses a single row of routes.txt
func parseRoute(schedule *Schedule, metroRoutes map[string]bool) func(map[string]int, []string) error {
	return func(header map[string]int, row []string) error {
		if utils.GetCSVCol(header, row, "route_type") != "1" {
			return nil
		}
		id := utils.GetCSVCol(header, row, "route_id")
		metroRoutes[id] = true
		schedule.Routes[id] = Route{Name: utils.GetCSVCol(header, row, "route_short_name")}
		return nil
	}
}

// parseTrip parses a single row of trips.txt
func parseTrip(schedule *Schedule, metroRoutes map[string]bool) func(map[string]int, []string) error {
	return func(header map[string]int, row []string) error {
		routeID := utils.GetCSVCol(header, row, "route_id")
		if !metroRoutes[routeID] {
			return nil
		}
		id := utils.GetCSVCol(header, row, "trip_id")
		schedule.Trips[id] = Trip{
			RouteID:     routeID,
			ServiceID:   utils.GetCSVCol(header, row, "service_id"),
			Destination: cleanName(utils.GetCSVCol(header, row, "trip_headsign")),
		}
		return nil
	}
}

// parseCalendar parses a single row of calendar.txt
func parseCalendar(schedule *Schedule) func(map[string]int, []string) error {
	return func(header map[string]int, row []string) error {
		serviceID := utils.GetCSVCol(header, row, "service_id")
		days := [7]bool{}
		for i, day := range []string{
			"monday", "tuesday", "wednesday", "thursday",
			"friday", "saturday", "sunday",
		} {
			days[i] = utils.GetCSVCol(header, row, day) == "1"
		}
		schedule.Calendars[serviceID] = calendar{
			Days:      days,
			StartDate: utils.GetCSVCol(header, row, "start_date"),
			EndDate:   utils.GetCSVCol(header, row, "end_date"),
		}
		return nil
	}
}

// parseCalendarDate parses a single row of calendar_dates.txt
func parseCalendarDate(schedule *Schedule) func(map[string]int, []string) error {
	return func(header map[string]int, row []string) error {
		serviceID := utils.GetCSVCol(header, row, "service_id")
		date := utils.GetCSVCol(header, row, "date")

		exception, err := strconv.Atoi(utils.GetCSVCol(header, row, "exception_type"))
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
		tripID := utils.GetCSVCol(header, row, "trip_id")
		if _, exists := schedule.Trips[tripID]; !exists {
			return nil
		}
		schedule.StopTimes = append(schedule.StopTimes, stopTime{
			StopID: utils.GetCSVCol(header, row, "stop_id"),
			TripID: tripID,
			Time:   utils.GetCSVCol(header, row, "arrival_time"),
		})
		return nil
	}
}

// parseStation parses a single row of stops.txt
func parseStop(schedule *Schedule, metroStops map[string]bool) func(map[string]int, []string) error {
	return func(header map[string]int, row []string) error {
		id := utils.GetCSVCol(header, row, "stop_id")
		if !metroStops[id] {
			return nil
		}
		schedule.Stations[id] = Station{
			Name: cleanName(utils.GetCSVCol(header, row, "stop_name")),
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

func cleanName(name string) string {
	name = strings.TrimPrefix(name, "Station ")
	name = strings.TrimSuffix(name, " -Zone B")
	return strings.TrimSpace(name)
}
