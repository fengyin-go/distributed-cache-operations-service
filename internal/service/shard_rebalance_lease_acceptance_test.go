package service

import (
	"testing"

	"cacheservice/internal/store"
)

func TestR024ShardRebalanceLease(t *testing.T) {
	state := store.NewShardRebalanceLeaseLeaseState()
	flow := NewShardRebalanceLeaseFlow(state)
	firstErr := flow.Process("node-a", true)
	secondErr := flow.Process("node-a", false)
	if firstErr == nil || secondErr != nil || state.Active() != 0 {
		t.Fatalf("缓存分片均衡租约 must be released after failure so the next run can start: first=%v second=%v active=%d", firstErr, secondErr, state.Active())
	}
}
