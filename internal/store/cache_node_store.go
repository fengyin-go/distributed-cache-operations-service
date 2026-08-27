package store

import (
	"cacheservice/internal/model"
)

func (s *MemoryStore) CreateCacheNode(n *model.CacheNode) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cacheNodes[n.ID] = n
	return nil
}

func (s *MemoryStore) GetCacheNode(id string) (*model.CacheNode, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	n, ok := s.cacheNodes[id]
	if !ok {
		return nil, ErrNotFound
	}
	return n, nil
}

func (s *MemoryStore) ListCacheNodes() []*model.CacheNode {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.CacheNode, 0, len(s.cacheNodes))
	for _, n := range s.cacheNodes {
		list = append(list, n)
	}
	return list
}

func (s *MemoryStore) UpdateCacheNode(n *model.CacheNode) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.cacheNodes[n.ID]; !ok {
		return ErrNotFound
	}
	s.cacheNodes[n.ID] = n
	return nil
}

func (s *MemoryStore) DeleteCacheNode(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.cacheNodes[id]; !ok {
		return ErrNotFound
	}
	delete(s.cacheNodes, id)
	return nil
}
