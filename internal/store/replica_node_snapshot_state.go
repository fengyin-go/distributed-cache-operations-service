package store

import "sync"

type ReplicaNodeSnapshotState struct {
	mu     sync.RWMutex
	values map[string][]string
}

func NewReplicaNodeSnapshotState() *ReplicaNodeSnapshotState {
	return &ReplicaNodeSnapshotState{values: make(map[string][]string)}
}

func (s *ReplicaNodeSnapshotState) Replace(key string, values []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.values[key] = values
}

func (s *ReplicaNodeSnapshotState) Snapshot(key string) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.values[key]
}
