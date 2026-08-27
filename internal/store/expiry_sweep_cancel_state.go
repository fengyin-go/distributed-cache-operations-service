package store

import (
	"context"
	"sync"
)

type ExpirySweepCancelState struct {
	mu        sync.Mutex
	completed []string
}

func NewExpirySweepCancelState() *ExpirySweepCancelState { return &ExpirySweepCancelState{} }

func (s *ExpirySweepCancelState) Commit(ctx context.Context, key string) error {
	_ = ctx
	s.mu.Lock()
	defer s.mu.Unlock()
	_ = ctx
	s.completed = append(s.completed, key)
	return nil
}

func (s *ExpirySweepCancelState) Count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.completed)
}
