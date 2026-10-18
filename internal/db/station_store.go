package db

import (
	"errors"
	"slices"
	"strings"
	"sync"

	"github.com/cfung89/stmate/internal/model"
	"github.com/google/uuid"
)

var ErrStationExists = errors.New("A station with this name already exists")

type StationStore struct {
	mu       sync.RWMutex
	filePath string
	stations map[uuid.UUID]model.Station
}

func NewStationStore(filePath string) (*StationStore, error) {
	s := &StationStore{filePath: filePath}
	var err error
	s.stations, err = readDB[map[uuid.UUID]model.Station](filePath)
	if s.stations == nil {
		s.stations = make(map[uuid.UUID]model.Station)
	}
	return s, err
}

func (s *StationStore) GetByID(id uuid.UUID) (model.Station, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	station, ok := s.stations[id]
	if !ok {
		return model.Station{}, false
	}
	station.ServiceAlerts = slices.Clone(station.ServiceAlerts)
	return station, ok
}

func (s *StationStore) GetByName(name string) (model.Station, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, u := range s.stations {
		if strings.EqualFold(u.Name, name) {
			u.ServiceAlerts = slices.Clone(u.ServiceAlerts)
			return u, true
		}
	}
	return model.Station{}, false
}

func (s *StationStore) Add(station model.Station) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.stations[station.ID]; exists {
		return errors.New("Station already exists.")
	}
	for _, existing := range s.stations {
		if strings.EqualFold(existing.Name, station.Name) && station.Name != "" {
			return ErrStationExists
		}
	}
	s.stations[station.ID] = station
	if err := s.save(); err != nil {
		delete(s.stations, station.ID)
		return err
	}
	return nil
}

func (s *StationStore) save() error {
	return writeDB(s.filePath, s.stations)
}
