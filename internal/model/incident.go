package model

import (
	"time"

	"github.com/google/uuid"
)

type Incident struct {
	ID           uuid.UUID `json:"id"`
	UserID       uuid.UUID `json:"user_id"`
	Station      string    `json:"station"`
	IncidentType string    `json:"incident_type"`
	Message      string    `json:"message"`
	CreatedAt    time.Time `json:"created_at"`
}

func NewIncident(userID uuid.UUID, station, incidentType, message string) *Incident {
	return &Incident{
		ID:           uuid.New(),
		UserID:       userID,
		Station:      station,
		IncidentType: incidentType,
		Message:      message,
		CreatedAt:    time.Now(),
	}
}
