package db

import (
	"errors"
	"sync"

	"github.com/cfung89/stmate/internal/model"
	"github.com/google/uuid"
)

type IncidentStore struct {
	mu        sync.RWMutex
	filePath  string
	incidents map[uuid.UUID]model.Incident
}

func NewIncidentStore(filePath string) (*IncidentStore, error) {
	s := &IncidentStore{filePath: filePath}
	var err error
	s.incidents, err = readDB[map[uuid.UUID]model.Incident](filePath)
	if s.incidents == nil {
		s.incidents = make(map[uuid.UUID]model.Incident)
	}
	return s, err
}

func (s *IncidentStore) GetByID(id uuid.UUID) (model.Incident, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	incident, exists := s.incidents[id]
	return incident, exists
}

func (s *IncidentStore) Add(incident model.Incident) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.incidents[incident.ID]; exists {
		return errors.New("Incident already exists.")
	}
	s.incidents[incident.ID] = incident
	if err := s.save(); err != nil {
		delete(s.incidents, incident.ID)
		return err
	}
	return nil
}

func (s *IncidentStore) save() error {
	return writeDB(s.filePath, s.incidents)
}
