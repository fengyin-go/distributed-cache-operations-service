package service

import (
	"strings"
	"testing"

	"cacheservice/internal/store"
)

func TestR001ReplicaNodeSnapshot(t *testing.T) {
	flow := NewReplicaNodeSnapshotFlow(store.NewReplicaNodeSnapshotState())
	source := []string{"node-a", "node-b"}
	visible := flow.Publish("blue", source)
	source[0] = "caller-write"
	visible[1] = "response-write"
	got := flow.Snapshot("blue")
	if strings.Join(got, ",") != "node-a,node-b" {
		t.Fatalf("缓存副本节点列表 must stay isolated after caller and response mutation: %v", got)
	}
}
