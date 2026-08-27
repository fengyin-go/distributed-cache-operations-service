package store

import "sync"

type ExpiryCleanupLeaseLeaseState struct {
	mu     sync.Mutex
	active map[string]uint64
	next   uint64
}

func NewExpiryCleanupLeaseLeaseState() *ExpiryCleanupLeaseLeaseState {
	return &ExpiryCleanupLeaseLeaseState{active: make(map[string]uint64)}
}

func (s *ExpiryCleanupLeaseLeaseState) Acquire(key string) (uint64, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.active[key]; exists {
		return 0, false
	}
	s.next++
	s.active[key] = s.next
	return s.next, true
}

func (s *ExpiryCleanupLeaseLeaseState) Release(key string, token uint64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	// 只有持有当前 token 的调用者才能释放，避免迟到的 Release 覆盖新的租约。
	current, ok := s.active[key]
	if !ok || current != token {
		return false
	}
	delete(s.active, key)
	return true
}

func (s *ExpiryCleanupLeaseLeaseState) Active() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.active)
}
