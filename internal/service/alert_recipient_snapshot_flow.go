package service

import "cacheservice/internal/store"

type AlertRecipientSnapshotFlow struct {
	state *store.AlertRecipientSnapshotState
}

func NewAlertRecipientSnapshotFlow(state *store.AlertRecipientSnapshotState) *AlertRecipientSnapshotFlow {
	return &AlertRecipientSnapshotFlow{state: state}
}

func (f *AlertRecipientSnapshotFlow) Publish(key string, values []string) []string {
	f.state.Replace(key, values)
	return f.state.Snapshot(key)
}

func (f *AlertRecipientSnapshotFlow) Snapshot(key string) []string {
	return f.state.Snapshot(key)
}
