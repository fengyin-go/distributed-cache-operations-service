package store

import (
	"cacheservice/internal/model"
)

func (s *MemoryStore) CreateHitStat(h *model.HitStat) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hitStats[h.ID] = h
	return nil
}

func (s *MemoryStore) GetHitStat(id string) (*model.HitStat, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	h, ok := s.hitStats[id]
	if !ok {
		return nil, ErrNotFound
	}
	return h, nil
}

func (s *MemoryStore) ListHitStats() []*model.HitStat {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.HitStat, 0, len(s.hitStats))
	for _, h := range s.hitStats {
		list = append(list, h)
	}
	return list
}

func (s *MemoryStore) UpdateHitStat(h *model.HitStat) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.hitStats[h.ID]; !ok {
		return ErrNotFound
	}
	s.hitStats[h.ID] = h
	return nil
}

func (s *MemoryStore) DeleteHitStat(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.hitStats[id]; !ok {
		return ErrNotFound
	}
	delete(s.hitStats, id)
	return nil
}
