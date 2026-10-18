package db

import (
	"errors"
	"slices"
	"sync"

	"github.com/cfung89/stmate/internal/model"
	"github.com/google/uuid"
)

type TimetableStore struct {
	mu         sync.RWMutex
	filePath   string
	timetables map[uuid.UUID]model.Timetable
}

func NewTimetableStore(filePath string) (*TimetableStore, error) {
	s := &TimetableStore{filePath: filePath}
	var err error
	s.timetables, err = readDB[map[uuid.UUID]model.Timetable](filePath)
	if s.timetables == nil {
		s.timetables = make(map[uuid.UUID]model.Timetable)
	}
	return s, err
}

func (s *TimetableStore) GetByID(id uuid.UUID) (model.Timetable, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	timetable, ok := s.timetables[id]
	if !ok {
		return model.Timetable{}, false
	}
	timetable.Schedule = slices.Clone(timetable.Schedule)
	return timetable, ok
}

func (s *TimetableStore) Add(timetable model.Timetable) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.timetables[timetable.ID]; exists {
		return errors.New("Timetable already exists.")
	}
	s.timetables[timetable.ID] = timetable
	if err := s.save(); err != nil {
		delete(s.timetables, timetable.ID)
		return err
	}
	return nil
}

func (s *TimetableStore) save() error {
	return writeDB(s.filePath, s.timetables)
}
