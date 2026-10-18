package db

import (
	"errors"
	"github.com/cfung89/stmate/internal/model"
	"github.com/google/uuid"
	"strings"
	"sync"
)

var ErrLineExists = errors.New("A line with this name already exists")

type LineStore struct {
	mu       sync.RWMutex
	filePath string
	lines    map[uuid.UUID]model.Line
}

func NewLineStore(filePath string) (*LineStore, error) {
	s := &LineStore{filePath: filePath}
	var err error
	s.lines, err = readDB[map[uuid.UUID]model.Line](filePath)
	if s.lines == nil {
		s.lines = make(map[uuid.UUID]model.Line)
	}
	return s, err
}

func (s *LineStore) GetByID(id uuid.UUID) (model.Line, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	line, ok := s.lines[id]
	return line, ok
}

func (s *LineStore) GetByName(name string) (model.Line, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, u := range s.lines {
		if strings.EqualFold(u.Name, name) {
			return u, true
		}
	}
	return model.Line{}, false
}

func (s *LineStore) Add(line model.Line) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.lines[line.ID]; exists {
		return errors.New("Line already exists.")
	}
	for _, existing := range s.lines {
		if strings.EqualFold(existing.Name, line.Name) && line.Name != "" {
			return ErrLineExists
		}
	}
	s.lines[line.ID] = line
	if err := s.save(); err != nil {
		delete(s.lines, line.ID)
		return err
	}
	return nil
}

func (s *LineStore) save() error {
	return writeDB(s.filePath, s.lines)
}
