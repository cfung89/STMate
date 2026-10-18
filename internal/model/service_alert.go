package model

import (
	"github.com/google/uuid"
)

// The ServiceAlert struct represents a service alert that may happen on an STM station.
// It holds information about the alert, as well as when the alert went into effect.
type ServiceAlert struct {
	ID          uuid.UUID `json:"id"`
	Description string    `json:"description"`
}

func NewServiceAlert(description string) (*ServiceAlert, error) {
	return &ServiceAlert{
		ID:          uuid.New(),
		Description: description,
	}, nil
}
