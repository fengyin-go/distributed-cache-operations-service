package store

import (
	"cacheservice/internal/model"
)

func (s *MemoryStore) CreateEvictionPolicy(e *model.EvictionPolicy) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.evictionPolicies {
		if exist.NamespaceID == e.NamespaceID {
			return ErrConflict
		}
	}
	s.evictionPolicies[e.ID] = e
	return nil
}

func (s *MemoryStore) GetEvictionPolicy(id string) (*model.EvictionPolicy, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.evictionPolicies[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}

func (s *MemoryStore) GetEvictionPolicyByNamespaceID(namespaceID string) (*model.EvictionPolicy, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, e := range s.evictionPolicies {
		if e.NamespaceID == namespaceID {
			return e, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListEvictionPolicies() []*model.EvictionPolicy {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.EvictionPolicy, 0, len(s.evictionPolicies))
	for _, e := range s.evictionPolicies {
		list = append(list, e)
	}
	return list
}

func (s *MemoryStore) UpdateEvictionPolicy(e *model.EvictionPolicy) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.evictionPolicies[e.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.evictionPolicies {
		if exist.ID != e.ID && exist.NamespaceID == e.NamespaceID {
			return ErrConflict
		}
	}
	s.evictionPolicies[e.ID] = e
	return nil
}

func (s *MemoryStore) DeleteEvictionPolicy(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.evictionPolicies[id]; !ok {
		return ErrNotFound
	}
	delete(s.evictionPolicies, id)
	return nil
}
