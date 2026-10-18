package db

import (
	"errors"
	"slices"
	"strings"
	"sync"

	"github.com/google/uuid"

	"github.com/cfung89/stmate/internal/model"
)

var ErrEmailExists = errors.New("User with this email already exists. Please change your email.")

type UserStore struct {
	mu       sync.RWMutex
	filePath string
	users    map[uuid.UUID]model.User
}

func NewUserStore(filePath string) (*UserStore, error) {
	s := &UserStore{filePath: filePath}
	var err error
	s.users, err = readDB[map[uuid.UUID]model.User](filePath)
	if s.users == nil {
		s.users = make(map[uuid.UUID]model.User)
	}
	return s, err
}

func (s *UserStore) GetByID(id uuid.UUID) (model.User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	user, ok := s.users[id]
	if !ok {
		return model.User{}, false
	}
	user.Favourites = slices.Clone(user.Favourites)
	return user, ok
}

func (s *UserStore) GetByEmail(email string) (model.User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, u := range s.users {
		if strings.EqualFold(u.Email, email) {
			u.Favourites = slices.Clone(u.Favourites)
			return u, true
		}
	}
	return model.User{}, false
}

func (s *UserStore) Add(user model.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.users[user.ID]; exists {
		return errors.New("User already exists.")
	}
	for _, existing := range s.users {
		if strings.EqualFold(existing.Email, user.Email) && user.Email != "" {
			return ErrEmailExists
		}
	}
	s.users[user.ID] = user
	if err := s.save(); err != nil {
		delete(s.users, user.ID)
		return err
	}
	return nil
}

func (s *UserStore) save() error {
	return writeDB(s.filePath, s.users)
}
