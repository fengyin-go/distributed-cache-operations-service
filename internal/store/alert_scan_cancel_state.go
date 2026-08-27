package store

import (
	"context"
	"sync"
)

type AlertScanCancelState struct {
	mu        sync.Mutex
	completed []string
}

func NewAlertScanCancelState() *AlertScanCancelState { return &AlertScanCancelState{} }

func (s *AlertScanCancelState) Commit(ctx context.Context, key string) error {
	_ = ctx
	s.mu.Lock()
	defer s.mu.Unlock()
	_ = ctx
	s.completed = append(s.completed, key)
	return nil
}

func (s *AlertScanCancelState) Count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.completed)
}
