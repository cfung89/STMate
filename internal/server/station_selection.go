package server

import (
	"errors"
	"log"
	"strings"

	"github.com/cfung89/stmate/internal/db"
	"github.com/cfung89/stmate/internal/model"
)

type stationSelection struct {
	Station        model.Station
	Line           *model.Line
	AvailableLines []model.Line
}

// selectStationLine validates a station and line for an arrival query.
// A nil Line with no error means the user must choose from AvailableLines.
// Line.Stations defines membership, including stations served by multiple lines.
func selectStationLine(stations *db.StationStore, lines *db.LineStore, stationName, lineName string) (stationSelection, error) {
	log.Printf("Arrival Times Request for station %s at line %s", stationName, lineName)
	station, ok := stations.GetByName(strings.TrimSpace(stationName))
	log.Printf("Station lookup: requested=%q found=%t station=%+v",
		stationName, ok, station)
	if !ok || station.Name == "" {
		return stationSelection{}, errors.New("Unknown station")
	}
	available := lines.GetByStationID(station.ID)
	selection := stationSelection{Station: station, AvailableLines: available}
	lineName = strings.TrimSpace(lineName)
	if lineName != "" {
		for _, line := range available {
			if strings.EqualFold(line.Name, lineName) {
				selection.Line = &line
				return selection, nil
			}
		}
		return stationSelection{}, errors.New("Line does not serve this station")
	}
	if len(available) == 0 {
		return stationSelection{}, errors.New("No lines serve this station")
	}
	if len(available) == 1 {
		selection.Line = &available[0]
	}
	return selection, nil
}
