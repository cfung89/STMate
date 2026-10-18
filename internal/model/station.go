package model

import (
	"errors"
	"github.com/google/uuid"
)

// The Station struct represents a station on the STM service. It holds information about
// the station's name, line, operational status, train schedule, service alerts, service period,
// accessibility and fare.
type Station struct {
	ID            uuid.UUID      `json:"id"`
	Name          string         `json:"name"`
	LineID        uuid.UUID      `json:"line_id"`
	Operational   bool           `json:"operational"`
	TimetableID   uuid.UUID      `json:"timetable_id"`
	ServiceAlerts []ServiceAlert `json:"service_alerts"`
	ServicePeriod *ServicePeriod `json:"service_period"`
	Accessibility bool           `json:"accessibility"`
	Fare          float64        `json:"fare"`
}

func NewStation(name string, line uuid.UUID, timetableID uuid.UUID,
	servicePeriod *ServicePeriod, accessibility bool, fare float64) (*Station, error) {

	if name == "" {
		return nil, errors.New("Error: newly created station needs a name")
	} else if line == uuid.Nil {
		return nil, errors.New("Error: newly created station needs to be assigned to a line")
	}

	return &Station{
		ID:            uuid.New(),
		Name:          name,
		LineID:        line,
		Operational:   false,
		TimetableID:   timetableID,
		ServicePeriod: servicePeriod,
		Accessibility: accessibility,
		Fare:          fare,
	}, nil
}
