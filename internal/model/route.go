package model

import (
	"time"

	"github.com/google/uuid"
)

// Route is user saved journey, diff from an STM transit line
type Route struct {
	ID          uuid.UUID   `json:"id"`
	UserID      uuid.UUID   `json:"user_id"`
	Origin      string      `json:"origin"`
	Destination string      `json:"destination"`
	Steps       []RouteStep `json:"steps"`
	Transfers   int         `json:"transfers"`
	CreatedAt   time.Time   `json:"created_at"`
}

type RouteStep struct {
	Station   string `json:"station"`
	Line      string `json:"line"`
	Direction string `json:"direction"`
}

func NewRoute(userID uuid.UUID, origin, destination string) *Route {
	return &Route{
		ID: uuid.New(), UserID: userID,
		Origin: origin, Destination: destination,
		Steps: []RouteStep{}, CreatedAt: time.Now(),
	}
}
