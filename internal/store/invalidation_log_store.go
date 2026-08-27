package store

import (
	"cacheservice/internal/model"
)

func (s *MemoryStore) CreateInvalidationLog(l *model.InvalidationLog) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.invalidationLogs[l.ID] = l
	return nil
}

func (s *MemoryStore) GetInvalidationLog(id string) (*model.InvalidationLog, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	l, ok := s.invalidationLogs[id]
	if !ok {
		return nil, ErrNotFound
	}
	return l, nil
}

func (s *MemoryStore) ListInvalidationLogs() []*model.InvalidationLog {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.InvalidationLog, 0, len(s.invalidationLogs))
	for _, l := range s.invalidationLogs {
		list = append(list, l)
	}
	return list
}

func (s *MemoryStore) DeleteInvalidationLog(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.invalidationLogs[id]; !ok {
		return ErrNotFound
	}
	delete(s.invalidationLogs, id)
	return nil
}
