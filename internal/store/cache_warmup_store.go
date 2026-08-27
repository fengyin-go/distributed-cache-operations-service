package store

import (
	"cacheservice/internal/model"
)

func (s *MemoryStore) CreateCacheWarmup(w *model.CacheWarmup) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cacheWarmups[w.ID] = w
	return nil
}

func (s *MemoryStore) GetCacheWarmup(id string) (*model.CacheWarmup, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	w, ok := s.cacheWarmups[id]
	if !ok {
		return nil, ErrNotFound
	}
	return w, nil
}

func (s *MemoryStore) ListCacheWarmups() []*model.CacheWarmup {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.CacheWarmup, 0, len(s.cacheWarmups))
	for _, w := range s.cacheWarmups {
		list = append(list, w)
	}
	return list
}

func (s *MemoryStore) UpdateCacheWarmup(w *model.CacheWarmup) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.cacheWarmups[w.ID]; !ok {
		return ErrNotFound
	}
	s.cacheWarmups[w.ID] = w
	return nil
}

func (s *MemoryStore) DeleteCacheWarmup(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.cacheWarmups[id]; !ok {
		return ErrNotFound
	}
	delete(s.cacheWarmups, id)
	return nil
}
