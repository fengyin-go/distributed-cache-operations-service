package store

import "sync"

type BackupSegmentSnapshotState struct {
	mu     sync.RWMutex
	values map[string][]string
}

func NewBackupSegmentSnapshotState() *BackupSegmentSnapshotState {
	return &BackupSegmentSnapshotState{values: make(map[string][]string)}
}

func (s *BackupSegmentSnapshotState) Replace(key string, values []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.values[key] = values
}

func (s *BackupSegmentSnapshotState) Snapshot(key string) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.values[key]
}
