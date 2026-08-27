package service

import (
	"testing"

	"cacheservice/internal/store"
)

func TestR025ExpiryCleanupLease(t *testing.T) {
	state := store.NewExpiryCleanupLeaseLeaseState()
	flow := NewExpiryCleanupLeaseFlow(state)
	firstErr := flow.Process("node-a", true)
	secondErr := flow.Process("node-a", false)
	if firstErr == nil || secondErr != nil || state.Active() != 0 {
		t.Fatalf("缓存过期清理租约 must be released after failure so the next run can start: first=%v second=%v active=%d", firstErr, secondErr, state.Active())
	}
}
