package auth

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/cfung89/stmate/internal/model"
	"github.com/google/uuid"
)

func generateToken() (model.Token, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return model.Token(fmt.Sprintf("metro_session_%s", hex.EncodeToString(b))), nil
}

func NewSession(userID uuid.UUID, expiry time.Duration) (model.Session, error) {
	token, err := generateToken()
	if err != nil {
		return model.Session{}, err
	}
	currentTime := time.Now()
	return model.Session{
		Token:     token,
		UserID:    userID,
		CreatedAt: currentTime,
		ExpiresAt: currentTime.Add(expiry),
	}, nil
}
