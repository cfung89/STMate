package db

import (
	"errors"
	"slices"
	"strings"
	"sync"

	"github.com/cfung89/stmate/internal/model"
	"github.com/google/uuid"
)

type RouteStore struct {
	mu       sync.RWMutex
	filePath string
	routes   map[uuid.UUID]model.Route
}

func NewRouteStore(filePath string) (*RouteStore, error) {
	s := &RouteStore{filePath: filePath}
	var err error
	s.routes, err = readDB[map[uuid.UUID]model.Route](filePath)
	if s.routes == nil {
		s.routes = make(map[uuid.UUID]model.Route)
	}
	return s, err
}

func (s *RouteStore) GetByID(id uuid.UUID) (model.Route, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	route, exists := s.routes[id]
	route.Steps = slices.Clone(route.Steps)
	return route, exists
}

func (s *RouteStore) GetByUserID(userID uuid.UUID) []model.Route {
	s.mu.RLock()
	defer s.mu.RUnlock()
	routes := []model.Route{}
	for _, route := range s.routes {
		if route.UserID == userID {
			route.Steps = slices.Clone(route.Steps)
			routes = append(routes, route)
		}
	}
	slices.SortFunc(routes, func(a, b model.Route) int {
		if order := a.CreatedAt.Compare(b.CreatedAt); order != 0 {
			return order
		}
		return strings.Compare(a.ID.String(), b.ID.String())
	})
	return routes
}

func (s *RouteStore) Add(route model.Route) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if route.ID == uuid.Nil || route.UserID == uuid.Nil {
		return errors.New("Route and user IDs are required.")
	}
	route.Origin = strings.TrimSpace(route.Origin)
	route.Destination = strings.TrimSpace(route.Destination)
	if route.Origin == "" || route.Destination == "" {
		return errors.New("Both an origin and a destination are required.")
	}
	if strings.EqualFold(route.Origin, route.Destination) {
		return errors.New("Origin and destination cannot be the same.")
	}
	if _, exists := s.routes[route.ID]; exists {
		return errors.New("Route already exists.")
	}
	for _, existing := range s.routes {
		if existing.UserID == route.UserID && strings.EqualFold(existing.Origin, route.Origin) && strings.EqualFold(existing.Destination, route.Destination) {
			return errors.New("This transit route is already in your saved routes.")
		}
	}
	route.Steps = slices.Clone(route.Steps)
	s.routes[route.ID] = route
	if err := s.save(); err != nil {
		delete(s.routes, route.ID)
		return err
	}
	return nil
}

func (s *RouteStore) save() error {
	return writeDB(s.filePath, s.routes)
}
