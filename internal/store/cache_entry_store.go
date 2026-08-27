package store

import (
	"cacheservice/internal/model"
)

func (s *MemoryStore) CreateCacheEntry(e *model.CacheEntry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.cacheEntries {
		if exist.NamespaceID == e.NamespaceID && exist.Key == e.Key {
			return ErrConflict
		}
	}
	s.cacheEntries[e.ID] = e
	return nil
}

func (s *MemoryStore) GetCacheEntry(id string) (*model.CacheEntry, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.cacheEntries[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}

func (s *MemoryStore) GetCacheEntryByKey(namespaceID, key string) (*model.CacheEntry, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, e := range s.cacheEntries {
		if e.NamespaceID == namespaceID && e.Key == key {
			return e, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListCacheEntries() []*model.CacheEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.CacheEntry, 0, len(s.cacheEntries))
	for _, e := range s.cacheEntries {
		list = append(list, e)
	}
	return list
}

func (s *MemoryStore) ListCacheEntriesByNamespace(namespaceID string) []*model.CacheEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.CacheEntry, 0)
	for _, e := range s.cacheEntries {
		if e.NamespaceID == namespaceID {
			list = append(list, e)
		}
	}
	return list
}

func (s *MemoryStore) UpdateCacheEntry(e *model.CacheEntry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.cacheEntries[e.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.cacheEntries {
		if exist.ID != e.ID && exist.NamespaceID == e.NamespaceID && exist.Key == e.Key {
			return ErrConflict
		}
	}
	s.cacheEntries[e.ID] = e
	return nil
}

func (s *MemoryStore) DeleteCacheEntry(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.cacheEntries[id]; !ok {
		return ErrNotFound
	}
	delete(s.cacheEntries, id)
	return nil
}

func (s *MemoryStore) DeleteCacheEntriesByNamespace(namespaceID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, e := range s.cacheEntries {
		if e.NamespaceID == namespaceID {
			delete(s.cacheEntries, id)
		}
	}
	return nil
}
