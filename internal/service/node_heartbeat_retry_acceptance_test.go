package service

import (
	"testing"

	"cacheservice/internal/store"
)

func TestR028NodeHeartbeatRetry(t *testing.T) {
	permanent := store.NewNodeHeartbeatRetryRetryState(&store.RetryFailure{Temporary: false, Message: "rejected"}, nil)
	permanentErr := NewNodeHeartbeatRetryFlow(permanent).Execute()
	temporary := store.NewNodeHeartbeatRetryRetryState(&store.RetryFailure{Temporary: true, Message: "busy"}, nil)
	temporaryErr := NewNodeHeartbeatRetryFlow(temporary).Execute()
	if permanentErr == nil || permanent.Attempts() != 1 || permanent.Commits() != 0 || temporaryErr != nil || temporary.Attempts() != 2 || temporary.Commits() != 1 {
		t.Fatalf("缓存节点心跳写入 must stop permanent failures and retry temporary failures exactly once: permanent=(%v,%d,%d) temporary=(%v,%d,%d)", permanentErr, permanent.Attempts(), permanent.Commits(), temporaryErr, temporary.Attempts(), temporary.Commits())
	}
}
