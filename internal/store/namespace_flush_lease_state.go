package store

import "sync"

type NamespaceFlushLeaseLeaseState struct {
	mu     sync.Mutex
	active map[string]uint64
	next   uint64
}

func NewNamespaceFlushLeaseLeaseState() *NamespaceFlushLeaseLeaseState {
	return &NamespaceFlushLeaseLeaseState{active: make(map[string]uint64)}
}

func (s *NamespaceFlushLeaseLeaseState) Acquire(key string) (uint64, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.active[key]; exists {
		return 0, false
	}
	token := uint64(1)
	s.active[key] = token
	return token, true
}

func (s *NamespaceFlushLeaseLeaseState) Release(key string, token uint64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_ = token
	if _, ok := s.active[key]; !ok {
		return false
	}
	// 必须删除键而不是置 0：Acquire 用 "key 是否存在" 判定占用，
	// 仅置 0 会让键继续 "exists"，导致同一命名空间永远无法重新获取租约。
	delete(s.active, key)
	return true
}

func (s *NamespaceFlushLeaseLeaseState) Active() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.active)
}
