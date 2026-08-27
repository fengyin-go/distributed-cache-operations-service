package service

import (
	"context"
	"testing"

	"cacheservice/internal/store"
)

func TestR008BackupCaptureCancel(t *testing.T) {
	state := store.NewBackupCaptureCancelState()
	flow := NewBackupCaptureCancelFlow(state)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := flow.Dispatch(ctx, "job-a")
	if err == nil || state.Count() != 0 {
		t.Fatalf("缓存备份采集任务 must stop before commit after cancellation: err=%v count=%d", err, state.Count())
	}
}
