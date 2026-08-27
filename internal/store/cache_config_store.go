package store

import (
	"cacheservice/internal/model"
)

func (s *MemoryStore) CreateCacheConfig(c *model.CacheConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.cacheConfigs {
		if exist.Scope == c.Scope && exist.NamespaceID == c.NamespaceID && exist.Key == c.Key {
			return ErrConflict
		}
	}
	s.cacheConfigs[c.ID] = c
	return nil
}

func (s *MemoryStore) GetCacheConfig(id string) (*model.CacheConfig, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.cacheConfigs[id]
	if !ok {
		return nil, ErrNotFound
	}
	return c, nil
}

func (s *MemoryStore) GetCacheConfigByKey(scope, namespaceID, key string) (*model.CacheConfig, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, c := range s.cacheConfigs {
		if c.Scope == scope && c.NamespaceID == namespaceID && c.Key == key {
			return c, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListCacheConfigs() []*model.CacheConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.CacheConfig, 0, len(s.cacheConfigs))
	for _, c := range s.cacheConfigs {
		list = append(list, c)
	}
	return list
}

func (s *MemoryStore) UpdateCacheConfig(c *model.CacheConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.cacheConfigs[c.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.cacheConfigs {
		if exist.ID != c.ID && exist.Scope == c.Scope && exist.NamespaceID == c.NamespaceID && exist.Key == c.Key {
			return ErrConflict
		}
	}
	s.cacheConfigs[c.ID] = c
	return nil
}

func (s *MemoryStore) DeleteCacheConfig(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.cacheConfigs[id]; !ok {
		return ErrNotFound
	}
	delete(s.cacheConfigs, id)
	return nil
}
