package model

import (
	"github.com/google/uuid"
	"time"
)

// The ServicePeriod struct represents the time range when a station or line is
// operational and providing service.
type ServicePeriod struct {
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
	StationID uuid.UUID `json:"station_id"`
}

// Creates a new service period with the given start time, end time and the ID
// of the station it represents.
func NewServicePeriod(startTime time.Time, endTime time.Time,
	stationID uuid.UUID) (*ServicePeriod, error) {
	return &ServicePeriod{
		StartTime: startTime,
		EndTime:   endTime,
		StationID: stationID,
	}, nil
}
