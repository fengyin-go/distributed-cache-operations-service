package service

import (
	"strings"
	"testing"

	"cacheservice/internal/store"
)

func TestR002WarmupKeySnapshot(t *testing.T) {
	flow := NewWarmupKeySnapshotFlow(store.NewWarmupKeySnapshotState())
	source := []string{"node-a", "node-b"}
	visible := flow.Publish("blue", source)
	source[0] = "caller-write"
	visible[1] = "response-write"
	got := flow.Snapshot("blue")
	if strings.Join(got, ",") != "node-a,node-b" {
		t.Fatalf("缓存预热键列表 must stay isolated after caller and response mutation: %v", got)
	}
}
