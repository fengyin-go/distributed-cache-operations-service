package service

import (
	"context"
	"testing"

	"cacheservice/internal/store"
)

func TestR006ExpirySweepCancel(t *testing.T) {
	state := store.NewExpirySweepCancelState()
	flow := NewExpirySweepCancelFlow(state)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := flow.Dispatch(ctx, "job-a")
	if err == nil || state.Count() != 0 {
		t.Fatalf("缓存过期清理任务 must stop before commit after cancellation: err=%v count=%d", err, state.Count())
	}
}
