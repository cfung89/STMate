package db

import (
	"errors"
	"slices"
	"strings"

	"github.com/cfung89/stmate/internal/model"
	"github.com/google/uuid"
)

var (
	ErrFavoriteExists       = errors.New("This metro route is already in your favorites.")
	ErrFavoriteUserNotFound = errors.New("User does not exist.")
)

// AddFavoriteRoute reuses a user's saved journey or creates one before favoriting it.
func (s *UserStore) AddFavoriteRoute(routes *RouteStore, userID uuid.UUID, origin, destination string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	routes.mu.Lock()
	defer routes.mu.Unlock()

	user, exists := s.users[userID]
	if !exists {
		return ErrFavoriteUserNotFound
	}
	origin, destination = strings.TrimSpace(origin), strings.TrimSpace(destination)
	if origin == "" || destination == "" {
		return errors.New("Both an origin and a destination are required.")
	}
	if strings.EqualFold(origin, destination) {
		return errors.New("Origin and destination cannot be the same.")
	}
	route := *model.NewRoute(userID, origin, destination)
	created := true
	for _, existing := range routes.routes {
		if existing.UserID == userID && strings.EqualFold(existing.Origin, origin) && strings.EqualFold(existing.Destination, destination) {
			route, created = existing, false
			break
		}
	}
	if slices.Contains(user.Favourites, route.ID) {
		return ErrFavoriteExists
	}
	if created {
		routes.routes[route.ID] = route
		if err := routes.save(); err != nil {
			delete(routes.routes, route.ID)
			return err
		}
	}
	previous := user
	user.Favourites = append(slices.Clone(user.Favourites), route.ID)
	s.users[userID] = user
	if err := s.save(); err != nil {
		s.users[userID] = previous
		if created {
			delete(routes.routes, route.ID)
			return errors.Join(err, routes.save())
		}
		return err
	}
	return nil
}
