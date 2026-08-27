package service

import (
	"testing"

	"cacheservice/internal/store"
)

func TestR023WarmupRunLease(t *testing.T) {
	state := store.NewWarmupRunLeaseLeaseState()
	flow := NewWarmupRunLeaseFlow(state)
	firstErr := flow.Process("node-a", true)
	secondErr := flow.Process("node-a", false)
	if firstErr == nil || secondErr != nil || state.Active() != 0 {
		t.Fatalf("缓存预热执行租约 must be released after failure so the next run can start: first=%v second=%v active=%d", firstErr, secondErr, state.Active())
	}
}
