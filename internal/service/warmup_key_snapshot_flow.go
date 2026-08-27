package service

import "cacheservice/internal/store"

type WarmupKeySnapshotFlow struct {
	state *store.WarmupKeySnapshotState
}

func NewWarmupKeySnapshotFlow(state *store.WarmupKeySnapshotState) *WarmupKeySnapshotFlow {
	return &WarmupKeySnapshotFlow{state: state}
}

func (f *WarmupKeySnapshotFlow) Publish(key string, values []string) []string {
	f.state.Replace(key, values)
	return f.state.Snapshot(key)
}

func (f *WarmupKeySnapshotFlow) Snapshot(key string) []string {
	return f.state.Snapshot(key)
}
