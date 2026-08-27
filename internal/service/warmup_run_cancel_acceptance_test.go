package service

import (
	"context"
	"testing"

	"cacheservice/internal/store"
)

func TestR007WarmupRunCancel(t *testing.T) {
	state := store.NewWarmupRunCancelState()
	flow := NewWarmupRunCancelFlow(state)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := flow.Dispatch(ctx, "job-a")
	if err == nil || state.Count() != 0 {
		t.Fatalf("缓存预热执行任务 must stop before commit after cancellation: err=%v count=%d", err, state.Count())
	}
}
