package store

import (
	"cacheservice/internal/model"
)

func (s *MemoryStore) CreateCacheAlert(a *model.CacheAlert) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cacheAlerts[a.ID] = a
	return nil
}

func (s *MemoryStore) GetCacheAlert(id string) (*model.CacheAlert, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.cacheAlerts[id]
	if !ok {
		return nil, ErrNotFound
	}
	return a, nil
}

func (s *MemoryStore) ListCacheAlerts() []*model.CacheAlert {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.CacheAlert, 0, len(s.cacheAlerts))
	for _, a := range s.cacheAlerts {
		list = append(list, a)
	}
	return list
}

func (s *MemoryStore) UpdateCacheAlert(a *model.CacheAlert) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.cacheAlerts[a.ID]; !ok {
		return ErrNotFound
	}
	s.cacheAlerts[a.ID] = a
	return nil
}

func (s *MemoryStore) DeleteCacheAlert(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.cacheAlerts[id]; !ok {
		return ErrNotFound
	}
	delete(s.cacheAlerts, id)
	return nil
}
