package service

import "cacheservice/internal/store"

type ReplicaNodeSnapshotFlow struct {
	state *store.ReplicaNodeSnapshotState
}

func NewReplicaNodeSnapshotFlow(state *store.ReplicaNodeSnapshotState) *ReplicaNodeSnapshotFlow {
	return &ReplicaNodeSnapshotFlow{state: state}
}

func (f *ReplicaNodeSnapshotFlow) Publish(key string, values []string) []string {
	f.state.Replace(key, values)
	return f.state.Snapshot(key)
}

func (f *ReplicaNodeSnapshotFlow) Snapshot(key string) []string {
	return f.state.Snapshot(key)
}
