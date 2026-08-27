package store

import (
	"cacheservice/internal/model"
)

func (s *MemoryStore) CreateCacheBackup(b *model.CacheBackup) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cacheBackups[b.ID] = b
	return nil
}

func (s *MemoryStore) GetCacheBackup(id string) (*model.CacheBackup, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, ok := s.cacheBackups[id]
	if !ok {
		return nil, ErrNotFound
	}
	return b, nil
}

func (s *MemoryStore) ListCacheBackups() []*model.CacheBackup {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.CacheBackup, 0, len(s.cacheBackups))
	for _, b := range s.cacheBackups {
		list = append(list, b)
	}
	return list
}

func (s *MemoryStore) UpdateCacheBackup(b *model.CacheBackup) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.cacheBackups[b.ID]; !ok {
		return ErrNotFound
	}
	s.cacheBackups[b.ID] = b
	return nil
}

func (s *MemoryStore) DeleteCacheBackup(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.cacheBackups[id]; !ok {
		return ErrNotFound
	}
	delete(s.cacheBackups, id)
	return nil
}
