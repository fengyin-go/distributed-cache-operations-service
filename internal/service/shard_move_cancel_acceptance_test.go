package service

import (
	"context"
	"testing"

	"cacheservice/internal/store"
)

func TestR009ShardMoveCancel(t *testing.T) {
	state := store.NewShardMoveCancelState()
	flow := NewShardMoveCancelFlow(state)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := flow.Dispatch(ctx, "job-a")
	if err == nil || state.Count() != 0 {
		t.Fatalf("缓存分片迁移任务 must stop before commit after cancellation: err=%v count=%d", err, state.Count())
	}
}
