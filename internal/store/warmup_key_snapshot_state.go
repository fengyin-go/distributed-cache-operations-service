package store

import "sync"

type WarmupKeySnapshotState struct {
	mu     sync.RWMutex
	values map[string][]string
}

func NewWarmupKeySnapshotState() *WarmupKeySnapshotState {
	return &WarmupKeySnapshotState{values: make(map[string][]string)}
}

func (s *WarmupKeySnapshotState) Replace(key string, values []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.values[key] = values
}

func (s *WarmupKeySnapshotState) Snapshot(key string) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.values[key]
}
