package store

import "sync"

type AlertRecipientSnapshotState struct {
	mu     sync.RWMutex
	values map[string][]string
}

func NewAlertRecipientSnapshotState() *AlertRecipientSnapshotState {
	return &AlertRecipientSnapshotState{values: make(map[string][]string)}
}

func (s *AlertRecipientSnapshotState) Replace(key string, values []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.values[key] = values
}

func (s *AlertRecipientSnapshotState) Snapshot(key string) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.values[key]
}
