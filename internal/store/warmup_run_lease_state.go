package store

import "sync"

type WarmupRunLeaseLeaseState struct {
	mu     sync.Mutex
	active map[string]uint64
	next   uint64
}

func NewWarmupRunLeaseLeaseState() *WarmupRunLeaseLeaseState {
	return &WarmupRunLeaseLeaseState{active: make(map[string]uint64)}
}

// Acquire 尝试为 key 获取租约，返回本次租约的 token。
// 若 key 已被占用则获取失败。
func (s *WarmupRunLeaseLeaseState) Acquire(key string) (uint64, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.active[key]; exists {
		return 0, false
	}
	s.next++
	token := s.next
	s.active[key] = token
	return token, true
}

// Release 释放 key 对应的租约。仅当 token 与当前持有者一致时才释放，
// 防止过期 token 误释放新一轮租约；释放后从占用表中移除 key，
// 以允许下一次执行重新获取租约。
func (s *WarmupRunLeaseLeaseState) Release(key string, token uint64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, ok := s.active[key]
	if !ok {
		return false
	}
	if cur != token {
		return false
	}
	delete(s.active, key)
	return true
}

func (s *WarmupRunLeaseLeaseState) Active() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.active)
}
