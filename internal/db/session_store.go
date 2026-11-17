package db

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"

	"github.com/cfung89/stmate/internal/model"
	"github.com/google/uuid"
)

var (
	ErrSessionNotFound = errors.New("session not found")
	ErrSessionExpired  = errors.New("session expired")
)

type SessionStore struct {
	mu       sync.RWMutex
	filePath string
	sessions map[model.Token]model.Session
	ticker   *time.Ticker // purge timer
}

// Create a new SessionStore.
func NewSessionStore(filePath string) (*SessionStore, error) {
	s := &SessionStore{filePath: filePath}
	var err error
	s.sessions, err = readDB[map[model.Token]model.Session](filePath)
	if s.sessions == nil {
		s.sessions = make(map[model.Token]model.Session)
	}
	return s, err
}

// Add a new Session to the SessionStore.
func (s *SessionStore) Add(session model.Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.sessions[session.Token]; exists {
		return errors.New("Session already exists.")
	}
	s.sessions[session.Token] = session
	return s.save()
}

// Retrieve a Session from the SessionStore by its Token.
func (s *SessionStore) GetByToken(token model.Token) (model.Session, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	user, ok := s.sessions[token]
	return user, ok
}

// Validate a Token with the SessionStore. Returns the corresponding User Session.
func (s *SessionStore) Validate(token model.Token) (model.Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	session, exists := s.sessions[token]
	if !exists {
		return model.Session{}, ErrSessionNotFound
	}
	if time.Now().After(session.ExpiresAt) {
		return model.Session{}, ErrSessionExpired
	}
	return session, nil
}

// Remove a Session from the SessionStore by Token.
func (s *SessionStore) RevokeSession(token model.Token) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, token)
	return s.save()
}

// Remove all sessions relating to a specific User (via user ID).
func (s *SessionStore) RevokeUserSessions(userID uuid.UUID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	removed := make(map[model.Token]model.Session)
	for token, session := range s.sessions {
		if session.UserID == userID {
			removed[token] = session
			delete(s.sessions, token)
		}
	}
	if err := s.save(); err != nil {
		for token, session := range removed {
			s.sessions[token] = session
		}
		return err
	}
	return nil
}

// Remove all expired Sessions from the SessionStore.
func (s *SessionStore) PurgeExpired() (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	currentTime := time.Now()
	numPurged := 0
	for token, session := range s.sessions {
		if currentTime.After(session.ExpiresAt) {
			delete(s.sessions, token)
			numPurged++
		}
	}
	return numPurged, s.save()
}

// Start SessionStore janitor. Purges expired Sessions every `purgeInterval` amount of time.
func (s *SessionStore) StartJanitor(ctx context.Context, purgeInterval time.Duration) {
	s.mu.Lock()
	if s.ticker != nil {
		// already started
		s.mu.Unlock()
		return
	}
	ticker := time.NewTicker(purgeInterval)
	s.ticker = ticker
	s.mu.Unlock()

	go func() {
		defer func() {
			ticker.Stop()
			s.mu.Lock()
			s.ticker = nil
			s.mu.Unlock()
		}()

		for {
			select {
			case <-s.ticker.C:
				count, err := s.PurgeExpired()
				if err != nil {
					log.Printf("[janitor] Failed to purge expired sessions: %v.\n", err)
					continue
				}
				if count > 0 {
					log.Printf("[janitor] Purged %d expired sessions.\n", count)
				}
			case <-ctx.Done():
				log.Println("[janitor] Stopped session cleaner.")
				return
			}
		}
	}()
}

func (s *SessionStore) save() error {
	return writeDB(s.filePath, s.sessions)
}
