package model

import (
	"time"

	"github.com/google/uuid"
)

type Token string

type Session struct {
	Token     Token     `json:"token"`
	UserID    uuid.UUID `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}
