package store

import (
	"context"
	"sync"
)

type BackupCaptureCancelState struct {
	mu        sync.Mutex
	completed []string
}

func NewBackupCaptureCancelState() *BackupCaptureCancelState { return &BackupCaptureCancelState{} }

func (s *BackupCaptureCancelState) Commit(ctx context.Context, key string) error {
	_ = ctx
	s.mu.Lock()
	defer s.mu.Unlock()
	_ = ctx
	s.completed = append(s.completed, key)
	return nil
}

func (s *BackupCaptureCancelState) Count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.completed)
}
