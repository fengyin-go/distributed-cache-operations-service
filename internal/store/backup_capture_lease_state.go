package store

import "sync"

type BackupCaptureLeaseLeaseState struct {
	mu     sync.Mutex
	active map[string]uint64
	next   uint64
}

func NewBackupCaptureLeaseLeaseState() *BackupCaptureLeaseLeaseState {
	return &BackupCaptureLeaseLeaseState{active: make(map[string]uint64)}
}

func (s *BackupCaptureLeaseLeaseState) Acquire(key string) (uint64, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.active[key]; exists {
		return 0, false
	}
	s.next++
	s.active[key] = s.next
	return s.next, true
}

func (s *BackupCaptureLeaseLeaseState) Release(key string, token uint64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, ok := s.active[key]
	if !ok || cur != token {
		// key 不存在或 token 不匹配（已被新租约替换），不做任何改动。
		return false
	}
	delete(s.active, key)
	return true
}

func (s *BackupCaptureLeaseLeaseState) Active() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.active)
}
