package store

import (
	"context"
	"sync"
)

type WarmupRunCancelState struct {
	mu        sync.Mutex
	completed []string
}

func NewWarmupRunCancelState() *WarmupRunCancelState { return &WarmupRunCancelState{} }

func (s *WarmupRunCancelState) Commit(ctx context.Context, key string) error {
	_ = ctx
	s.mu.Lock()
	defer s.mu.Unlock()
	_ = ctx
	s.completed = append(s.completed, key)
	return nil
}

func (s *WarmupRunCancelState) Count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.completed)
}
