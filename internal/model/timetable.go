package model

import (
	"github.com/google/uuid"
	"time"
)

// The Timetable struct represents the scheduled time for the arrival of trains.
type Timetable struct {
	ID       uuid.UUID   `json:"id"`
	Schedule []time.Time `json:"schedule"`
}

func NewTimetable(schedule []time.Time) (*Timetable, error) {
	return &Timetable{
		Schedule: schedule,
	}, nil
}
