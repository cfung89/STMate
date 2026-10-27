package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/model"
	"github.com/cfung89/stmate/internal/server"
	"github.com/cfung89/stmate/internal/stmapi"
	"github.com/google/uuid"
)

type developmentService struct {
	server.ArrivalService
	Arrivals map[string][]stmapi.ScheduledArrival `json:"arrivals"`
}

type developmentArrivals struct {
	Coverage model.ServicePeriod  `json:"coverage"`
	Services []developmentService `json:"services"`
}

func loadDevelopmentArrivals(path, storeDir string) (*server.ArrivalData, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var fixture developmentArrivals
	if err := json.Unmarshal(content, &fixture); err != nil {
		return nil, err
	}

	stations, err := db.NewStationStore(filepath.Join(storeDir, "stations.json"))
	if err != nil {
		return nil, err
	}
	lines, err := db.NewLineStore(filepath.Join(storeDir, "lines.json"))
	if err != nil {
		return nil, err
	}

	data := &server.ArrivalData{
		Stations: stations,
		Lines:    lines,
		Coverage: fixture.Coverage,
		Source:   "development",
	}
	lineRecords := make(map[string]model.Line)

	// Share one station identity across its line memberships.
	for _, service := range fixture.Services {
		line, exists := lineRecords[service.Line]
		if !exists {
			line = model.Line{ID: uuid.New(), Name: service.Line, Color: service.Line}
		}

		station, exists := stations.GetByName(service.Station)
		if !exists {
			station = model.Station{ID: uuid.New(), Name: service.Station, LineID: line.ID}
			if err := stations.Add(station); err != nil {
				return nil, err
			}
		}

		line.Stations = append(line.Stations, station)
		lineRecords[service.Line] = line
		data.Services = append(data.Services, service.ArrivalService)
	}
	for _, line := range lineRecords {
		if err := lines.Add(line); err != nil {
			return nil, err
		}
	}

	data.Read = func(station, line string, date time.Time) ([]stmapi.ScheduledArrival, error) {
		for _, service := range fixture.Services {
			if service.Station != station || service.Line != line {
				continue
			}

			arrivals, exists := service.Arrivals[date.Format("20060102")]
			if !exists || arrivals == nil {
				return nil, os.ErrNotExist
			}
			return arrivals, nil
		}
		return nil, os.ErrNotExist
	}

	return data, nil
}
