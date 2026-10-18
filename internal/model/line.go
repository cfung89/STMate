package model

import (
	"errors"
	"github.com/google/uuid"
)

// The Line struct represents an STM metro line, each with its list of stations.
type Line struct {
	ID            uuid.UUID      `json:"id"`
	Color         string         `json:"color"`
	Stations      []Station      `json:"stations"`
	ServiceAlerts []ServiceAlert `json:"service_alerts"`
	Operational   bool           `json:"operational"`
}

func NewLine(color string, stations []Station) (*Line, error) {
	if color == "" {
		return nil, errors.New("Error: newly created line must be assigned a color")
	}

	return &Line{
		ID:          uuid.New(),
		Color:       color,
		Stations:    stations,
		Operational: false,
	}, nil
}
