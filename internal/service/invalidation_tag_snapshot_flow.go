package service

import "cacheservice/internal/store"

type InvalidationTagSnapshotFlow struct {
	state *store.InvalidationTagSnapshotState
}

func NewInvalidationTagSnapshotFlow(state *store.InvalidationTagSnapshotState) *InvalidationTagSnapshotFlow {
	return &InvalidationTagSnapshotFlow{state: state}
}

func (f *InvalidationTagSnapshotFlow) Publish(key string, values []string) []string {
	f.state.Replace(key, values)
	return f.state.Snapshot(key)
}

func (f *InvalidationTagSnapshotFlow) Snapshot(key string) []string {
	return f.state.Snapshot(key)
}
