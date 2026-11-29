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
	ErrFavoriteNotFound     = errors.New("This metro route is not in your favorites.")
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

// RemoveFavoriteRoute removes a route from the user's favorites and returns the
// removed route.
//
// Only the favorite is removed. The underlying route stays in the route store,
// because it is also one of the user's saved transit routes (see ID029) and may
// be favorited again later.
func (s *UserStore) RemoveFavoriteRoute(routes *RouteStore, userID uuid.UUID, origin, destination string) (model.Route, error) {
	// Same lock order as AddFavoriteRoute (users, then routes) to avoid deadlock.
	s.mu.Lock()
	defer s.mu.Unlock()
	routes.mu.Lock()
	defer routes.mu.Unlock()

	user, exists := s.users[userID]
	if !exists {
		return model.Route{}, ErrFavoriteUserNotFound
	}
	origin, destination = strings.TrimSpace(origin), strings.TrimSpace(destination)
	if origin == "" || destination == "" {
		return model.Route{}, errors.New("Both an origin and a destination are required.")
	}

	index := -1
	var removed model.Route
	for i, favoriteID := range user.Favourites {
		route, ok := routes.routes[favoriteID]
		if !ok || route.UserID != userID {
			continue
		}
		if strings.EqualFold(route.Origin, origin) && strings.EqualFold(route.Destination, destination) {
			index, removed = i, route
			break
		}
	}
	if index == -1 {
		return model.Route{}, ErrFavoriteNotFound
	}

	previous := user
	user.Favourites = slices.Delete(slices.Clone(user.Favourites), index, index+1)
	s.users[userID] = user
	if err := s.save(); err != nil {
		s.users[userID] = previous // roll back so memory matches disk
		return model.Route{}, err
	}
	return removed, nil
}
