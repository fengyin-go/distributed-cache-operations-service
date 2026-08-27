package service

import (
	"testing"

	"cacheservice/internal/store"
)

func TestR022BackupCaptureLease(t *testing.T) {
	state := store.NewBackupCaptureLeaseLeaseState()
	flow := NewBackupCaptureLeaseFlow(state)
	firstErr := flow.Process("node-a", true)
	secondErr := flow.Process("node-a", false)
	if firstErr == nil || secondErr != nil || state.Active() != 0 {
		t.Fatalf("缓存备份采集租约 must be released after failure so the next run can start: first=%v second=%v active=%d", firstErr, secondErr, state.Active())
	}
}
