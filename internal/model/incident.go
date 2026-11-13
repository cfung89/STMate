package model

import (
	"time"

	"github.com/google/uuid"
)

type IncidentType int

const (
	IncidentPassengerBehavior IncidentType = iota
	IncidentPassengerConsumption
	IncidentPassengerSolicitationLoitering
	IncidentPassengerOther
	IncidentInfrastructureEquipment
	IncidentOther
)

var incidentName = map[IncidentType]string{
	IncidentPassengerBehavior:              "Passenger behavior (aggression / harassment)",
	IncidentPassengerConsumption:           "Consumption (drugs, alcohol, cigarettes)",
	IncidentPassengerSolicitationLoitering: "Solicitation or loitering",
	IncidentPassengerOther:                 "Other passenger issues (vandalism, person in distress)",
	IncidentInfrastructureEquipment:        "Infrastructure or equipment hazard",
	IncidentOther:                          "Other (please specify)",
}

type Incident struct {
	ID           uuid.UUID    `json:"id"`
	UserID       uuid.UUID    `json:"user_id"`
	Station      string       `json:"station"`
	IncidentType IncidentType `json:"incident_type"`
	Message      string       `json:"message"`
	CreatedAt    time.Time    `json:"created_at"`
}

func NewIncident(userID uuid.UUID, station string, incidentType IncidentType, message string) *Incident {
	return &Incident{
		ID:           uuid.New(),
		UserID:       userID,
		Station:      station,
		IncidentType: incidentType,
		Message:      message,
		CreatedAt:    time.Now(),
	}
}

func (it IncidentType) String() string {
	return incidentName[it]
}
