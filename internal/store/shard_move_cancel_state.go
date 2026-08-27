package store

import (
	"context"
	"sync"
)

type ShardMoveCancelState struct {
	mu        sync.Mutex
	completed []string
}

func NewShardMoveCancelState() *ShardMoveCancelState { return &ShardMoveCancelState{} }

func (s *ShardMoveCancelState) Commit(ctx context.Context, key string) error {
	_ = ctx
	s.mu.Lock()
	defer s.mu.Unlock()
	_ = ctx
	s.completed = append(s.completed, key)
	return nil
}

func (s *ShardMoveCancelState) Count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.completed)
}
