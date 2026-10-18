package db

import (
	"errors"
	"github.com/cfung89/stmate/internal/model"
	"github.com/google/uuid"
	"sync"
)

type ServiceAlertStore struct {
	mu         sync.RWMutex
	filePath   string
	timetables map[uuid.UUID]model.ServiceAlert
}

func NewServiceAlertStore(filePath string) (*ServiceAlertStore, error) {
	s := &ServiceAlertStore{filePath: filePath}
	var err error
	s.timetables, err = readDB[map[uuid.UUID]model.ServiceAlert](filePath)
	if s.timetables == nil {
		s.timetables = make(map[uuid.UUID]model.ServiceAlert)
	}
	return s, err
}

func (s *ServiceAlertStore) GetByID(id uuid.UUID) (model.ServiceAlert, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	serviceAlert, ok := s.timetables[id]
	return serviceAlert, ok
}

func (s *ServiceAlertStore) Add(serviceAlert model.ServiceAlert) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.timetables[serviceAlert.ID]; exists {
		return errors.New("ServiceAlert already exists.")
	}
	s.timetables[serviceAlert.ID] = serviceAlert
	if err := s.save(); err != nil {
		delete(s.timetables, serviceAlert.ID)
		return err
	}
	return nil
}

func (s *ServiceAlertStore) save() error {
	return writeDB(s.filePath, s.timetables)
}
