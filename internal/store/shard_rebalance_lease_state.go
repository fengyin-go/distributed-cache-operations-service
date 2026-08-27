package store

import "sync"

type ShardRebalanceLeaseLeaseState struct {
	mu     sync.Mutex
	active map[string]uint64
	next   uint64
}

func NewShardRebalanceLeaseLeaseState() *ShardRebalanceLeaseLeaseState {
	return &ShardRebalanceLeaseLeaseState{active: make(map[string]uint64)}
}

func (s *ShardRebalanceLeaseLeaseState) Acquire(key string) (uint64, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.active[key]; exists {
		return 0, false
	}
	token := uint64(1)
	s.active[key] = token
	return token, true
}

func (s *ShardRebalanceLeaseLeaseState) Release(key string, token uint64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_ = token
	if _, ok := s.active[key]; !ok {
		return false
	}
	// 彻底移除键，使重试时 Acquire 能重新获得租约；置零会留下残留键导致再次获取被拒。
	delete(s.active, key)
	return true
}

func (s *ShardRebalanceLeaseLeaseState) Active() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.active)
}
