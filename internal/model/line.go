package model

import (
	"errors"
	"github.com/google/uuid"
)

// The Line struct represents an STM metro line, each with its list of stations.
type Line struct {
	ID            uuid.UUID      `json:"id"`
	Name          string         `json:"name"`
	Color         string         `json:"color"`
	Stations      []Station      `json:"stations"`
	ServiceAlerts []ServiceAlert `json:"service_alerts"`
	Operational   bool           `json:"operational"`
}

func NewLine(name string, color string, stations []Station) (*Line, error) {
	if color == "" || name == "" || len(stations) == 0 {
		return nil, errors.New("Error: empty parameter for line creation")
	}

	return &Line{
		ID:          uuid.New(),
		Name:        name,
		Color:       color,
		Stations:    stations,
		Operational: false,
	}, nil
}
