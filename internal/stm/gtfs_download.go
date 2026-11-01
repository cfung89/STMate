package stm

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"time"
)

const gtfsURL = "https://www.stm.info/sites/default/files/gtfs/gtfs_stm.zip"

func GetDataset() (*Schedule, error) {
	client := http.Client{Timeout: 2 * time.Minute}
	resp, err := client.Get(gtfsURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("STM returned HTTP %d", resp.StatusCode)
	}

	// read zip file into bytes in memory
	zipData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read zip body: %w", err)
	}

	// Create zip reader directly from memory bytes
	zipReader, err := zip.NewReader(bytes.NewReader(zipData), int64(len(zipData)))
	if err != nil {
		return nil, fmt.Errorf("failed to parse zip archive: %w", err)
	}

	// Load schedule from zip data
	schedule, err := loadSchedule(zipReader)
	if err != nil {
		return nil, err
	}

	return schedule, nil
}

func loadSchedule(zipReader *zip.Reader) (*Schedule, error) {
	// Initialize the Schedule struct and metro routes map
	schedule := &Schedule{
		Stations:   make(map[string]Station),
		Routes:     make(map[string]Route),
		Trips:      make(map[string]Trip),
		Calendars:  make(map[string]calendar),
		Exceptions: make(map[string]map[string]int),
	}

	metroRoutes := make(map[string]bool)

	// Read the routes.txt file to identify metro routes and populate the Routes map
	err := readCSV(zipReader, "routes.txt", parseRoute(schedule, metroRoutes))
	if err != nil {
		return nil, err
	}

	// Read the trips.txt file to populate the Trips map for metro routes
	err = readCSV(zipReader, "trips.txt", parseTrip(schedule, metroRoutes))
	if err != nil {
		return nil, err
	}

	// Read the calendar.txt file to populate the Calendars map
	err = readCSV(zipReader, "calendar.txt", parseCalendar(schedule))
	if err != nil {
		return nil, err
	}

	// Read the calendar_dates.txt file to populate the Exceptions map
	err = readCSV(zipReader, "calendar_dates.txt", parseCalendarDate(schedule))
	if err != nil {
		return nil, err
	}

	// Read the stop_times.txt file to populate the StopTimes slice
	err = readCSV(zipReader, "stop_times.txt", parseStopTime(schedule))
	if err != nil {
		return nil, err
	}

	// Collect the stop IDs used by metro trips
	metroStops := make(map[string]bool)
	for _, stopTime := range schedule.StopTimes {
		metroStops[stopTime.StopID] = true
	}

	// Read stops.txt and keep only stops used by metro trips
	err = readCSV(zipReader, "stops.txt", parseStop(schedule, metroStops))
	if err != nil {
		return nil, err
	}

	return schedule, nil
}
