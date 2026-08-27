package service

import (
	"context"
	"testing"

	"cacheservice/internal/store"
)

func TestR010AlertScanCancel(t *testing.T) {
	state := store.NewAlertScanCancelState()
	flow := NewAlertScanCancelFlow(state)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := flow.Dispatch(ctx, "job-a")
	if err == nil || state.Count() != 0 {
		t.Fatalf("缓存告警扫描任务 must stop before commit after cancellation: err=%v count=%d", err, state.Count())
	}
}
