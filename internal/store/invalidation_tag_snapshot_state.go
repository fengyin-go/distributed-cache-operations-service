package store

import "sync"

type InvalidationTagSnapshotState struct {
	mu     sync.RWMutex
	values map[string][]string
}

func NewInvalidationTagSnapshotState() *InvalidationTagSnapshotState {
	return &InvalidationTagSnapshotState{values: make(map[string][]string)}
}

func (s *InvalidationTagSnapshotState) Replace(key string, values []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.values[key] = values
}

func (s *InvalidationTagSnapshotState) Snapshot(key string) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.values[key]
}
