package model

import (
	"github.com/google/uuid"
)

// The ServiceAlert struct represents a service alert that may happen on an STM station.
// It holds information about the alert, assuming that there are predetermined alerts
// for common cases such as maintenance delays, object on track, etc.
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
