package store

import (
	"cacheservice/internal/model"
)

func (s *MemoryStore) CreateNodeShard(sh *model.NodeShard) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.nodeShards {
		if exist.NodeID == sh.NodeID && exist.NamespaceID == sh.NamespaceID {
			if sh.SlotStart <= exist.SlotEnd && sh.SlotEnd >= exist.SlotStart {
				return ErrConflict
			}
		}
	}
	s.nodeShards[sh.ID] = sh
	return nil
}

func (s *MemoryStore) GetNodeShard(id string) (*model.NodeShard, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sh, ok := s.nodeShards[id]
	if !ok {
		return nil, ErrNotFound
	}
	return sh, nil
}

func (s *MemoryStore) ListNodeShards() []*model.NodeShard {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.NodeShard, 0, len(s.nodeShards))
	for _, sh := range s.nodeShards {
		list = append(list, sh)
	}
	return list
}

func (s *MemoryStore) UpdateNodeShard(sh *model.NodeShard) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.nodeShards[sh.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.nodeShards {
		if exist.ID != sh.ID && exist.NodeID == sh.NodeID && exist.NamespaceID == sh.NamespaceID {
			if sh.SlotStart <= exist.SlotEnd && sh.SlotEnd >= exist.SlotStart {
				return ErrConflict
			}
		}
	}
	s.nodeShards[sh.ID] = sh
	return nil
}

func (s *MemoryStore) DeleteNodeShard(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.nodeShards[id]; !ok {
		return ErrNotFound
	}
	delete(s.nodeShards, id)
	return nil
}
