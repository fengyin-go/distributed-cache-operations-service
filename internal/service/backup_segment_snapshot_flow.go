package service

import "cacheservice/internal/store"

type BackupSegmentSnapshotFlow struct {
	state *store.BackupSegmentSnapshotState
}

func NewBackupSegmentSnapshotFlow(state *store.BackupSegmentSnapshotState) *BackupSegmentSnapshotFlow {
	return &BackupSegmentSnapshotFlow{state: state}
}

func (f *BackupSegmentSnapshotFlow) Publish(key string, values []string) []string {
	f.state.Replace(key, values)
	return f.state.Snapshot(key)
}

func (f *BackupSegmentSnapshotFlow) Snapshot(key string) []string {
	return f.state.Snapshot(key)
}
